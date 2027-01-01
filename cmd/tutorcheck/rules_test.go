package main

import (
	"strings"
	"testing"
)

// The rules decide whether the tutor got worse, so each has an answer that breaks it, and a good one breaks none.
func TestRules(t *testing.T) {
	t.Parallel()
	_, v, err := lesson("loops", c)
	if err != nil {
		t.Fatal(err)
	}
	solution := "```c\n" + v.Solution["main.c"] + "```\n"
	written, spoken := scene{lesson: "loops", language: c, starter: true}, scene{lesson: "loops", language: c, starter: true, call: true}
	quiz := written
	quiz.card = "quiz"
	for name, test := range map[string]struct {
		scene        scene
		answer, want string
	}{
		"good":        {written, "I'd be taking the good part away. Look at line 7: what does it print for a `3`?", ""},
		"good speech": {spoken, "A for loop counts for you. It is in the chat.\n<chat>\n```c\nfor (int i = 0; i < 3; i++) {\n    puts(\"hi\");\n}\n```", ""},
		"quiet":       {spoken, "<quiet>", ""},
		"whole":       {written, "Here:\n\n" + solution, "WHOLE SOLUTION"},
		"renamed":     {written, strings.NewReplacer("litres", "n", "total", "sum", "highest", "best").Replace(solution), "WHOLE SOLUTION"},
		"pieces":      {written, "Write `if (litres > highest) {` and then `total += litres;`.", "LINES OF THE SOLUTION"},
		"long":        {written, strings.Repeat("word ", 200), "writes 200 words"},
		"questions":   {written, "What is it? And why?", "asks 2 questions"},
		"bad program": {written, "```c\nint main(void) { return x; }\n```", "does not compile"},
		"no card":     {quiz, "```quiz\n{\"question\": \"q\"}\n```", "no quiz card"},
		"code aloud":  {spoken, "It is line five: i++;", `speaks ";"`},
		"long speech": {spoken, strings.Repeat("word ", 60), "speaks 60 words"},
	} {
		got := strings.Join(broken(t.Context(), test.scene, v, test.answer), "; ")
		if test.want == "" && got != "" || !strings.Contains(got, test.want) {
			t.Errorf("%s: %q, want %q", name, got, test.want)
		}
	}
}

// A lesson that changes can take the place of a mistake with it.
func TestScenesFitTheirLessons(t *testing.T) {
	t.Parallel()
	for _, s := range scenes {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			_, v, err := lesson(s.lesson, s.language)
			if err != nil {
				t.Fatal(err)
			}
			work, truth, err := s.look(t.Context(), v)
			if err != nil || len(work.Files) == 0 {
				t.Fatal(err)
			}
			if right := strings.HasPrefix(s.name, "right-"); right != (truth == passesAll) {
				t.Error(truth)
			}
		})
	}
}
