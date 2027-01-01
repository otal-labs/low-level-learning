package app

import (
	"cmp"
	"html"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/chat"
)

// Find looks through everything there is to read: the lessons, section by section, and the learner's conversations.
type Find struct {
	chats  *chat.Store
	course func() []passage

	mu sync.Mutex
	// read has the conversations as they were at the last search. Taking them apart is what takes the time.
	read map[chat.Summary]passage
}

// Hit is a place where the words are.
type Hit struct {
	// LessonID and Language are of the lesson, or of the one a conversation is about.
	LessonID string              `json:"lessonId"`
	Language curriculum.Language `json:"language"`
	// Section is a heading of the lesson, empty for the lesson itself.
	Section string `json:"section"`
	// ThreadID is a conversation's, empty for a lesson.
	ThreadID string `json:"threadId"`
	// Title and Stage say where it is, and Text is a piece with the words marked, as HTML that is safe to show.
	Title string `json:"title"`
	Stage string `json:"stage"`
	Text  string `json:"text"`
}

// passage is a section of a lesson, or a conversation.
type passage struct {
	Hit
	// text is without the marks of Markdown, and code is what its programs say.
	text, code string
}

const most = 12

// Search returns the places that have all the words, the best first. Of a section that both languages have it takes the one in the
// learner's language.
func (f *Find) Search(query string, language curriculum.Language) ([]Hit, error) {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return []Hit{}, nil
	}
	type scored struct {
		passage
		score int
	}
	var found []scored
	for _, p := range f.course() {
		if score := p.score(words); score > 0 {
			if p.Language == language {
				score += 5
			}
			found = append(found, scored{p, score})
		}
	}
	// A lesson that has the words in many sections is about them, and one that only mentions them is not.
	about := map[string]int{}
	for _, p := range found {
		about[p.LessonID]++
	}
	for i := range found {
		found[i].score += 3 * min(about[found[i].LessonID], 8)
	}
	talks, err := f.talks()
	for _, p := range talks {
		if score := p.score(words); score > 0 {
			found = append(found, scored{p, score})
		}
	}
	slices.SortStableFunc(found, func(a, b scored) int { return cmp.Compare(b.score, a.score) })
	hits := []Hit{}
	known := map[string]bool{}
	for _, p := range found {
		place := p.LessonID + "\n" + p.Section + "\n" + p.ThreadID
		if len(hits) == most {
			break
		}
		if known[place] {
			continue
		}
		known[place] = true
		if p.ThreadID == "" && p.Language != language {
			if i := slices.IndexFunc(found, func(o scored) bool {
				return o.LessonID == p.LessonID && o.Section == p.Section && o.Language == language
			}); i >= 0 {
				p = found[i]
			}
		}
		if p.Text = snippet(p.text, words); !strings.Contains(p.Text, "<mark>") && p.code != "" {
			if code := snippet(p.code, words); strings.Contains(code, "<mark>") {
				p.Text = code
			}
		}
		hits = append(hits, p.Hit)
	}

	return hits, err
}

// score is 0 when a word is missing. A title says most about what a place is about, then a heading.
func (p passage) score(words []string) int {
	title, section, text, code := strings.ToLower(p.Title), strings.ToLower(p.Section), strings.ToLower(p.text), strings.ToLower(p.code)
	score := 0
	for _, w := range words {
		inTitle, inSection, n := begins(title, w, 1), begins(section, w, 1), 3*begins(text, w, 4)+begins(code, w, 1)
		if inTitle+inSection+n == 0 {
			return 0
		}
		score += n + 60*inSection
		if p.Section == "" {
			score += 120 * inTitle
		} else {
			score += 20 * inTitle
		}
	}
	if whole := strings.Join(words, " "); len(words) > 1 && strings.Contains(title+"\n"+section+"\n"+text+"\n"+code, whole) {
		score += 80
	}

	return score
}

// begins counts where a word of the text begins with w, up to limit. "pointer" finds "pointers", and "int" does not find "print".
func begins(text, w string, limit int) int {
	n := 0
	for at := 0; n < limit; {
		i := strings.Index(text[at:], w)
		if i < 0 {
			break
		}
		at += i
		if before, _ := utf8.DecodeLastRuneInString(text[:at]); at == 0 || !inWord(before) || !startsWord(w) {
			n++
		}
		at += len(w)
	}

	return n
}

func inWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func startsWord(w string) bool {
	r, _ := utf8.DecodeRuneInString(w)

	return inWord(r)
}

// finder matches where a word of the text begins with one of these. What is a word's beginning is the same as in begins: the \b of Go
// knows only the letters of English.
func finder(words []string) *regexp.Regexp {
	all := make([]string, len(words))
	for i, w := range words {
		if all[i] = "(" + regexp.QuoteMeta(w) + ")"; startsWord(w) {
			all[i] = `(?:^|[^\pL\p{Nd}_])` + all[i]
		}
	}

	return regexp.MustCompile("(?i)" + strings.Join(all, "|"))
}

