package render

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
)

// Rule is a step of the grammar of C and C++. The editor on the page gets the same rules, so that a program looks the same where it is
// read and where it is written. The patterns are what Go's side and a browser both understand.
type Rule struct {
	Pattern string `json:"pattern"`
	// Kinds has the kind of the whole match, or one for each group of it.
	Kinds []string `json:"kinds"`
	// Next is the state that begins after it, "pop" for back to the one before, and empty to stay.
	Next string `json:"next"`
}

// kinds are what a piece of a program can be, and what Chroma calls it, which gives it its colour.
var kinds = map[string]chroma.TokenType{
	"text": chroma.Text, "keyword": chroma.Keyword, "type": chroma.KeywordType, "constant": chroma.NameConstant,
	"function": chroma.NameFunction, "string": chroma.LiteralString, "escape": chroma.LiteralStringEscape, "number": chroma.LiteralNumber,
	"comment": chroma.Comment, "directive": chroma.CommentPreproc, "operator": chroma.Operator,
}

const (
	cKeywords = "auto break case const continue default do else enum extern for goto if inline register restrict return sizeof static struct " +
		"switch typedef union volatile while _Alignof _Alignas _Atomic _Static_assert"
	cppKeywords = " alignas alignof catch class co_await co_return co_yield concept consteval constexpr constinit const_cast decltype delete " +
		"dynamic_cast explicit export final friend mutable namespace new noexcept operator override private protected public " +
		"reinterpret_cast requires static_assert static_cast template this throw try typeid typename using virtual"
	types     = "void char short int long float double signed unsigned bool FILE _Bool"
	constants = "true false nullptr NULL EOF stdin stdout stderr errno"
	streams   = "cout|cin|cerr|clog|endl|flush|npos|nullopt"
	number    = `0[xX][0-9a-fA-F']+[uUlLzZ]*|0[bB][01']+[uUlLzZ]*|(?:\d[\d']*(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?[fFlLuUzZ]*`
)

func words(list string) string { return `\b(?:` + strings.Join(strings.Fields(list), "|") + `)\b` }

// Grammar is the rules of a language, by state. It begins in "root", and the first rule that fits counts.
func Grammar(cpp bool) map[string][]Rule {
	one := func(pattern, kind string) Rule { return Rule{Pattern: pattern, Kinds: []string{kind}} }
	to := func(pattern, kind, next string) Rule {
		return Rule{Pattern: pattern, Kinds: []string{kind}, Next: next}
	}
	keywords := cKeywords
	// The places in a printed text where a value comes in.
	gaps := []Rule{one(`%[-+#0]*(?:\d+|\*)?(?:\.(?:\d+|\*))?(?:hh|h|ll|l|z|j|t|L)?[diouxXeEfFgGaAcspn%]`, "escape")}
	if cpp {
		keywords += cppKeywords
		gaps = append(gaps, one(`\{\d*(?::[^{}"\\]*)?\}`, "escape"))
	}
	call := `(?=\s*(?:<[^<>;()]*>)?\()` // what comes before the round bracket of a call

	root := []Rule{
		one(`\s+`, "text"),
		one(`//[^\n]*`, "comment"),
		to(`/\*`, "comment", "comment"),
		to(`#[ \t]*include\b`, "directive", "include"),
		one(`#[ \t]*[a-z]+\b`, "directive"),
		to(`R"\(`, "string", "raw"),
		to(`(?:u8|[LuU])?"`, "string", "string"),
		one(`'\\[^'\n]+'`, "escape"),
		one(`'[^'\n]+'`, "string"),
		one(number, "number"),
		{Pattern: `\b(struct|union|enum|class)(\s+)([A-Za-z_]\w*)`, Kinds: []string{"keyword", "text", "type"}},
		one(words(types), "type"),
		one(words(keywords), "keyword"),
		one(words(constants), "constant"),
		one(`\b[A-Z][A-Z0-9_]+\b`, "constant"),
		one(`\b(?:size|ssize|ptrdiff|time|pid|socklen|off|mode|u?int(?:ptr|max|8|16|32|64)|pthread(?:_\w+)?)_t\b`, "type"),
	}
	if cpp {
		root = append(root,
			Rule{Pattern: `\b(std::)((?:\w+::)*)(` + streams + `)\b`, Kinds: []string{"text", "text", "constant"}},
			Rule{Pattern: `\b(std::)((?:\w+::)*)(\w+)` + call, Kinds: []string{"text", "text", "function"}},
			Rule{Pattern: `\b(std::)((?:\w+::)*)(\w+)`, Kinds: []string{"text", "text", "type"}},
		)
	}
	root = append(root,
		one(`\b[A-Za-z_]\w*`+call, "function"),
		one(`\b[A-Z]\w*\b`, "type"),
		one(`[A-Za-z_]\w*`, "text"),
		one(`[-+*/%=<>!&|^~?:]+`, "operator"),
		one(`[^\s]`, "text"),
	)

	return map[string][]Rule{
		"root":    root,
		"comment": {one(`[^*\n]+`, "comment"), to(`\*/`, "comment", "pop"), one(`[*\n]`, "comment")},
		"include": {one(`[ \t]+`, "text"), to(`<[^>\n]*>|"[^"\n]*"`, "string", "pop"), to(`\S`, "text", "pop"), to(`\n`, "text", "pop")},
		"string": append([]Rule{one(`\\(?:x[0-9a-fA-F]+|[0-7]{1,3}|[^\n])`, "escape")}, append(gaps,
			to(`"`, "string", "pop"), to(`\n`, "text", "pop"), one(`[^"\\%{\n]+`, "string"), one(`[^\n]`, "string"))...),
		"raw": {to(`\)"`, "string", "pop"), one(`[^)\n]+`, "string"), one(`[)\n]`, "string")},
	}
}

// lexer is the same grammar for Chroma.
func lexer(name string, cpp bool) chroma.Lexer {
	rules := chroma.Rules{}
	for state, list := range Grammar(cpp) {
		for _, r := range list {
			var emit chroma.Emitter = kinds[r.Kinds[0]]
			if len(r.Kinds) > 1 {
				groups := make([]chroma.Emitter, len(r.Kinds))
				for i, k := range r.Kinds {
					groups[i] = kinds[k]
				}
				emit = chroma.ByGroups(groups...)
			}
			var next chroma.Mutator
			switch r.Next {
			case "":
			case "pop":
				next = chroma.Pop(1)
			default:
				next = chroma.Push(r.Next)
			}
			rules[state] = append(rules[state], chroma.Rule{Pattern: r.Pattern, Type: emit, Mutator: next})
		}
	}

	return chroma.MustNewLexer(&chroma.Config{Name: name, EnsureNL: false}, func() chroma.Rules { return rules })
}
