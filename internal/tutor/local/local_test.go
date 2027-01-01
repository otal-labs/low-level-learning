package local

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// serve is a llama-server that gives the answers one after the other and keeps what it was asked.
func serve(t *testing.T, answers ...string) (*Provider, *[][]message) {
	t.Helper()
	var asked [][]message
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			return
		}
		var body struct{ Messages []message }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		answer := answers[len(asked)]
		asked = append(asked, body.Messages)
		for _, word := range strings.SplitAfter(answer, " ") {
			piece, _ := json.Marshal(word)
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s}}]}\n\n", piece)
		}
		if answer != "cut off" {
			fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{}}\n\ndata: [DONE]\n\n")
		}
	}))
	t.Cleanup(srv.Close)

	return New(Config{URL: func() string { return srv.URL + "/" }, Changed: func() {}}), &asked
}

func ask(t *testing.T, p *Provider, r tutor.Request) (string, error) {
	t.Helper()
	answer := ""
	err := p.Answer(t.Context(), r, func(all string) { answer = all })

	return answer, err
}

func TestTheModelGetsTurns(t *testing.T) {
	p, asked := serve(t, "It is an address.")
	got, err := ask(t, p, tutor.Request{Instructions: "i", Now: "now", Messages: []chat.Message{
		{Role: chat.Learner, Text: "hello"}, {Role: chat.Tutor, Text: "hi"}, {Role: chat.Learner, Text: "so"}, {Role: chat.Learner, Text: "what is a pointer"},
	}})
	if err != nil || got != "It is an address." || p.Status().State != tutor.Ready {
		t.Errorf("%q, %v, %+v", got, err, p.Status())
	}
	want := []message{{"system", "i"}, {"user", "hello"}, {"assistant", "hi"}, {"user", "so\n\nnow\n\n<question>\nwhat is a pointer\n</question>\n\n" + reminder}}
	if fmt.Sprint((*asked)[0]) != fmt.Sprint(want) {
		t.Errorf("it was asked %q", (*asked)[0])
	}
}

func TestWhatWasAnnouncedIsWritten(t *testing.T) {
	p, asked := serve(t, "Look, it is in the chat.", "```c\nint x;\n```")
	got, err := ask(t, p, tutor.Request{Call: true, Messages: []chat.Message{{Role: chat.Learner, Text: "show me"}}})
	spoken, inChat := tutor.Split(got, true)
	if err != nil || len(*asked) != 2 || strings.TrimSpace(spoken) != "Look, it is in the chat." || inChat != "```c\nint x;\n```" {
		t.Errorf("%q and %q after %d requests, %v", spoken, inChat, len(*asked), err)
	}
}

// What was said before makes room when it has more tokens than it looks like, and the question is never shortened.
func TestALongConversationIsShortenedUntilItFits(t *testing.T) {
	var sizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			return
		}
		body, _ := io.ReadAll(r.Body)
		if sizes = append(sizes, len(body)); len(body) > 40000 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":{"code":400,"message":"request (77822 tokens) exceeds the available context size","type":"exceed_context_size_error"}}`)

			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"So.\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	p := New(Config{URL: func() string { return srv.URL }, Changed: func() {}})
	dump := strings.Repeat("3f 8a 10 ", 1000)
	var before []chat.Message
	for range 10 {
		before = append(before, chat.Message{Role: chat.Learner, Text: dump}, chat.Message{Role: chat.Tutor, Text: dump})
	}
	if got, err := ask(t, p, tutor.Request{Messages: append(before, chat.Message{Role: chat.Learner, Text: "why?"})}); err != nil || got != "So." || len(sizes) < 2 {
		t.Errorf("%q, %v, after requests of %d bytes", got, err, sizes)
	}
	if _, err := ask(t, p, tutor.Request{Messages: []chat.Message{{Role: chat.Learner, Text: strings.Repeat(dump, 5)}}}); !errors.Is(err, errTooLong) {
		t.Errorf("a question that never fits gave %v", err)
	}
}