// found returns from where to where the next word is.
func found(words *regexp.Regexp, text string) (from, to int) {
	m := words.FindStringSubmatchIndex(text)
	for i := 2; i < len(m); i += 2 {
		if m[i] >= 0 {
			return m[i], m[i+1]
		}
	}

	return -1, -1
}

// snippet is the piece of the text around the words, marked.
func snippet(text string, words []string) string {
	marks := finder(words)
	at, _ := found(finder([]string{strings.Join(words, " ")}), text)
	if at < 0 {
		at, _ = found(marks, text)
	}
	from := max(0, at-36)
	if from > 0 {
		if i := strings.IndexByte(text[from:], ' '); i >= 0 && from+i < at {
			from += i + 1
		}
	}
	to := min(len(text), from+130)
	for from < to && !utf8.RuneStart(text[from]) {
		from++
	}
	for to < len(text) && !utf8.RuneStart(text[to]) {
		to--
	}
	var out strings.Builder
	if from > 0 {
		out.WriteString("…")
	}
	// Each piece is escaped by itself. Marks in text that is escaped already would fall into the middle of a &lt;.
	for rest := text[from:to]; ; {
		i, j := found(marks, rest)
		if i < 0 {
			out.WriteString(html.EscapeString(rest))

			return out.String()
		}
		out.WriteString(html.EscapeString(rest[:i]) + "<mark>" + html.EscapeString(rest[i:j]) + "</mark>")
		rest = rest[j:]
	}
}

var (
	fence  = regexp.MustCompile("(?s)```([a-z+]*)[^\n]*\n(.*?)```")
	signs  = regexp.MustCompile("`[^`\n]*`|[`*]|^#+ |\\|")
	spaces = regexp.MustCompile(`\s+`)
)

// plain is Markdown as somebody reads it, and the programs in it apart: a name in them is worth finding, and worth less than a sentence.
// Cards are left out.
func plain(markdown string) (text, code string) {
	text = fence.ReplaceAllStringFunc(markdown, func(f string) string {
		if m := fence.FindStringSubmatch(f); m[1] != "memory" && m[1] != "quiz" {
			code += m[2] + " "
		}

		return " "
	})

	text = signs.ReplaceAllStringFunc(text, func(sign string) string {
		if len(sign) > 1 && sign[0] == '`' { // a star in code is no mark of Markdown
			return sign[1 : len(sign)-1]
		}

		return ""
	})

	return tidied(text), tidied(code)
}

func tidied(s string) string { return strings.TrimSpace(spaces.ReplaceAllString(s, " ")) }

// lessons cuts the whole course into passages. It takes some milliseconds, and is done with the first search.
var lessons = sync.OnceValue(func() []passage {
	stages, err := curriculum.Stages()
	if err != nil {
		return nil // the page says so on Home
	}
	var all []passage
	for _, stage := range stages {
		for _, l := range stage.Lessons {
			for _, language := range l.Languages {
				v, err := curriculum.Open(l, language)
				if err != nil {
					continue
				}
				add := func(section, text string) {
					prose, code := plain(text)
					all = append(all, passage{Hit{LessonID: l.ID, Language: language, Section: section, Title: l.Title, Stage: stage.Title}, prose, code})
				}
				// A line that begins with ## inside a program is no heading, and no program of the course has one.
				parts := strings.Split(v.Text, "\n## ")
				_, first, _ := strings.Cut(parts[0], "\n")
				add("", l.Summary+" "+first)
				for _, part := range parts[1:] {
					heading, text, _ := strings.Cut(part, "\n")
					name, _ := plain(heading)
					add(name, text)
				}
				add("Exercise", v.Exercise.Title+". "+v.Exercise.Task)
			}
		}
	}

	return all
})

func (f *Find) talks() ([]passage, error) {
	list, err := f.chats.List("")
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	before := f.read
	f.read = make(map[chat.Summary]passage, len(list))
	all := make([]passage, 0, len(list))
	for _, s := range list {
		if p, ok := before[s]; ok {
			f.read[s] = p
			all = append(all, p)

			continue
		}
		t, err := f.chats.Get(s.ID)
		if err != nil {
			continue // it says so itself when it is opened
		}
		var text strings.Builder
		for _, m := range t.Messages {
			text.WriteString(m.Text + "\n")
		}
		prose, code := plain(text.String())
		p := passage{Hit{LessonID: s.LessonID, Language: s.Language, ThreadID: s.ID, Title: s.Title, Stage: "Conversation"}, prose, code}
		f.read[s] = p
		all = append(all, p)
	}

	return all, nil
}
