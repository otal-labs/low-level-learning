//go:build ignore

// Writes data.json, what the page's fake of the Go services answers with: go run src/fake/generate.go
package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/app"
	"github.com/otal-labs/low-level-learning/internal/diff"
	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/render"
)

type lesson struct {
	Lesson   curriculum.Lesson   `json:"lesson"`
	Language curriculum.Language `json:"language"`
	Text     []render.Block      `json:"text"`
	Task     []render.Block      `json:"task"`
	Exercise curriculum.Exercise `json:"exercise"`
	Starter  map[string]string   `json:"starter"`
	Files    map[string]string   `json:"files"`
	Title    string              `json:"title"`
	Hints    []string            `json:"hints"`
	Quiz     []render.QuizCard   `json:"quiz"`
}

type step struct {
	From   int            `json:"from"`
	Blocks []render.Block `json:"blocks"`
}

const answer = `A pointer is a variable whose value is an **address**: the place of something else in memory. That is all it is, a number
that says *where*.

` + "```c run\n#include <stdio.h>\n\nint main(void) {\n    int age = 30;\n    int *p = &age;   // p holds the address of age\n    *p = 31;         // go there, and store 31\n    printf(\"%d\\n\", age);\n    return 0;\n}\n```" + `

Two marks do the work. ` + "`&age`" + ` asks for the address of ` + "`age`" + `, and ` + "`*p`" + ` goes to the address that is in ` + "`p`" + `. While the program is at the
` + "`printf`" + ` line, memory looks like this:

` + "```memory\n{\"title\":\"At the `printf` line\",\"areas\":[{\"name\":\"Stack frame of `main`\",\"cells\":[{\"label\":\"age\",\"value\":\"31\"},{\"label\":\"p\",\"value\":\"0x7ffd1c\",\"to\":\"age\"}]}]}\n```" + `

Before we go on, try this one without running it.

` + "```quiz\n{\"question\":\"After `int *q = p;` and `*q = 5;` what is `age`?\",\"options\":[\"Still 31, because `q` is a copy\",\"5\",\"The address of `q`\"],\"answer\":1,\"why\":\"`q` is a copy of the address, so both pointers lead to the same `int`. Writing through either one changes `age`.\"}\n```" + `
`

const long = `Your loop reads one element too many. The array has room for five numbers, so the last index is 4, but the condition lets
` + "`i`" + ` become 5.

1. Look at the condition in line 6. For which value of ` + "`i`" + ` does the loop stop?
2. Count how often the body runs. Start at 0.
3. Compare that with the size in line 4.

| ` + "`i`" + ` | ` + "`marks[i]`" + ` | Is it yours? |
| --- | --- | --- |
| 0 to 4 | the five marks | yes |
| 5 | whatever is behind them | no |

> The sanitizer calls this a stack-buffer-overflow. It names the line where the read happened, which is not always the line with the mistake.

` + "```c crash\n#include <stdio.h>\n\nint main(void) {\n    int marks[5] = {61, 74, 58, 90, 83};\n    int sum = 0;\n    for (int i = 0; i <= 5; i++) {\n        sum += marks[i];\n    }\n    printf(\"average of a very long sentence that needs to be scrolled sideways because nobody broke it: %d\\n\", sum / 5);\n    return 0;\n}\n```" + `

` + "```memory\n{\"title\":\"One step past the end\",\"areas\":[{\"name\":\"Stack\",\"cells\":[{\"label\":\"marks[3]\",\"value\":\"90\"},{\"label\":\"marks[4]\",\"value\":\"83\"},{\"label\":\"past the end\",\"value\":\"?\",\"bad\":true},{\"label\":\"copy\",\"value\":\"0x5020\",\"to\":\"block\"}]},{\"name\":\"Heap\",\"cells\":[{\"label\":\"block\",\"value\":\"freed\",\"bad\":true},{\"label\":\"name\",\"value\":\"\\\"Ada\\\"\"}]}]}\n```" + `

What would you change?`

