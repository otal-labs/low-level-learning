package live

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/otal-labs/low-level-learning/internal/toolchain"
)

// Mistakes are what Run would say about the code, without running it. There is one for a line: the others there mostly come from it.
func (h *Help) Mistakes(ctx context.Context, c Code) ([]toolchain.Diagnostic, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	s, err := h.show(ctx, c)
	if err != nil {
		return nil, err
	}
	var all []toolchain.Diagnostic
	for name, version := range s.versions {
		if !isSource(name) { // what is wrong in a header is said by who includes it, as in a run
			continue
		}
		p, err := s.wait(ctx, s.folder.uri(name), version)
		if err != nil {
			return nil, s.late(err)
		}
		for _, d := range p.Diagnostics {
			found, ok := s.folder.mistake(name, d, c.Files)
			if ok && !follows(d.Message, found, all, c.Files) {
				all = append(all, found)
			}
			// A text or a block that is not closed takes along what is behind it, and then nothing fits. Without a header GCC reads no further.
			if d.Code == "-Winvalid-pp-token" || d.Code == "pp_file_not_found" || ok && d.Code == "function_definition_not_allowed" {
				break
			}
		}
	}
	slices.SortStableFunc(all, func(a, b toolchain.Diagnostic) int {
		return cmp.Or(strings.Compare(a.File, b.File), a.Line-b.Line, strings.Compare(a.Severity, b.Severity)) // an error before a warning
	})

	return slices.CompactFunc(all, func(a, b toolchain.Diagnostic) bool { return a.File == b.File && a.Line == b.Line }), nil
}

var (
	unknown = regexp.MustCompile(`^(?:In template: )?(?:Use of undeclared identifier|Call to undeclared (?:library )?function|No (?:member|type|template) named) '(\w+)'(?: in namespace 'std'|; |$)`)
	words   = regexp.MustCompile(`\w+`)
)

// follows says whether a mistake only comes from one above it, which GCC then does not say: a name whose own line is wrong, or that was
// missed before, and an end that is missed behind all the code.
func follows(message string, d toolchain.Diagnostic, above []toolchain.Diagnostic, files map[string]string) bool {
	name := unknown.FindStringSubmatch(message)
	lines := strings.Split(files[d.File], "\n")
	if name == nil && strings.TrimSpace(strings.Join(lines[min(d.Line-1, len(lines)):], "")) != "" {
		return false
	}

	return slices.ContainsFunc(above, func(a toolchain.Diagnostic) bool {
		if name == nil || !isHeader(a.File) && (a.File != d.File || a.Line >= d.Line) {
			return name == nil && a.File == d.File && a.Line < d.Line
		}
		lines := strings.Split(files[a.File], "\n")

		return a.Line <= len(lines) && slices.Contains(words.FindAllString(lines[a.Line-1], -1), name[1])
	})
}

func (f folder) mistake(name string, d diagnostic, files map[string]string) (toolchain.Diagnostic, bool) {
	severity := map[int]string{1: "error", 2: "warning"}[d.Severity]
	if severity == "" || d.Source != "clang" || d.Code == "fatal_too_many_errors" {
		return toolchain.Diagnostic{}, false
	}
	at := d.Range.Start
	message := strings.TrimPrefix(d.Message, "In template: ")
	if inside, ok := strings.CutPrefix(message, "In included file: "); ok {
		if len(d.Related) == 0 {
			return toolchain.Diagnostic{}, false
		}
		message, at, name = inside, d.Related[0].Location.Range.Start, f.name(d.Related[0].Location.URI)
	}
	if _, own := files[name]; !own {
		return toolchain.Diagnostic{}, false
	}
	var notes []toolchain.Diagnostic
	for _, r := range d.Related {
		at := r.Location.Range.Start
		notes = append(notes, toolchain.Diagnostic{File: f.name(r.Location.URI), Line: at.Line + 1, Column: at.Character + 1, Severity: "note", Message: r.Message})
	}

	return toolchain.FromClang(toolchain.Diagnostic{File: name, Line: at.Line + 1, Column: at.Character + 1, Severity: severity, Message: message}, d.Code, notes, files)
}

// ask sends a question about a place in the code.
func (h *Help) ask(ctx context.Context, method string, c Code, at Place, result any) error {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	s, err := h.show(ctx, c)
	if err != nil {
		return err
	}

	return s.late(s.ask(ctx, "textDocument/"+method, map[string]any{
		"textDocument": map[string]any{"uri": s.folder.uri(at.File)}, "position": position{Line: at.Line - 1, Character: at.Column - 1},
	}, result))
}

// About is what a name is.
type About struct {
	// Code declares it. From is the header it comes from, and Says the first sentence its makers wrote about it.
	Code string
	From string
	Says string
}

var (
	declared  = regexp.MustCompile("(?s)```\\w*\n(.*?)\n?```")
	provided  = regexp.MustCompile("(?m)^provided by `(<[^`]+>)`")
	described = regexp.MustCompile(`^(?:@brief |\w+: +)?([A-Z].*?[.!?])(?:\s|$)`)
	escaped   = regexp.MustCompile(`\\([[:punct:]])`)
	guessed   = regexp.MustCompile("Type: `(?:[^`]*\\(aka ([^`]+)\\)|([^`]+))`")
	byAuto    = regexp.MustCompile(`^(?:const )?auto\b[ &*]*(\w+)`)
	// noise is what the makers of a library have to write and a learner does not need yet.
	noise    = regexp.MustCompile(`(?m)^// In .*\n|(?s:\n\n// Expands to.*)|^template <>\n|^(?:public|protected|private): |\b(?:extern|inline|constexpr|restrict|__restrict|_Nonnull|_Nullable)\b\s*|\b_{1,2}([a-z])`)
	walker   = regexp.MustCompile(`__gnu_cxx::__normal_iterator<(?:[^<>]|<[^<>]*>)*>`)
	brackets = regexp.MustCompile(`\(\s+`)
	spaces   = regexp.MustCompile(`[ \n]+`)
)

