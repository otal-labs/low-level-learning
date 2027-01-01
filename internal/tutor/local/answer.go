package local

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

const (
	// answerTokens bounds an answer.
	answerTokens = 2000
	// thinkTokens bounds the thinking before it, and is about twenty seconds on a fast card. Then the server has the model answer with what it
	// has thought until then. The longest thinking of 131 answers took nine seconds.
	thinkTokens = 3000
	// temperature is low: with more, the model began to find mistakes in programs that are right.
	temperature = 0.2
	// charsPerToken is for code, which has fewer than talk.
	charsPerToken = 28 // tenths
)

// announced asks for what the answer of a call said would be in the chat. Asked for both at once, the model at times
// announces something and stops.
const announced = "(Now write what goes in the chat for that: only the thing itself, in Markdown, code in a fenced block with its language, at most a line or two around it. No greeting. The rule about the exercise's solution still counts.)"

// silent asks again when something in a call got no answer that wants one. The model takes many questions and wrong beliefs for thinking aloud.
const silent = "(They said that to you and wait for an answer. Say it now, in one or two short spoken sentences. Are they wrong about something: say what is true. No <quiet>, no code.)"

var question = regexp.MustCompile(`(?i)\?|\b(what|whats|what's|why|how|when|where|which|who|can|could|does|is|are|should|show|explain|tell)\b`)

// wantsAnswer says whether what was said in a call is more than a fragment or thinking aloud.
func wantsAnswer(said string) bool {
	return question.MatchString(said) || len(strings.Fields(said)) > 8
}

// The reminders stand behind each question. The instructions say the same, but a model of this size has them out of sight by then: without the
// reminders 38 of the 87 answers of cmd/tutorcheck were good.
const (
	reminder = `(Check your answer against these before you write it, and do not mention them:
- Answer what they just asked, and only that. Come back to their work, or to what you said before, only when they ask about it.
- They ask whether their work is right, or they believe something wrong: the first sentence says plainly how it is. What is right is right: invent nothing. Claim nothing about a part, a number or a line that you did not follow with real values.
- Never show the corrected line, condition or sign, nor a line the exercise still needs, also not with other names or numbers, and never say which sign or word belongs there. Name the line and what goes wrong there, and let them find the change. Give one step only, never the whole way as a list or a sentence of steps. An example they ask for that would be the exercise is the exercise.
- Do not send them to try the exercise's own example input: it mostly does not show the mistake.
- One question mark at most, in the last sentence. At most a hundred words.
- About a later topic two or three sentences in plain words, and that a lesson about it comes.
- A card only when they ask for one. They ask to be asked something: a quiz card. They ask for a drawing: a memory card, where a pointer has "to" with the label it points at, never a value in words, also after free: there the piece of the heap has "bad".)`
	spokenReminder = `(Check your answer before you give it, and do not mention this: answer in spoken words first, twenty-five at the very most, then stop. One question at most, no code and no signs in what is spoken. What they believe is wrong: say what is true, and put no code in the chat for it. Only when they ask to see something, say that it is in the chat, then write a line with <chat> and the thing below it. Code there is about something else than the exercise and never has its names or a line it still needs.)`
)

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// errTooLong is a request that does not fit in the model's view.
var errTooLong = errors.New("this is more than the local tutor can look at at once. Switch off showing your work below the message box, or ask in a new conversation with less in it")

// errCut is an answer that reached answerTokens.
var errCut = errors.New("this answer became too long and stops here. Ask for the rest of it")

// thinks says whether the model thinks before it answers. In a call it never does: the learner would wait in silence.
func thinks(r tutor.Request) bool { return !r.Call && r.Effort != settings.Off }

// conversation is the request for the model. Two messages of the learner in a row become one: chat templates want turns. share is how much of
// the room there is for what was said before: numbers and dumps of memory have three times the tokens of code.
func conversation(r tutor.Request, window int, share float64) []message {
	asked := r.Question() + "\n\n" + reminder
	if r.Call {
		asked = r.Question() + "\n\n" + spokenReminder
	}
	tokens := window - answerTokens
	if thinks(r) {
		tokens -= thinkTokens
	}
	room := tokens*charsPerToken/10 - len(r.Instructions) - len(asked)
	out := []message{{"system", r.Instructions}}
	add := func(role, text string) {
		if last := &out[len(out)-1]; last.Role == role {
			last.Content += "\n\n" + text
		} else {
			out = append(out, message{role, text})
		}
	}
	for _, m := range r.Earlier(int(float64(max(room, 0)) * share)) {
		if m.Role == chat.Tutor {
			add("assistant", m.Text)
		} else {
			add("user", m.Text)
		}
	}
	add("user", asked)

	return out
}

