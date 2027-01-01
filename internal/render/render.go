package render

import (
	"bytes"
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Kind says which fields of a Block count.
type Kind string

// The kinds.
const (
	Text   Kind = "text"
	Code   Kind = "code"
	Quiz   Kind = "quiz"
	Memory Kind = "memory"
	// Message is what a compiler or a sanitizer says, Drawing a picture made of letters. Both are fences without a language.
	Message Kind = "message"
	Drawing Kind = "drawing"
	// Remember is what stands below the heading "Remember".
	Remember Kind = "remember"
)

// Block is a piece of a text, in order.
type Block struct {
	Kind Kind `json:"kind"`
	// HTML is the text, or the coloured code for inside a pre element. It is safe to show.
	HTML string `json:"html"`
	// Code, Language and Expect belong to "code": the program as written, and the words behind the fence.
	Code     string `json:"code"`
	Language string `json:"language"`
	Expect   string `json:"expect"`
	// Quiz and Memory are the cards.
	Quiz   *QuizCard   `json:"quiz"`
	Memory *MemoryCard `json:"memory"`
}

// QuizCard is a question to answer. Answer is the index of the right option. The texts are HTML, and safe to show.
type QuizCard struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
	Answer   int      `json:"answer"`
	Why      string   `json:"why"`
	// Memory is a drawing that the question is about, or nil.
	Memory *MemoryCard `json:"memory"`
}

// Raw HTML is left out: a model wrote some of the texts. goldmark also drops javascript: links.
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.NewTypographer(extension.WithTypographicSubstitutions(map[extension.TypographicPunctuation][]byte{
		extension.EnDash: nil, extension.EmDash: nil, extension.Ellipsis: nil, extension.LeftAngleQuote: nil, extension.RightAngleQuote: nil,
	}))),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(fences{}, 100))),
)

// Markdown turns a text into blocks. It never fails: what it cannot read is shown as it is written. A text that is
// still arriving works too, with an open fence as code.
func Markdown(source string) []Block {
	src := []byte(source)
	doc := markdown.Parser().Parse(text.NewReader(src))
	blocks := []Block{}
	var run bytes.Buffer
	kind := Text
	flush := func() {
		if run.Len() > 0 {
			blocks = append(blocks, Block{Kind: kind, HTML: run.String()})
			run.Reset()
		}
	}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level < 3 {
			flush()
			kind = Text
			if string(h.Lines().Value(src)) == "Remember" {
				kind = Remember // the page has the heading
				continue
			}
		}
		if fence, ok := n.(*ast.FencedCodeBlock); ok {
			flush()
			blocks = append(blocks, block(fence, src))
			continue
		}
		if err := markdown.Renderer().Render(&run, src, n); err != nil {
			run.WriteString("<p>This part could not be shown.</p>")
		}
	}
	flush()

	return blocks
}

func block(fence *ast.FencedCodeBlock, src []byte) Block {
	code := string(fence.Lines().Value(src))
	info := ""
	if fence.Info != nil {
		info = string(fence.Info.Value(src))
	}
	language, expect, _ := strings.Cut(strings.TrimSpace(info), " ")
	language = strings.ToLower(language)
	if language == "c++" || language == "cc" || language == "cxx" {
		language = "cpp" // what the page looks for to offer a Run button
	}
	switch Kind(language) {
	case Quiz:
		card := QuizCard{}
		if json.Unmarshal([]byte(code), &card) == nil && len(card.Options) > 1 && card.Answer >= 0 && card.Answer < len(card.Options) {
			return Block{Kind: Quiz, Quiz: card.ready()}
		}
	case "":
		if kind := unnamed(code); kind != Code {
			return Block{Kind: kind, HTML: marked(code), Code: code}
		}
		language = "sh"
	case Memory:
		if card, _ := readMemory(code); card != nil {
			return Block{Kind: Memory, Memory: card}
		}
	}
	if Kind(language) == Quiz || Kind(language) == Memory {
		language = "json"
	}

	return Block{Kind: Code, HTML: Highlight(language, code), Code: code, Language: language, Expect: expect}
}