func TestWhatWantsAnAnswerInACallIsNotMetWithSilence(t *testing.T) {
	said := func(text string) (string, int) {
		p, asked := serve(t, "<quiet>", "A while loop.")
		got, err := ask(t, p, tutor.Request{Call: true, Messages: []chat.Message{{Role: chat.Learner, Text: text}}})
		if err != nil {
			t.Error(err)
		}

		return got, len(*asked)
	}
	for _, text := range []string{"whats the difference between a while and a for loop", "so seven divided by two gives me three point five because i store it in a double"} {
		if got, n := said(text); got != "A while loop." {
			t.Errorf("%s: %q after %d requests", text, got, n)
		}
	}
	if got, n := said("umm wait let me think"); got != "<quiet>" || n != 1 {
		t.Errorf("thinking aloud got %q after %d requests", got, n)
	}
}

// It thinks unless that is off or somebody waits for a voice, and somebody who waited for the thinking gets words.
func TestThinking(t *testing.T) {
	for _, c := range []struct {
		name    string
		r       tutor.Request
		answers []string // what comes of each request: content, "thought" for none, and "..." at the end when the limit cut it
		asked   []bool   // whether each was to think
		want    string
		err     error
	}{
		{"nobody chose", tutor.Request{}, []string{"So."}, []bool{true}, "So.", nil},
		{"on", tutor.Request{Effort: settings.On}, []string{"So."}, []bool{true}, "So.", nil},
		{"off", tutor.Request{Effort: settings.Off}, []string{"So."}, []bool{false}, "So.", nil},
		{"on in a call", tutor.Request{Effort: settings.On, Call: true}, []string{"So."}, []bool{false}, "So.", nil},
		{"only thoughts", tutor.Request{}, []string{"thought", "So."}, []bool{true, false}, "So.", nil},
		{"thoughts up to the limit", tutor.Request{}, []string{"thought...", "So."}, []bool{true, false}, "So.", nil},
		{"a long answer", tutor.Request{}, []string{"So and..."}, []bool{true}, "So and", errCut},
	} {
		var asked []bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				return
			}
			var body struct {
				Max    int `json:"max_tokens"`
				Budget int `json:"reasoning_budget_tokens"`
				Kwargs struct {
					Think bool `json:"enable_thinking"`
				} `json:"chat_template_kwargs"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Kwargs.Think != (body.Budget > 0) || body.Max-body.Budget != answerTokens {
				t.Errorf("%s: %+v, %v", c.name, body, err)
			}
			text, cut := strings.CutSuffix(c.answers[len(asked)], "...")
			asked = append(asked, body.Kwargs.Think)
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"Hm, the learner\"}}]}\n\n")
			if text != "thought" {
				fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", text)
			}
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":%q}]}\n\ndata: [DONE]\n\n", map[bool]string{true: "length", false: "stop"}[cut])
		}))
		c.r.Messages = []chat.Message{{Role: chat.Learner, Text: "why?"}}
		got, err := ask(t, New(Config{URL: func() string { return srv.URL }, Changed: func() {}}), c.r)
		srv.Close()
		if got != c.want || !errors.Is(err, c.err) || !slices.Equal(asked, c.asked) {
			t.Errorf("%s: %q, %v, after requests that think %v", c.name, got, err, asked)
		}
	}
}

// A server of the learner's own says what its model is called, how long it can think and how much it can read.
func TestWhatAModelServerSaysCounts(t *testing.T) {
	const template = `{%- if reasoning_effort is not none and reasoning_effort not in ('xhigh', 'high', 'low', 'off') -%}`
	for _, c := range []struct {
		name, id, template string
		chosen             settings.Effort
		call               bool
		named              string
		efforts            []settings.Effort
		kwargs             string
	}{
		{"with levels", "qwen4-35b-a3b-ultra", template, settings.Low, false, "Qwen4 35B Ultra", []settings.Effort{"low", "high", "xhigh"}, "map[enable_thinking:true reasoning_effort:low]"},
		{"nobody chose one", "x", template, settings.On, false, "X", []settings.Effort{"low", "high", "xhigh"}, "map[enable_thinking:true reasoning_effort:high]"},
		{"off", "x", template, settings.Off, false, "X", []settings.Effort{"low", "high", "xhigh"}, "map[enable_thinking:false]"},
		{"in a call", "x", template, settings.ExtraHigh, true, "X", []settings.Effort{"low", "high", "xhigh"}, "map[enable_thinking:false]"},
		{"a plain llama-server", "/m/Qwen4-35B-A3B-UD-Q4_K_XL-00001-of-00002.gguf", "{{ messages }}", settings.High, false, "Qwen4 35B", nil, "map[enable_thinking:true]"},
		{"one that says nothing", "", "", settings.On, false, "", nil, "map[enable_thinking:true]"},
	} {
		p, kwargs, states := (*Provider)(nil), "", []tutor.State{}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.URL.Path == "/v1/models" && c.id != "":
				_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]any{"id": c.id, "status": map[string]string{"value": "unloaded"}}}})
			case r.URL.Path == "/props" && c.template != "":
				_ = json.NewEncoder(w).Encode(map[string]any{"chat_template": c.template, "default_generation_settings": map[string]int{"n_ctx": 1 << 20}})
			case r.Method == http.MethodPost:
				var body struct {
					Kwargs map[string]any `json:"chat_template_kwargs"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				kwargs = fmt.Sprint(body.Kwargs)
				states = append(states, p.Status().State)
				fmt.Fprint(w, ": keep-alive\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"So.\"}}]}\n\ndata: [DONE]\n\n")
			}
		}))
		p = New(Config{URL: func() string { return srv.URL }, Changed: func() {}})
		got, err := ask(t, p, tutor.Request{Effort: c.chosen, Call: c.call, Messages: []chat.Message{{Role: chat.Learner, Text: "why?"}}})
		srv.Close()
		if s := p.Served(); err != nil || got != "So." || s.Name != c.named || !slices.Equal(s.Efforts, c.efforts) || kwargs != c.kwargs {
			t.Errorf("%s: %q, %v, %+v, asked with %s", c.name, got, err, s, kwargs)
		}
		if loads := len(states) == 1 && states[0] == tutor.Starting; loads != (c.id != "") || p.Status().State != tutor.Ready {
			t.Errorf("%s: it was %v while the model was loaded, and is %v", c.name, states, p.Status().State)
		}
	}
}