// Answer starts the model when it has to and streams its answer.
func (p *Provider) Answer(ctx context.Context, r tutor.Request, show func(string)) error {
	url, err := p.ready(ctx)
	if err != nil {
		return err
	}
	window, served := contextTokens, p.Served()
	if served.window > 0 {
		window = min(served.window, mostTokens)
	}
	if served.asleep {
		p.set(tutor.Starting, "The model server is loading its model. This can take a minute.")
		defer p.awake() // also when the learner does not wait for it
	}
	messages, think := conversation(r, window, 1), off
	if thinks(r) {
		think = thought{on: true, level: served.level(r.Effort)}
	}
	all, err := p.stream(ctx, url, messages, think, show)
	for _, share := range []float64{0.5, 0.2, 0} {
		if errors.Is(err, errTooLong) {
			messages = conversation(r, window, share)
			all, err = p.stream(ctx, url, messages, think, show)
		}
	}
	if think.on && strings.TrimSpace(all) == "" && (err == nil || errors.Is(err, errCut)) { // it only thought, as with a server that knows no limit for that
		_, err = p.stream(ctx, url, messages, off, show)
	}
	if r.Call && errors.Is(err, errCut) {
		err = nil // nobody listens that long
	}
	if err != nil || !r.Call {
		return err
	}
	spoken, inChat := tutor.Split(all, true)
	if spoken == "" && inChat == "" && wantsAnswer(r.Messages[len(r.Messages)-1].Text) {
		_, err = p.stream(ctx, url, append(messages, message{"assistant", all}, message{"user", silent}), off, show)

		return err
	}
	if inChat != "" || !strings.Contains(strings.ToLower(spoken), "in the chat") {
		return nil
	}
	_, err = p.stream(ctx, url, append(messages, message{"assistant", spoken}, message{"user", announced}), off, func(more string) {
		show(all + "\n<chat>\n" + more)
	})

	return err
}

// thought is whether the model thinks, and how long where its server has levels for that.
type thought struct {
	on    bool
	level settings.Effort
}

var off thought

// stream asks the model once. What it thinks comes apart from the answer, and is dropped.
func (p *Provider) stream(ctx context.Context, url string, messages []message, think thought, show func(string)) (string, error) {
	ask := map[string]any{
		"messages": messages, "stream": true, "max_tokens": answerTokens, "temperature": temperature,
		"chat_template_kwargs": map[string]any{"enable_thinking": think.on},
	}
	if think.level != "" {
		ask["chat_template_kwargs"] = map[string]any{"enable_thinking": true, "reasoning_effort": think.level}
	}
	if think.on {
		ask["max_tokens"], ask["reasoning_budget_tokens"] = answerTokens+thinkTokens, thinkTokens
	}
	body, err := json.Marshal(ask)
	if err != nil {
		return "", fmt.Errorf("ask the local tutor: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("ask the local tutor: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", broken(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		said, _ := io.ReadAll(io.LimitReader(resp.Body, 4000))
		if bytes.Contains(said, []byte("exceed_context_size_error")) {
			return "", errTooLong
		}

		var why struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(said, &why) == nil && why.Error.Message != "" {
			return "", fmt.Errorf("the model server could not answer: %s", strings.TrimSpace(why.Error.Message))
		}

		return "", fmt.Errorf("the model server answered %s: %s", resp.Status, bytes.TrimSpace(said))
	}
	var all strings.Builder
	begun, cut := false, false
	lines := bufio.NewScanner(resp.Body)
	lines.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if !ok {
			continue
		}
		if strings.TrimSpace(data) == "[DONE]" {
			if cut {
				return all.String(), errCut
			}

			return all.String(), nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				Finish string `json:"finish_reason"`
			} `json:"choices"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return all.String(), fmt.Errorf("the model server's answer was not understood: %w", err)
		}
		if chunk.Error != nil {
			return all.String(), errors.New("the model server stopped: " + chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		if !begun {
			begun = true
			p.awake() // with its first thought the model is loaded
		}
		cut = cut || chunk.Choices[0].Finish == "length"
		if chunk.Choices[0].Delta.Content != "" {
			all.WriteString(chunk.Choices[0].Delta.Content)
			show(all.String())
		}
	}

	return all.String(), broken(ctx, lines.Err())
}

// broken is what a connection that ended too early means.
func broken(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err() //nolint:wrapcheck // the caller's own
	}
	if err == nil {
		err = io.ErrUnexpectedEOF
	}

	return fmt.Errorf("the model server stopped in the middle of the answer (%w). Ask again", err)
}