func main() {
	css := render.CSS()
	stages, err := curriculum.Stages()
	check(err)

	first, _ := curriculum.Find(stages, "first-program")
	lessons := map[string]lesson{}
	for _, l := range first.Languages {
		v, err := curriculum.Open(first, l)
		check(err)
		hints, quiz := []string{}, []render.QuizCard{}
		for _, h := range v.Exercise.Hints {
			hints = append(hints, render.Inline(h))
		}
		for _, q := range v.Exercise.Quiz {
			quiz = append(quiz, render.NewQuiz(q.Question, q.Options, q.Answer, q.Why, q.Memory))
		}
		lessons[string(l)] = lesson{first, l, render.Markdown(v.Text), render.Markdown(v.Exercise.Task), v.Exercise, v.Starter, v.Starter, render.Inline(v.Exercise.Title), hints, quiz}
	}

	steps := []step{}
	before := []render.Block{}
	for end := 9; ; end += 9 {
		end = min(end, len(answer))
		now := render.Markdown(answer[:end])
		from := 0
		for from < len(now) && from < len(before) && now[from].HTML == before[from].HTML && now[from].Kind == before[from].Kind {
			from++
		}
		if from < len(now) {
			steps = append(steps, step{from, now[from:]})
		}
		if before = now; end == len(answer) {
			break
		}
	}

	out, err := json.Marshal(map[string]any{
		"history": map[string]any{"code": codeVersions(), "memory": memoryVersions()},
		"css":     css, "grammar": map[string]any{"c": render.Grammar(false), "cpp": render.Grammar(true)}, "stages": stages, "lessons": lessons, "steps": steps,
		"answer": answer, "answerBlocks": render.Markdown(answer), "long": long, "nowhere": render.Markdown("```c run\n#include <stdio.h>\n\nint main(void) {\n    int *p = NULL;   // p points nowhere\n    if (p == NULL) {\n        printf(\"There is nothing to visit\\n\");\n    }\n    return 0;\n}\n```"), "longBlocks": render.Markdown(long),
	})
	check(err)
	check(os.WriteFile("src/fake/data.json", append(out, '\n'), 0o644))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// kept is a version as somebody would make one on the way through an exercise.
type kept struct {
	How    history.How `json:"how"`
	Passed bool        `json:"passed"`
	app.Comparison
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	Name    string `json:"name"`
}

func versions(memory bool, first []history.Part, steps []struct {
	how   history.How
	parts []history.Part
}) []kept {
	var all []kept
	for _, s := range steps {
		k := kept{How: s.how, Passed: s.how == "passed"}
		if k.Passed {
			k.How = history.Checked
		}
		if memory {
			k.Name = history.NameOfMemory(first, s.parts, s.how)
		}
		k.Comparison = app.Compared(curriculum.C, memory, first, s.parts, k.How)
		for _, c := range history.Changes(first, s.parts) {
			added, removed := diff.Count(c.Lines)
			k.Added, k.Removed = k.Added+added, k.Removed+removed
		}
		first = s.parts
		all = append(all, k)
	}

	return all
}

func codeVersions() []kept {
	file := func(body string) []history.Part {
		return []history.Part{{Name: "main.c", Text: "#include <stdio.h>\n\nint main(void) {\n" + body + "    return 0;\n}\n"}}
	}
	type step = struct {
		how   history.How
		parts []history.Part
	}

	return versions(false, file("    // TODO: print the sum of the numbers from 1 to 10\n"), []step{
		{history.Ran, file("    int sum = 0;\n    for (int i = 1; i < 10; i++) {\n        sum = sum + i\n    }\n    printf(\"%d\\n\", sum);\n")},
		{history.Ran, file("    int sum = 0;\n    for (int i = 1; i < 10; i++) {\n        sum = sum + i;\n    }\n    printf(\"%d\\n\", sum);\n")},
		{history.Checked, file("    int sum = 0;\n    for (int i = 1; i <= 10; i++) {\n        sum = sum + i;\n        printf(\"%d\\n\", sum);\n    }\n")},
		{"passed", file("    int sum = 0;\n    for (int i = 1; i <= 10; i++) {\n        sum = sum + i;\n    }\n    printf(\"%d\\n\", sum);\n")},
		{history.Wrote, file("    int total = 0;\n    for (int i = 1; i <= 10; i++) {\n        total = total + i;\n    }\n    printf(\"%d\\n\", total);\n")},
	})
}

func memoryVersions() map[string][]kept {
	type step = struct {
		how   history.How
		parts []history.Part
	}
	out := map[string][]kept{}
	// As src/fake/fake.ts has them now, with what they began with.
	for _, m := range [][4]string{
		{"a", "Assume nothing", "I have never programmed before.", "I have never programmed before. Use only what the lessons before this one taught."},
		{"b", "Draw memory", "Explain pointers with a drawing.", "Explain pointers with a drawing of the boxes."},
		{"c", "Ask me first", "Let me guess before you tell me.", "Let me predict what a program prints before you tell me."},
		{"d", "Calm pages", "One column, few lines.", "One column, few lines, a lot of room."},
	} {
		memory := func(text, on string) []history.Part {
			return []history.Part{{Name: "Title", Text: m[1]}, {Name: "Text", Text: text}, {Name: "Category", Text: "How you want to be taught"}, {Name: "Switched on", Text: on}}
		}
		steps := []step{{history.Made, memory(m[2], "yes")}, {history.Changed, memory(m[3], "yes")}, {history.Changed, memory(m[3], "no")}}
		if m[0] != "c" {
			steps = append(steps, step{history.Changed, memory(m[3], "yes")})
		}
		out[m[0]] = versions(true, nil, steps)
	}

	return out
}