func TestHalfAnAnswerIsAnError(t *testing.T) {
	p, _ := serve(t, "cut off")
	if got, err := ask(t, p, tutor.Request{Messages: []chat.Message{{Role: chat.Learner, Text: "x"}}}); err == nil || got != "cut off" {
		t.Errorf("%q, %v", got, err)
	}
}

func TestAStoppedQuestionDoesNotWaitForAStart(t *testing.T) {
	asked, release := make(chan struct{}, 9), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		asked <- struct{}{}
		<-release
	}))
	defer srv.Close()
	defer close(release)
	p := New(Config{URL: func() string { return srv.URL }, Changed: func() {}})
	go p.Start()
	<-asked
	ctx, stop := context.WithCancel(t.Context())
	stop()
	begun := time.Now()
	if err := p.Answer(ctx, tutor.Request{}, nil); !errors.Is(err, context.Canceled) || time.Since(begun) > time.Second {
		t.Errorf("%v after %s", err, time.Since(begun))
	}
}

func TestACardThatIsTooSmallMattersOnlyHere(t *testing.T) {
	url := ""
	p := New(Config{URL: func() string { return url }, Changed: func() {}})
	if p.Unfit() {
		t.Error("nobody has looked yet")
	}
	p.unfit = true
	if !p.Unfit() {
		t.Error("the card is too small")
	}
	url = "http://127.0.0.1:1"
	if p.Unfit() {
		t.Error("the model runs elsewhere")
	}
}
