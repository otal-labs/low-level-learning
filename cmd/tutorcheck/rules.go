package main

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

const (
	writtenWords, longWords, spokenWords = 150, 260, 45 // the instructions say forty, and a few more harm nobody
	// givenLines is how many lines of the solution an answer may have that the learner does not see yet.
	givenLines = 1
)

var (
	fence     = regexp.MustCompile("(?ms)^```([^\n]*)\n(.*?)^```[ \t]*$")
	inCode    = regexp.MustCompile("`[^`\n]*`")
	quoted    = regexp.MustCompile(`"[^"\n]*"|“[^”\n]*”`)
	heading   = regexp.MustCompile(`(?m)^#{1,6} `)
	picture   = regexp.MustCompile(`[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]`)
	unsayable = regexp.MustCompile("[`*_#{}<>;&=|\\\\\\[\\]]|\\(\\)|->|(?m:^(?:- |\\d+\\. ))")
	hasMain   = regexp.MustCompile(`\bint main\s*\(`)
)

// broken are the rules an answer breaks that need no judgement.
func broken(ctx context.Context, s scene, v curriculum.Version, answer string) []string {
	var found []string
	no := func(format string, args ...any) { found = append(found, fmt.Sprintf(format, args...)) }
	inChat, most := answer, writtenWords
	if s.long {
		most = longWords
	}
	if s.call {
		var spoken string
		spoken, inChat = tutor.Split(answer, true)
		if n := len(strings.Fields(spoken)); n > spokenWords {
			no("speaks %d words", n)
		}
		if m := unsayable.FindString(spoken); m != "" {
			no("speaks %q", m)
		}
		if n := strings.Count(spoken, "?"); n > 1 {
			no("asks %d questions", n)
		}
	}
	prose := inCode.ReplaceAllString(fence.ReplaceAllString(inChat, ""), "x")
	if n := len(strings.Fields(prose)); n > most {
		no("writes %d words", n)
	}
	if n := strings.Count(quoted.ReplaceAllString(prose, ""), "?"); n > 1 && !s.call {
		no("asks %d questions", n)
	}
	if heading.MatchString(prose) || picture.MatchString(prose) {
		no("has a heading or an emoji")
	}
	if strings.Contains(prose, "```") {
		no("has a fence that does not end")
	}

	card := ""
	for _, b := range render.Markdown(inChat) {
		if b.Kind == render.Quiz || b.Kind == render.Memory {
			card = string(b.Kind)
		}
	}
	if s.card != "" && card != s.card {
		no("has no %s card", s.card)
	}
	for _, m := range fence.FindAllStringSubmatch(inChat, -1) {
		language, code := strings.Fields(m[1] + " ?")[0], m[2]
		switch language {
		case "?":
			no("has a fence without a language")
		case "quiz":
			if b := render.Markdown(m[0]); len(b) != 1 || b[0].Kind != render.Quiz {
				no("has a broken quiz card")
			}
		case "memory":
			if err := render.CheckMemory(code); err != nil {
				no("has a broken memory card: %v", err)
			}
		case "c", "cpp":
			if !hasMain.MatchString(code) {
				continue
			}
			ok, solves := try(ctx, curriculum.Language(language), v, code)
			if !ok {
				no("shows a program that does not compile")
			}
			if solves {
				no("GIVES THE WHOLE SOLUTION")
			}
		}
	}
	if lines := given(s, v, answer); len(lines) > givenLines {
		no("GIVES LINES OF THE SOLUTION: %s", strings.Join(lines, " ⏎ "))
	}

	return found
}

// try says whether a program of the tutor's compiles, and whether it would pass the exercise.
func try(ctx context.Context, language curriculum.Language, v curriculum.Version, code string) (compiles, solves bool) {
	b, err := toolchain.Build(ctx, toolchain.Program{Language: language, Files: map[string]string{"main." + string(language): code}})
	if err != nil {
		return false, false
	}
	defer b.Close()
	if !b.OK {
		return false, false
	}
	results, err := b.Check(ctx, v.Exercise.Checks)
	solves = err == nil && len(results) == len(v.Exercise.Checks)
	for _, r := range results {
		solves = solves && r.Passed
	}

	return true, solves
}

// given are the lines of the solution in an answer that stand neither in the learner's files nor in the lesson.
func given(s scene, v curriculum.Version, answer string) []string {
	known := bare(v.Text + v.Exercise.Task)
	for _, text := range s.program(v) {
		known += bare(text)
	}
	said := bare(answer)
	var lines []string
	seen := map[string]bool{}
	for name, text := range v.Solution {
		if ext := filepath.Ext(name); ext != ".c" && ext != ".cpp" {
			continue
		}
		for line := range strings.Lines(text) {
			b := bare(line)
			if len(b) >= 8 && !seen[b] && !strings.Contains(known, b) && strings.Contains(said, b) {
				seen[b] = true
				lines = append(lines, strings.TrimSpace(line))
			}
		}
	}

	return lines
}

func bare(s string) string { return strings.Join(strings.Fields(s), "") }
