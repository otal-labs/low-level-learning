package render

import (
	"html"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestBlocks(t *testing.T) {
	got := Markdown("# Title\n\nText\n\n```c run\nint x = 1;\n```\n\nmore\n\n```quiz\n{\"question\":\"q\",\"options\":[\"a\",\"b\"],\"answer\":1}\n```\n\n```quiz\n{\"question\":\n```\n")
	kinds := make([]string, 0, len(got))
	for _, b := range got {
		kinds = append(kinds, string(b.Kind))
	}
	if s := strings.Join(kinds, " "); s != "text code text quiz code" {
		t.Fatalf("the blocks are %s", s)
	}
	if b := got[1]; b.Expect != "run" || b.Code != "int x = 1;\n" || !strings.Contains(b.HTML, `<span class="k`) {
		t.Errorf("the program is %+v", b)
	}
}

func TestTheLanguageHasOneName(t *testing.T) {
	for _, info := range []string{"cpp", "C++", "c++", "Cpp"} {
		if b := Markdown("```" + info + " run\nint x;\n```")[0]; b.Language != "cpp" || b.Expect != "run" {
			t.Errorf("%s: %+v", info, b)
		}
	}
}

func TestACardInAListIsNotLost(t *testing.T) {
	if b := Markdown("- a\n\n  ```quiz\n  {\"question\":\"q\",\"options\":[\"a\",\"b\"],\"answer\":1}\n  ```\n"); !strings.Contains(b[0].HTML, "question") {
		t.Errorf("%+v", b)
	}
}

// A stuck model writes empty lines without end, and the answer is rendered again with each piece. It took minutes for these.
func TestAGapInAProgramIsNoWork(t *testing.T) {
	code := "int main(void) {\n" + strings.Repeat("\n", 100_000) + "return 1;\n}\n"
	done := make(chan string, 1)
	go func() { done <- Highlight("c", code) }()
	select {
	case got := <-done:
		if text := tags.ReplaceAllString(got, ""); text != code || !strings.Contains(got, `<span class="k">return`) {
			t.Error("the program changed")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("it is not done")
	}
}

var tags = regexp.MustCompile(`<[^>]*>`)

func TestAProgramIsColouredWhileItArrives(t *testing.T) {
	for _, language := range []string{"c", "cpp", "cmake", "make", "sh", "console", "asm", "nasm"} {
		got := Markdown("Look:\n\n```" + language + "\n# if x\n$ mov eax, 1\nreturn \"half")
		if b := got[len(got)-1]; b.Kind != Code || !strings.Contains(b.HTML, "<span class=") {
			t.Errorf("%s: %+v", language, b)
		}
	}
}

func TestNothingFromAModelIsRunByThePage(t *testing.T) {
	for _, source := range []string{
		"<script>alert(1)</script>", "a <img src=x onerror=alert(1)> b", "[a](javascript:alert(1))",
		"![a](http://example.com/a.png)", "- a\n\n  ![a](http://example.com/a.png)", "```c\n<script>alert(1)</script>\n```", "```zig\n<script>alert(1)</script>\n```", "- a\n\n  ```x\n  <script>alert(1)</script>\n  ```",
	} {
		for _, b := range Markdown(source) {
			if strings.Contains(b.HTML, "<script") || strings.Contains(b.HTML, "<img") || strings.Contains(b.HTML, "javascript:") {
				t.Errorf("%q becomes %q", source, b.HTML)
			}
		}
	}
}

func TestTerminalUsesWhatThereIs(t *testing.T) {
	colours := Colours{"keyword": "#8f2c86"}
	for _, c := range []struct{ term, colorterm, want string }{
		{"xterm-256color", "truecolor", "\x1b[38;2;"}, {"xterm-256color", "", "\x1b[38;5;"}, {"xterm", "", "\x1b["},
	} {
		var b strings.Builder
		if err := Terminal(&b, "c", "return 0;\n", c.term, c.colorterm, colours); err != nil || !strings.Contains(b.String(), c.want) {
			t.Errorf("%s %s: %q, %v", c.term, c.colorterm, b.String(), err)
		}
	}
	var b strings.Builder
	if _ = Terminal(&b, "c", "return 0;\n", "dumb", "", colours); b.String() != "return 0;\n" {
		t.Errorf("a plain terminal got %q", b.String())
	}
}

func TestFencesWithoutALanguageAndTheEnd(t *testing.T) {
	got := Markdown("```\nmain.c:4:29: error: expected ';'\n```\n\n```\nbox ──▶ value\n```\n\n```\ngcc main.c -o app\n```\n\n## Remember\n\n- one `x`\n\n## More\n\ntext\n")
	kinds := make([]string, 0, len(got))
	for _, b := range got {
		kinds = append(kinds, string(b.Kind)+b.Language)
	}
	if s := strings.Join(kinds, " "); s != "message drawing codesh remember text" {
		t.Fatalf("the blocks are %s", s)
	}
	if !strings.Contains(got[0].HTML, `<span class="text-destructive">error: </span>expected &#39;;&#39;`) || strings.Contains(got[3].HTML, "Remember") {
		t.Errorf("%+v", got)
	}
}

func TestInline(t *testing.T) {
	for line, want := range map[string]string{
		"`*q = 5;` *not* <b>x</b>": "<code>*q = 5;</code> <em>not</em> <!-- raw HTML omitted -->x<!-- raw HTML omitted -->",
		"# no heading":             "# no heading",
		"1. no list <i>":           "1. no list &lt;i&gt;",
	} {
		if got := Inline(line); got != want {
			t.Errorf("%q is %q", line, got)
		}
	}
}

func TestMemoryIsWrittenByHand(t *testing.T) {
	blocks := Markdown("```memory\n" + `{"steps": [{"title": "before", "areas": [
		{"name": "frame of ` + "`main`" + `", "cells": [{"label": "n", "value": "2"}, {"label": "p", "to": "heap"}, {"label": "q", "to": "heap[1]"}]},
		{"name": "heap", "array": ["7", "8", ""], "note": "lives until ` + "`free(p)`" + `"}]}]}` + "\n```\n")
	if len(blocks) != 1 || blocks[0].Memory == nil {
		t.Fatalf("got %+v", blocks)
	}
	areas := blocks[0].Memory.Steps[0].Areas
	if areas[0].Cells[1].To != "1.0" || areas[0].Cells[2].To != "1.1" || !areas[1].Cells[2].Free {
		t.Errorf("the arrows or the free cell are wrong: %+v", areas)
	}
	if p := areas[0].Cells[2]; p.Value != areas[1].Cells[1].Address || !strings.HasPrefix(p.Value, "0x") {
		t.Errorf("a pointer does not hold the address of its target: %+v", areas)
	}
	want := "before. frame of main: n holds 2, p points at heap, q points at heap[1]. heap (side by side): 7, 8, free. lives until free(p)."
	if got := blocks[0].Memory.Words; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestABadAreaMarksItsCells(t *testing.T) {
	blocks := Markdown("```memory\n" + `{"areas": [{"name": "heap", "array": ["?", "?"], "bad": true}]}` + "\n```\n")
	if cells := blocks[0].Memory.Steps[0].Areas[0].Cells; !cells[0].Bad || !cells[1].Bad {
		t.Errorf("freed memory looks usable: %+v", cells)
	}
}

func TestCheckMemoryFindsMistakes(t *testing.T) {
	for name, code := range map[string]string{
		"not JSON":              `{"areas": [`,
		"nothing to draw":       `{"title": "x"}`,
		"an arrow to nowhere":   `{"areas": [{"cells": [{"label": "p", "to": "q"}]}]}`,
		"an unknown cell field": `{"areas": [{"cells": [{"label": "p", "vaule": "1"}]}]}`,
		"an unknown area field": `{"areas": [{"cels": ["1"], "array": ["1"]}]}`,
		"an area without cells": `{"areas": [{"name": "heap"}]}`,
	} {
		if CheckMemory(code) == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestCurlyQuotesInProseOnly(t *testing.T) {
	got := Markdown("Say \"hi\", it's `\"x\"` -- and so on...\n")[0].HTML
	want := "<p>Say &ldquo;hi&rdquo;, it&rsquo;s <code>&#34;x&#34;</code> -- and so on...</p>\n"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// A comparison puts coloured lines beside each other, so none may be lost, and a colour may not run on into the next.
func TestLinesAreThoseOfTheProgram(t *testing.T) {
	code := "/* one\n   two */\n\nint x = a<b; // é < ü\n\tputs(\"hi\\n\");\r\nno end"
	for _, language := range []string{"c", ""} {
		got := Lines(language, code, map[int][][2]int{4: {{8, 11}}})
		want := strings.Split(code, "\n")
		if len(got) != len(want) {
			t.Fatalf("there are %d lines: %q", len(got), got)
		}
		tags := regexp.MustCompile(`<[^>]*>`)
		for i, line := range got {
			if text := html.UnescapeString(tags.ReplaceAllString(line, "")); text != strings.TrimRight(want[i], "\r") {
				t.Errorf("line %d is %q, want %q", i+1, text, want[i])
			}
			if strings.Count(line, "<span") != strings.Count(line, "</span>") {
				t.Errorf("a colour runs on: %s", line)
			}
		}
		marked := ""
		for _, m := range regexp.MustCompile(`<mark>(.*?)</mark>`).FindAllStringSubmatch(got[3], -1) {
			marked += html.UnescapeString(tags.ReplaceAllString(m[1], ""))
		}
		if marked != "a<b" {
			t.Errorf("%q is marked in %s", marked, got[3])
		}
	}
}