// plain is a declaration as a book would print it.
func plain(code string) string {
	code = noise.ReplaceAllString(walker.ReplaceAllString(code, "iterator"), "$1")
	if strings.Contains(code, "{") { // a type keeps its lines
		return strings.TrimSpace(code)
	}

	return strings.TrimSpace(brackets.ReplaceAllString(spaces.ReplaceAllString(code, " "), "("))
}

// About asks what the name at a place is. Code is empty when it is none. It leaves out what the learner is to find out: how large it is,
// and its value.
func (h *Help) About(ctx context.Context, c Code, at Place) (About, error) {
	var hover struct {
		Contents struct {
			Value string `json:"value"`
		} `json:"contents"`
	}
	if err := h.ask(ctx, "hover", c, at, &hover); err != nil {
		return About{}, err
	}

	return about(hover.Contents.Value), nil
}

func about(text string) About {
	all := declared.FindAllStringSubmatch(text, -1)
	if len(all) == 0 {
		return About{}
	}
	a := About{Code: plain(all[len(all)-1][1])}
	if m, kind := byAuto.FindStringSubmatch(a.Code), guessed.FindStringSubmatch(text); m != nil && kind != nil {
		a.Code = kind[1] + kind[2] + " " + m[1]
	}
	if m := provided.FindStringSubmatch(text); m != nil {
		a.From = m[1]
	}
	for _, part := range strings.Split(declared.ReplaceAllString(text, ""), "\n\n") {
		part = escaped.ReplaceAllString(strings.ReplaceAll(strings.TrimSpace(part), "\n", " "), "$1")
		if m := described.FindStringSubmatch(part); m != nil && !strings.HasPrefix(part, "Parameters:") && !strings.HasPrefix(part, "Type:") {
			a.Says = strings.NewReplacer("%", "", "@a ", "", "@c ", "", "`", "").Replace(m[1])

			break
		}
	}

	return a
}

// Signature is one way to call a function.
type Signature struct {
	// Label is how it is declared, and Parameters where in it each of them stands, in the units of the editor.
	Label      string
	Parameters [][2]int
}

// Takes asks what the function takes whose call is being written at a place, and which of it stands there now.
func (h *Help) Takes(ctx context.Context, c Code, at Place) (ways []Signature, way, parameter int, err error) {
	var help struct {
		Signatures []struct {
			Label      string `json:"label"`
			Parameters []struct {
				Label [2]int `json:"label"`
			} `json:"parameters"`
		} `json:"signatures"`
		ActiveSignature int `json:"activeSignature"`
		ActiveParameter int `json:"activeParameter"`
	}
	if err := h.ask(ctx, "signatureHelp", c, at, &help); err != nil {
		return nil, 0, 0, err
	}
	for _, s := range help.Signatures {
		// What it gives stands in front, as the learner writes it. The place of each parameter moves with what is left out.
		call, gives, _ := strings.Cut(s.Label, " -> ")
		units := utf16.Encode([]rune(call))
		text := func(from, to int) string {
			return string(utf16.Decode(units[min(from, len(units)):min(max(from, to), len(units))]))
		}
		g, at := Signature{}, 0
		if gives != "" {
			g.Label = gives + " "
		}
		for _, p := range s.Parameters {
			g.Label += text(at, p.Label[0])
			from := len(utf16.Encode([]rune(g.Label)))
			g.Label += plain(text(p.Label[0], p.Label[1]))
			g.Parameters = append(g.Parameters, [2]int{from, len(utf16.Encode([]rune(g.Label)))})
			at = p.Label[1]
		}
		g.Label += text(at, len(units))
		ways = append(ways, g)
	}

	return ways, help.ActiveSignature, help.ActiveParameter, nil
}

// Name is something that exists at a place in the code.
type Name struct {
	Text string
	// Kind is the number the protocol has for it, and Is its type or what it gives.
	Kind int
	Is   string
}

// kinds are those of names, in the numbers of the protocol: no keywords, no snippets and no whole lines.
var kinds = []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 13, 20, 21, 22, 25}

// Names asks which names could stand at a place.
func (h *Help) Names(ctx context.Context, c Code, at Place) ([]Name, error) {
	var list struct {
		Items []struct {
			Text   string `json:"filterText"`
			Kind   int    `json:"kind"`
			Detail string `json:"detail"`
			Edits  []any  `json:"additionalTextEdits"`
		} `json:"items"`
	}
	if err := h.ask(ctx, "completion", c, at, &list); err != nil {
		return nil, err
	}
	names := []Name{}
	seen := map[string]bool{}
	for _, i := range list.Items {
		// One that comes with an edit is in a header that is not included.
		if seen[i.Text] || len(i.Edits) > 0 || !slices.Contains(kinds, i.Kind) || strings.HasPrefix(i.Text, "_") || strings.HasPrefix(i.Detail, "_Float") {
			continue
		}
		seen[i.Text] = true
		names = append(names, Name{Text: i.Text, Kind: i.Kind, Is: i.Detail})
	}

	return names, nil
}
