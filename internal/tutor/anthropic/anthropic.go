// Package anthropic answers with Claude through Anthropic's API, with the learner's own key. What it is asked leaves this
// computer and is billed to that key, so nothing happens until one is saved.
package anthropic

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

const (
	// maxTokens is room for thinking and the answer, also at the highest effort. Only what is used is billed.
	maxTokens = 64000
	// maxPast is how many characters of the conversation go along.
	maxPast = 200_000
)

// Config is where the choices come from. They are read for every answer.
type Config struct {
	// Key is the saved one, empty without. It is never logged and never part of an error.
	Key func() string
	// URL replaces Anthropic's address, for tests.
	URL string
	// Changed is called after Status changed.
	Changed func()
}

// Provider keeps no conversations: every question has the earlier messages with it.
type Provider struct {
	cfg Config

	mu     sync.Mutex
	status tutor.Status
}

var (
	noKey      = tutor.Status{State: tutor.Off, Detail: "Save an API key first."}
	errNoKey   = errors.New("no API key is saved. Add one in the settings")
	errRefused = errors.New("Anthropic refused the API key. Save another one in the settings")  //nolint:staticcheck // sentences for the learner
	errRate    = errors.New("the API key has reached its limit for now. Try again in a minute") //nolint:staticcheck
	errBusy    = errors.New("Anthropic is busy right now. Try again in a moment")               //nolint:staticcheck
	errOffline = errors.New("Anthropic cannot be reached. Is this computer online?")            //nolint:staticcheck
	errCut     = errors.New("the answer was cut off. Ask again")
	errNo      = errors.New("Claude declined to answer this")                                      //nolint:staticcheck
	errMoney   = errors.New("the API account has no credit left. Add some in Anthropic's console") //nolint:staticcheck
)

// New returns the provider. It asks nobody anything yet.
func New(cfg Config) *Provider { return &Provider{cfg: cfg, status: noKey} }

// Status is whether it can answer, as far as is known.
func (p *Provider) Status() tutor.Status {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.status == noKey && p.cfg.Key() != "" { // saved earlier, and not asked about yet
		return tutor.Status{State: tutor.Off}
	}

	return p.status
}

func (p *Provider) set(s tutor.Status) {
	p.mu.Lock()
	changed := p.status != s
	p.status = s
	p.mu.Unlock()
	if changed {
		p.cfg.Changed()
	}
}

// Start asks Anthropic whether the key is good, which costs nothing.
func (p *Provider) Start() {
	key := p.cfg.Key()
	if key == "" {
		p.set(noKey)

		return
	}
	p.set(tutor.Status{State: tutor.Starting, Detail: "Asking Anthropic about the key."})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	api := p.client(key)
	if _, err := api.Models.List(ctx, sdk.ModelListParams{}); err != nil {
		p.set(tutor.Status{State: tutor.Failed, Detail: tutor.Sentence(readable(context.Background(), err, key))})

		return
	}
	p.set(tutor.Status{State: tutor.Ready})
}

func (p *Provider) client(key string) sdk.Client {
	opts := []option.RequestOption{option.WithoutEnvironmentDefaults(), option.WithAPIKey(key)} // never one from the environment
	if p.cfg.URL != "" {
		opts = append(opts, option.WithBaseURL(p.cfg.URL))
	}

	return sdk.NewClient(opts...)
}

// Answer sends the conversation and streams the reply.
func (p *Provider) Answer(ctx context.Context, r tutor.Request, show func(string)) error {
	key := p.cfg.Key()
	if key == "" {
		return errNoKey
	}
	params := sdk.BetaMessageNewParams{
		Model: r.Model, MaxTokens: maxTokens, Messages: turns(r),
		System:       []sdk.BetaTextBlockParam{{Text: r.Instructions}},
		Thinking:     sdk.BetaThinkingConfigParamUnion{OfAdaptive: &sdk.BetaThinkingConfigAdaptiveParam{}},
		CacheControl: sdk.NewBetaCacheControlEphemeralParam(), // the lesson and the conversation come again with the next question
	}
	params.OutputConfig.Effort = sdk.BetaOutputConfigEffort(r.Thinks())
	api := p.client(key)
	events := api.Beta.Messages.NewStreaming(ctx, params)
	defer events.Close()
	var end sdk.BetaStopReason
	answer := ""
	for events.Next() {
		ev := events.Current()
		switch {
		case ev.Type == "content_block_delta" && ev.Delta.Type == "text_delta":
			answer += ev.Delta.Text
			show(answer)
		case ev.Type == "message_delta":
			end = ev.Delta.StopReason
		}
	}
	if err := events.Err(); err != nil {
		err = readable(ctx, err, key)
		if errors.Is(err, errRefused) {
			p.set(tutor.Status{State: tutor.Failed, Detail: tutor.Sentence(err)})
		}

		return err
	}
	switch end { //nolint:exhaustive // the others end an answer that is whole
	case "", sdk.BetaStopReasonMaxTokens, sdk.BetaStopReasonModelContextWindowExceeded:
		return errCut
	case sdk.BetaStopReasonRefusal:
		return errNo
	}
	p.set(tutor.Status{State: tutor.Ready})

	return nil
}

// turns are the messages, two of the same person in a row as one turn.
func turns(r tutor.Request) []sdk.BetaMessageParam {
	var out []sdk.BetaMessageParam
	last := chat.Role("")
	for _, m := range append(r.Earlier(maxPast), chat.Message{Role: chat.Learner, Text: r.Question()}) {
		if m.Role == tutor.Note {
			m.Role = chat.Learner // the API knows two sides
		}
		block := sdk.NewBetaTextBlock(m.Text)
		n := len(out) - 1
		switch {
		case m.Role == chat.Tutor && m.Role == last:
			out[n].OfAssistant.Content = append(out[n].OfAssistant.Content, block)
		case m.Role == chat.Tutor:
			out = append(out, sdk.BetaMessageParam{OfAssistant: &sdk.BetaAssistantMessageParam{Content: []sdk.BetaContentBlockParamUnion{block}}})
		case m.Role == last:
			out[n].OfUser.Content = append(out[n].OfUser.Content, block)
		default:
			out = append(out, sdk.NewBetaUserMessage(block))
		}
		last = m.Role
	}

	return out
}

// readable makes what the SDK returned a sentence for the learner.
func readable(ctx context.Context, err error, key string) error {
	if ctx.Err() != nil {
		return ctx.Err() //nolint:wrapcheck // the caller's own
	}
	var api *sdk.Error
	if !errors.As(err, &api) {
		return errOffline
	}
	kind := api.Type() // an error in the middle of an answer comes with status 200
	switch {
	case api.StatusCode == http.StatusUnauthorized, api.StatusCode == http.StatusForbidden, kind == "authentication_error", kind == "permission_error":
		return errRefused
	case api.StatusCode == http.StatusTooManyRequests, kind == "rate_limit_error":
		return errRate
	case api.StatusCode >= http.StatusInternalServerError, kind == "overloaded_error", kind == "api_error":
		return errBusy
	case kind == "billing_error", strings.Contains(api.Message, "credit balance"):
		return errMoney
	}

	return errors.New("Anthropic answered: " + strings.ReplaceAll(api.Message, key, "[key]")) //nolint:staticcheck // a sentence for the learner
}
