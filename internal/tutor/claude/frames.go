package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// What the learner is told. They are errors to compare as well.
var (
	errNotInstalled = errors.New("Claude Code is not installed on this computer. " + howToInstall + ", or say where it is in the settings, under This app") //nolint:staticcheck // sentences for the learner
	errSignedOut    = errors.New("Claude Code is not signed in. Open a terminal, type claude auth login, and come back")                                    //nolint:staticcheck
	errBusy         = errors.New("Claude is busy right now. Try again in a moment")                                                                         //nolint:staticcheck
	errOffline      = errors.New("Claude cannot be reached. Is this computer online?")                                                                      //nolint:staticcheck
	errLimit        = errors.New("your Claude plan has no usage left for now")
	errStopped      = errors.New("Claude Code stopped in the middle of the answer. Try again")      //nolint:staticcheck
	errSilent       = errors.New("Claude has gone silent. Is this computer online? Then try again") //nolint:staticcheck
	errDeclined     = errors.New("Claude declined to answer this. Ask it in another way")           //nolint:staticcheck
)

// frame is one line the program writes, with the fields that are read here.
type frame struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Event   *struct {
		Type  string `json:"type"`
		Delta *struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"event"`
	// Message belongs to an assistant frame, which has a part of the answer once it is whole.
	Message struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	// Abandoned is set at the end of a message that broke off. The program asks again and begins anew.
	Abandoned     json.RawMessage `json:"abandoned_blocks"`
	Error         string          `json:"error"` // of an assistant frame that was refused
	RateLimitInfo *rateLimit      `json:"rate_limit_info"`
	RequestID     string          `json:"request_id"`
	// Response belongs to a control_response, which answers what was asked beside the conversation.
	Response struct {
		Subtype   string `json:"subtype"`
		RequestID string `json:"request_id"`
	} `json:"response"`

	// The rest belongs to the result, which ends a turn.
	IsError        bool     `json:"is_error"`
	Result         string   `json:"result"`
	StopReason     string   `json:"stop_reason"`
	APIErrorStatus int      `json:"api_error_status"`
	Errors         []string `json:"errors"`
	Usage          *struct {
		Input      int `json:"input_tokens"`
		CacheRead  int `json:"cache_read_input_tokens"`
		CacheWrite int `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

type rateLimit struct {
	Status   string `json:"status"`
	ResetsAt int64  `json:"resetsAt"`
}

func (f *frame) text() string {
	if f.Type != "stream_event" || f.Event == nil || f.Event.Delta == nil || f.Event.Delta.Type != "text_delta" {
		return ""
	}

	return f.Event.Delta.Text
}

// whole is the text of a part of the answer that is complete, empty for other frames. What the program itself has to say comes as
// the words of a made up model.
func (f *frame) whole() string {
	if f.Type != "assistant" || f.Error != "" || f.Message.Model == "<synthetic>" {
		return ""
	}
	var parts []struct{ Type, Text string }
	_ = json.Unmarshal(f.Message.Content, &parts)
	text := ""
	for _, p := range parts {
		if p.Type == "text" {
			text += p.Text
		}
	}

	return text
}

// refused is why a frame before the result says that there will be no answer, nil for the others.
func (f *frame) refused() error {
	switch {
	case f.Type == "rate_limit_event" && f.RateLimitInfo != nil && f.RateLimitInfo.Status == "rejected":
		if f.RateLimitInfo.ResetsAt > 0 {
			return fmt.Errorf("%w. It is back %s", errLimit, time.Unix(f.RateLimitInfo.ResetsAt, 0).Format("Monday at 15:04"))
		}

		return errLimit
	case f.Type != "assistant" || f.Error == "":
		return nil
	case f.Error == "authentication_failed":
		return errSignedOut
	case f.Error == "rate_limit":
		return errBusy
	}

	return nil // the result says more
}

// failed is why a result is not an answer, nil when it is one.
func (f *frame) failed() error {
	if !f.IsError && f.Subtype == "success" {
		return nil
	}
	said := strings.TrimSpace(strings.TrimPrefix(f.Result, "API Error: ") + " " + strings.Join(f.Errors, " "))
	low := strings.ToLower(said)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(low, w) {
				return true
			}
		}

		return false
	}
	switch {
	case f.StopReason == "refusal":
		return errDeclined
	case f.APIErrorStatus == 401, f.APIErrorStatus == 403, has("not logged in", "/login", "invalid api key", "oauth token"):
		return errSignedOut
	case has("usage limit", "limit reached", "hit your limit"):
		return errLimit
	case has("enotfound", "econnrefused", "eai_again", "enetunreach", "connection error", "unable to connect", "fetch failed", "timed out"):
		return errOffline
	case f.APIErrorStatus == 429, f.APIErrorStatus >= 500:
		return errBusy
	case said != "":
		return fmt.Errorf("Claude Code said: %s", said) //nolint:staticcheck // a sentence for the learner
	}

	return errStopped
}
