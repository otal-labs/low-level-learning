package curriculum

import "strings"

// Expect is what has to happen to a program shown in a lesson.
type Expect string

// The expectations, as the word after the language of a code fence.
const (
	Runs    Expect = "run"
	Fails   Expect = "fails"
	Crashes Expect = "crash"
)

// Example is a program in a lesson's text.
type Example struct {
	Language Language
	Expect   Expect
	Code     string
	Line     int
	Stdin    string
	// Output is what it prints, nil when the text does not say.
	Output *string
}

// Examples finds the programs in a text that say what has to happen to them.
func Examples(text string) []Example {
	var out []Example
	var current *Example // the program an input or output fence belongs to
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		info, ok := strings.CutPrefix(lines[i], "```")
		if !ok {
			continue
		}
		start := i + 1
		for i++; i < len(lines) && lines[i] != "```"; i++ {
		}
		body := strings.Join(lines[start:min(i, len(lines))], "\n") + "\n"
		language, expect, _ := strings.Cut(strings.TrimSpace(info), " ")
		switch {
		case language == "input" && current != nil:
			current.Stdin = body
		case language == "output" && current != nil:
			current.Output, current = &body, nil
		case (language == string(C) || language == string(Cpp)) && expect != "":
			out = append(out, Example{Language: Language(language), Expect: Expect(expect), Code: body, Line: start})
			current = &out[len(out)-1]
		default:
			current = nil
		}
	}

	return out
}