// longCode is how much code in a sentence may go to the next line in parts. What is shorter stays in one piece.
const longCode = 36

// fences colours code that stands inside something else, such as a list, and marks long code in a sentence. It also
// leaves pictures out: loading one would tell a stranger's server what a model put into its address.
type fences struct{}

// RegisterFuncs is for goldmark.
func (fences) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindCodeSpan, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var code []byte
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			code = append(code, c.(*ast.Text).Value(src)...)
		}
		class := ""
		if len(code) > longCode {
			class = ` class="long"`
		}
		_, _ = w.WriteString("<code" + class + ">" + html.EscapeString(strings.ReplaceAll(string(code), "\n", " ")) + "</code>")

		return ast.WalkSkipChildren, nil
	})
	r.Register(ast.KindFencedCodeBlock, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			b := block(n.(*ast.FencedCodeBlock), src)
			if b.Quiz != nil || b.Memory != nil { // a card has no HTML, and there is no place for one here
				b.HTML = Highlight("json", string(n.Lines().Value(src)))
			}
			_, _ = w.WriteString(`<pre class="chroma"><code>` + b.HTML + "</code></pre>\n")
		}

		return ast.WalkSkipChildren, nil
	})
	r.Register(ast.KindImage, func(util.BufWriter, []byte, ast.Node, bool) (ast.WalkStatus, error) {
		return ast.WalkContinue, nil // its description stays
	})
}

var (
	messageLine = regexp.MustCompile(`(?m)^\S*?[\w./]+:\d+(:\d+)?:|\b(error|warning): |Sanitizer|undefined reference|multiple definition of|terminate called|Assertion |^\s*#\d+ |leak of `)
	commandLine = regexp.MustCompile(`^\s*(\$ |gcc |g\+\+ |clang|\./|make\b|cmake |ctest )`)
	loud        = regexp.MustCompile(`\b(error|ERROR|runtime error|warning): `)
)

// unnamed says what a fence without a language holds. Code stands for commands to type.
func unnamed(code string) Kind {
	switch {
	case messageLine.MatchString(code):
		return Message
	case commandLine.MatchString(code):
		return Code
	}

	return Drawing
}

// marked is a plain text with the words of a compiler that say how bad it is in their colours.
func marked(code string) string {
	return loud.ReplaceAllStringFunc(html.EscapeString(code), func(word string) string {
		class := "text-destructive"
		if strings.HasPrefix(word, "warning") {
			class = "text-warn"
		}

		return `<span class="` + class + `">` + word + "</span>"
	})
}

// Inline is a line of Markdown as HTML, for titles, questions and hints. It is safe to show.
func Inline(line string) string {
	var b bytes.Buffer
	src := []byte(strings.TrimSpace(line))
	doc := markdown.Parser().Parse(text.NewReader(src))
	p, ok := doc.FirstChild().(*ast.Paragraph)
	if !ok || p.NextSibling() != nil || markdown.Renderer().Render(&b, src, p) != nil {
		return html.EscapeString(line)
	}

	return strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(b.String()), "<p>"), "</p>")
}

// NewQuiz is a question of a lesson, ready to show.
func NewQuiz(question string, options []string, answer int, why string, memory json.RawMessage) QuizCard {
	card := QuizCard{Question: question, Options: slices.Clone(options), Answer: answer, Why: why}
	if len(memory) > 0 {
		_ = json.Unmarshal(memory, &card.Memory) // the test of the lessons reads each of them
	}

	return *card.ready()
}

func (c *QuizCard) ready() *QuizCard {
	c.Question, c.Why = Inline(c.Question), Inline(c.Why)
	if c.Memory != nil {
		c.Memory, _ = c.Memory.ready(nil)
	}
	for i := range c.Options {
		c.Options[i] = Inline(c.Options[i])
	}

	return c
}
