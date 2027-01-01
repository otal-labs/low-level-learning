package anthropic

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

const (
	key   = "sk-ant-secret"
	begin = "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"m\",\"type\":\"message\",\"role\":\"assistant\",\"model\":\"claude-opus-5-6\",\"content\":[],\"usage\":{\"input_tokens\":1,\"output_tokens\":1}}}\n\n" +
		"event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n" +
		"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"An address.\"}}\n\n" +
		"event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n"
	end = "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":5}}\n\n" +
		"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
)

func TestAnswers(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
		want   error
	}{
		"whole":       {200, begin + end, nil},
		"cut off":     {200, begin, errCut},
		"busy inside": {200, begin + "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"overloaded_error\",\"message\":\"Overloaded\"}}\n\n", errBusy},
		"refused key": {401, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`, errRefused},
	} {
		t.Run(name, func(t *testing.T) {
			var asked struct {
				Model    string
				Messages []struct {
					Role    string
					Content []struct{ Text string }
				}
				Output struct{ Effort string } `json:"output_config"`
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("Authorization"); got != "Bearer "+key {
					t.Errorf("it came with the key %q", got)
				}
				if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", map[bool]string{true: "text/event-stream", false: "application/json"}[c.status == 200])
				w.WriteHeader(c.status)
				_, _ = io.WriteString(w, c.body)
			}))
			defer srv.Close()
			t.Setenv("ANTHROPIC_API_KEY", "sk-ant-of-somebody-else")
			p := New(Config{Key: func() string { return key }, URL: srv.URL, Changed: func() {}})
			got := ""
			err := p.Answer(t.Context(), tutor.Request{Model: "claude-opus-5-6", Effort: settings.ExtraHigh, Instructions: "i", Messages: []chat.Message{
				{Role: chat.Learner, Text: "a"}, {Role: chat.Learner, Text: "b"}, {Role: chat.Tutor, Text: "c"}, {Role: chat.Learner, Text: "d"},
			}}, func(answer string) { got = answer })
			if !errors.Is(err, c.want) || c.status == 200 && got != "An address." {
				t.Errorf("%q, %v", got, err)
			}
			if (p.Status().State == tutor.Failed) != (c.want == errRefused) {
				t.Errorf("the state is %+v", p.Status())
			}
			if turns := strings.ReplaceAll(fmt.Sprint(asked.Messages), "  ", " "); turns != "[{user [{a} {b}]} {assistant [{c}]} {user [{d}]}]" {
				t.Errorf("it was asked %s", turns)
			}
			if asked.Output.Effort != "xhigh" {
				t.Errorf("it was asked to think %q", asked.Output.Effort)
			}
		})
	}
}
