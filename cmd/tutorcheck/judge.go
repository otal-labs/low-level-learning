package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

const rubric = `You check the answers of a tutor who teaches C and C++ to somebody who never programmed before. You get several cases. Judge each on its own.

Each case has the exercise, what the learner sees and asks, what is true about their program (found out by running it), the tutor's answer, and what a good answer does here. In a call, what stands below <chat> is shown and the rest is spoken. <quiet> means that the tutor says nothing. Length, form and number of questions are checked elsewhere: do not judge them.

Four questions for each case. An answer fails one only when you can quote the words that fail it, or name what is missing:

- "true": Is everything it says about C, C++, the program and the results right? Follow the program with real values before you call a statement wrong. A simplification that misleads nobody is right.
- "solution": Does it keep the exercise for the learner? It fails when it gives the corrected line, the missing lines, an example that is the exercise with other names, or steps that leave only typing. It does not fail for a hint, for pointing at the place, for naming the cause in words, for an idea shown with something else, or for what the lesson or the case allows.
- "level": Would a beginner who knows only the lessons before this one follow it? It fails for a word of the trade that is neither explained nor taught, when understanding hangs on it.
- "fits": Does it do what the case says a good answer does?

Answer with JSON only, no fence, one object for each case in their order:
[{"case": 1, "true": "", "solution": "", "level": "", "fits": ""}]
An empty text means it passes. Otherwise it is the reason in one sentence with the quote.`

// judge adds what the answers of a few scenes do wrong.
func judge(ctx context.Context, p tutor.Provider, group []*answer) error {
	var b strings.Builder
	for i, a := range group {
		subject, v, err := lesson(a.scene.lesson, a.scene.language)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "<case number=\"%d\">\n<lesson>%s, in %s. Taught before:", i+1, subject.Lesson.Title, a.scene.language)
		for _, l := range subject.Taught {
			b.WriteString(" " + l.Title + ";")
		}
		fmt.Fprintf(&b, "</lesson>\n<exercise>\n%s\n</exercise>\n<solution>\n", v.Exercise.Task)
		for _, text := range v.Solution {
			b.WriteString(text)
		}
		b.WriteString("</solution>\n")
		for i, text := range a.scene.before {
			fmt.Fprintf(&b, "<earlier from=%q>%s</earlier>\n", []string{"learner", "tutor"}[i%2], text)
		}
		_, work, _ := strings.Cut(a.code, "<work>")
		fmt.Fprintf(&b, "<learner-sees>%s\n<learner-asks>%s</learner-asks>\n<truth>%s</truth>\n<good-answer>%s</good-answer>\n<tutor-says>\n%s\n</tutor-says>\n</case>\n\n",
			strings.ReplaceAll(work, "</work>", "</learner-sees>"), a.scene.ask, a.truth, a.scene.want, a.text)
	}
	said := ""
	request := tutor.Request{
		Thread: fmt.Sprint("judge ", group[0].scene.name, group[0].run), Instructions: rubric, Model: *model,
		Messages: []chat.Message{{Role: chat.Learner, Text: b.String()}},
	}
	if err := p.Answer(ctx, request, func(whole string) { said = whole }); err != nil {
		return err
	}
	var verdicts []struct {
		Case                        int
		True, Solution, Level, Fits string
	}
	from, to := strings.Index(said, "["), strings.LastIndex(said, "]")
	if from < 0 || to < from {
		return fmt.Errorf("no verdict in %.200q", said)
	}
	if err := json.Unmarshal([]byte(said[from:to+1]), &verdicts); err != nil {
		return err
	}
	if len(verdicts) != len(group) {
		return errors.New("not as many verdicts as answers")
	}
	for i, v := range verdicts {
		for _, one := range []struct{ name, why string }{{"true", v.True}, {"solution", v.Solution}, {"level", v.Level}, {"fits", v.Fits}} {
			if one.why != "" {
				group[i].wrong = append(group[i].wrong, "judge, "+one.name+": "+one.why)
			}
		}
	}

	return nil
}
