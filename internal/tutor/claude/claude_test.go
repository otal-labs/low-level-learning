package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// TestMain is also the program: started with FAKE_CLAUDE it speaks the protocol of Claude Code as version 2.1 does.
func TestMain(m *testing.M) {
	if os.Getenv("FAKE_CLAUDE") != "" {
		fake()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fake answers with how many questions this process got and the last one.
func fake() {
	if os.Getenv("FAKE_CLAUDE") == "old" {
		fmt.Fprintln(os.Stderr, "error: unknown option '--effort'")
		os.Exit(1)
	}
	abandon := func() {
		fmt.Println(`{"type":"stream_event","event":{"type":"message_stop"},"abandoned_blocks":{"from_block_index":0}}`)
	}
	whole := func(text string) {
		fmt.Printf(`{"type":"assistant","message":{"model":"m","content":[{"type":"text","text":%q}]}}`+"\n", text)
	}
	result := func() { fmt.Println(`{"type":"result","subtype":"success","usage":{"input_tokens":10}}`) }
	hangs := false
	effort := os.Args[slices.Index(os.Args, "--effort")+1]
	piece := func(text string) {
		data, _ := json.Marshal(text)
		fmt.Printf(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":%s}}}`+"\n", data)
	}
	in := bufio.NewScanner(os.Stdin)
	for n := 1; in.Scan(); {
		var f struct {
			Type    string
			Message struct{ Content string }
			Request struct {
				Subtype  string
				Settings struct{ EffortLevel string }
			}
		}
		_ = json.Unmarshal(in.Bytes(), &f)
		switch text := f.Message.Content; {
		case hangs:
		case f.Request.Subtype == "apply_flag_settings" && os.Getenv("FAKE_CLAUDE") == "older":
			fmt.Println(`{"type":"control_response","response":{"subtype":"error","request_id":"effort"}}`)
		case f.Request.Subtype == "apply_flag_settings":
			effort = f.Request.Settings.EffortLevel
			fmt.Println(`{"type":"control_response","response":{"subtype":"success","request_id":"effort"}}`)
		case strings.HasSuffix(text, "effort"):
			piece(fmt.Sprint(n, ":", effort))
			n++
			result()
		case strings.HasSuffix(text, "arguments"):
			whole(fmt.Sprintf("%q", os.Args[1:]))
			result()
		case strings.HasSuffix(text, "hang"):
			hangs = true
			piece("half")
		case strings.HasSuffix(text, "drop"): // the connection broke, and it streams the answer again
			piece("half")
			abandon()
			piece("the whole")
			whole("the whole")
			result()
		case strings.HasSuffix(text, "overload"): // likewise, and it gets the answer in one piece
			piece("half")
			abandon()
			whole("the whole")
			result()
		case strings.HasSuffix(text, "long"): // the answer came to its limit, and it asked for the rest
			piece("one ")
			whole("one ")
			piece("two")
			whole("two")
			result()
		case f.Type == "control_request":
			fmt.Println(`{"type":"result","subtype":"error_during_execution","is_error":true}`)
		case strings.HasPrefix(text, "silent"):
		case strings.Contains(text, "wait"):
			n++
			piece("half")
		case strings.HasSuffix(text, "limit"):
			fmt.Println(`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected"}}`)
			fmt.Println(`{"type":"result","subtype":"success","is_error":true,"result":"refused"}`)
		default:
			piece(fmt.Sprint(n, ":"))
			piece(text)
			n++
			result()
		}
	}
}

// conversation is a chat as the app keeps it.
type conversation struct {
	t        *testing.T
	p        *Provider
	model    string
	effort   settings.Effort
	messages []chat.Message
}

func begin(t *testing.T) *conversation {
	t.Setenv("FAKE_CLAUDE", "1")
	c := &conversation{t: t, model: "m"}
	c.p = New(Config{Exe: func() string { return os.Args[0] }, Dir: t.TempDir(), Changed: func() {}})
	t.Cleanup(c.p.Close)

	return c
}

func (c *conversation) say(ctx context.Context, text string, onText func(string)) (string, error) {
	c.t.Helper()
	c.messages = append(c.messages, chat.Message{Role: chat.Learner, Text: text})
	answer := ""
	err := c.p.Answer(ctx, tutor.Request{Thread: "a", Instructions: "i", Messages: c.messages, Model: c.model, Effort: c.effort, By: c.model}, func(all string) {
		answer = all
		if onText != nil {
			onText(all)
		}
	})
	if answer != "" {
		c.messages = append(c.messages, chat.Message{Role: chat.Tutor, Text: answer, Provider: c.model})
	}

	return answer, err
}

func (c *conversation) want(text, answer string) {
	c.t.Helper()
	if got, err := c.say(c.t.Context(), text, nil); err != nil || got != answer {
		c.t.Errorf("after %q it was asked %q, not %q, %v", text, got, answer, err)
	}
}

func TestAConversationKeepsItsProcess(t *testing.T) {
	c := begin(t)
	c.want("one", "1:one")
	c.want("two", "2:two")
	// Said in a call, and followed by more before anybody answered.
	c.messages = append(c.messages, chat.Message{Role: chat.Learner, Text: "three"})
	c.want("four", "3:three\n\nfour")
}

// Another process would read the whole conversation again, and know less of a long one.
func TestAnotherEffortKeepsTheProcess(t *testing.T) {
	c := begin(t)
	c.want("effort", "1:medium")
	c.effort = settings.Max
	c.want("effort", "2:max")
	c.want("effort", "3:max")
	t.Run("a version that cannot is replaced", func(t *testing.T) {
		c := begin(t)
		t.Setenv("FAKE_CLAUDE", "older")
		c.want("one", "1:one")
		c.effort = settings.Low
		if got, err := c.say(t.Context(), "effort", nil); err != nil || got != "1:low" {
			t.Errorf("it thinks %q, %v", got, err)
		}
	})
}

func TestAStoppedAnswerKeepsTheProcess(t *testing.T) {
	c := begin(t)
	ctx, stop := context.WithCancel(t.Context())
	if _, err := c.say(ctx, "wait", func(string) { stop() }); !errors.Is(err, context.Canceled) {
		t.Errorf("it ended with %v", err)
	}
	c.want("on", "2:on")
}

func TestAnotherPastBeginsAgainWithIt(t *testing.T) {
	c := begin(t)
	c.want("one", "1:one")
	c.want("two", "2:two")
	c.messages = c.messages[:2] // as Retry leaves it
	got, err := c.say(t.Context(), "two", nil)
	if err != nil || !strings.HasPrefix(got, "1:") || !strings.Contains(got, "Learner: one\n\nYou: 1:one\n\n</conversation>") || !strings.HasSuffix(got, "two") {
		t.Errorf("it was asked %q, %v", got, err)
	}
}

// It went on with another tutor, and comes back to the process that knows the beginning.
func TestComingBackFromAnotherTutor(t *testing.T) {
	other := func(c *conversation, question, answer string) {
		c.messages = append(c.messages, chat.Message{Role: chat.Learner, Text: question, Provider: "other"}, chat.Message{Role: chat.Tutor, Text: answer, Provider: "other"})
	}
	t.Run("it hears what it missed once", func(t *testing.T) {
		c := begin(t)
		c.want("one", "1:one")
		other(c, "two", "from the other")
		got, err := c.say(t.Context(), "three", nil)
		if err != nil || !strings.HasPrefix(got, "2:") || !strings.Contains(got, "<conversation>\nLearner: two\n\nYou: from the other\n\n</conversation>") || !strings.HasSuffix(got, "three") {
			t.Errorf("it was asked %q, %v", got, err)
		}
		c.want("four", "3:four")
	})
	t.Run("the other one did not answer", func(t *testing.T) {
		c := begin(t)
		c.want("one", "1:one")
		other(c, "two", "")
		c.want("three", "2:two\n\nthree")
	})
	t.Run("the other one answered its last question again", func(t *testing.T) {
		c := begin(t)
		c.want("one", "1:one")
		c.messages[1] = chat.Message{Role: chat.Tutor, Text: "better", Provider: "other"}
		if got, err := c.say(t.Context(), "two", nil); err != nil || !strings.Contains(got, "<conversation>\nYou: better\n\n</conversation>") {
			t.Errorf("it was asked %q, %v", got, err)
		}
	})
	t.Run("its own answer before is not what it said last", func(t *testing.T) {
		c := begin(t)
		c.want("one", "1:one")
		c.messages = c.messages[:1] // asked again, and stopped before a word: the answer stays, and this process never gave it
		kept := chat.Message{Role: chat.Tutor, Text: "1:one", Provider: "m"}
		ctx, stop := context.WithTimeout(t.Context(), 300*time.Millisecond)
		defer stop()
		_ = c.p.Answer(ctx, tutor.Request{Thread: "a", Instructions: "i", Messages: c.messages, Model: "m", By: "m", Now: "silent"}, func(string) { t.Error("it spoke") })
		c.messages = append(c.messages, kept)
		if got, err := c.say(t.Context(), "two", nil); err != nil || !strings.Contains(got, "You: 1:one") {
			t.Errorf("it was asked %q, %v", got, err)
		}
	})
	t.Run("it was made ready before the last answer", func(t *testing.T) {
		c := begin(t)
		other(c, "one", "first try")
		if err := c.p.Warm(tutor.Request{Thread: "a", Instructions: "i", Messages: c.messages, Model: "m", By: "m"}); err != nil {
			t.Fatal(err)
		}
		c.messages[1].Text = "second try"
		if got, err := c.say(t.Context(), "two", nil); err != nil || strings.Contains(got, "first try") || !strings.Contains(got, "You: second try") {
			t.Errorf("it was asked %q, %v", got, err)
		}
	})
	t.Run("it begins with what others said", func(t *testing.T) {
		c := begin(t)
		other(c, "one", "from the other")
		got, err := c.say(t.Context(), "two", nil)
		if err != nil || strings.Count(got, "from the other") != 1 || strings.Count(got, "Learner: one") != 1 {
			t.Errorf("it was asked %q, %v", got, err)
		}
	})
}

func TestAnAnswerThatBreaksOffBeginsAnew(t *testing.T) {
	c := begin(t)
	c.want("drop", "the whole")
	c.want("overload", "the whole")
	c.want("long", "one two")
}

func TestAProcessThatHangsIsReplaced(t *testing.T) {
	interruptTimeout, silence = 100*time.Millisecond, 2*time.Second
	t.Cleanup(func() { interruptTimeout, silence = 3*time.Second, 45*time.Second })
	c := begin(t)
	if _, err := c.say(t.Context(), "hang", nil); !errors.Is(err, errSilent) {
		t.Errorf("the learner reads %v", err)
	}
	ctx, stop := context.WithCancel(t.Context())
	if _, err := c.say(ctx, "hang", func(string) { stop() }); !errors.Is(err, context.Canceled) {
		t.Errorf("it ended with %v", err)
	}
	if got, err := c.say(t.Context(), "again", nil); err != nil || !strings.HasPrefix(got, "1:") {
		t.Errorf("a process that hangs was asked again: %q, %v", got, err)
	}
}

func TestAProgramThatCannotStartSaysWhy(t *testing.T) {
	c := begin(t)
	t.Setenv("FAKE_CLAUDE", "old")
	if _, err := c.say(t.Context(), "one", nil); err == nil || !strings.Contains(err.Error(), "unknown option '--effort'") {
		t.Errorf("the learner reads %v", err)
	}
}

// What stands in the learner's code must not be able to do anything on the computer.
func TestItHasNoToolsAndTheModelThatWasPicked(t *testing.T) {
	c := begin(t)
	for _, c.model = range []string{"m", "another"} {
		got, err := c.say(t.Context(), "arguments", nil)
		if err != nil || !strings.Contains(got, `"--model" "`+c.model+`"`) || !strings.Contains(got, `"--tools" ""`) || !strings.Contains(got, `"--setting-sources" ""`) || !strings.Contains(got, "--strict-mcp-config") {
			t.Errorf("it was started with %s, %v", got, err)
		}
	}
}

func TestALimitIsTold(t *testing.T) {
	c := begin(t)
	c.want("one", "1:one")
	if _, err := c.say(t.Context(), "limit", nil); !errors.Is(err, errLimit) {
		t.Errorf("the learner reads %v", err)
	}
	if got, err := c.say(t.Context(), "again", nil); err != nil || !strings.HasPrefix(got, "1:") {
		t.Errorf("a process that failed was used again: %q, %v", got, err)
	}
}

// How the learner signs in to Claude Code is theirs: nothing of it is taken away, and the settings say who pays.
func TestTheLearnersOwnSignInCounts(t *testing.T) {
	got := strings.Join(childEnv([]string{"HOME=/h", "ANTHROPIC_API_KEY=k", "CLAUDE_CODE_USE_BEDROCK=1", "CLAUDE_CODE_SESSION_ID=s", "CLAUDE_CODE_EFFORT_LEVEL=low", "CLAUDE_CONFIG_DIR=/c"}), " ")
	if !strings.HasPrefix(got, "HOME=/h ANTHROPIC_API_KEY=k CLAUDE_CODE_USE_BEDROCK=1 CLAUDE_CONFIG_DIR=/c CLAUDE_CODE_ENTRYPOINT=") {
		t.Errorf("the environment is %s", got)
	}
	for _, c := range []struct {
		in   signedIn
		want string
	}{
		{signedIn{AuthMethod: "claude.ai", SubscriptionType: "max"}, "your Max plan"},
		{signedIn{AuthMethod: "api_key", APIKeySource: "ANTHROPIC_API_KEY", SubscriptionType: "max"}, "billed to that key"},
		{signedIn{AuthMethod: "something new"}, ""},
	} {
		if got := c.in.account(); !strings.Contains(got, c.want) || c.want == "" && got != "" {
			t.Errorf("%+v is told as %q", c.in, got)
		}
	}
}
