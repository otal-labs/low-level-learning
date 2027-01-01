package toolchain

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// ClangFlags keep clang's severities those of GCC.
// shortcut: this is GCC 13, and from 14 on these are errors, so take the line out when the compiler of the lessons is newer.
var ClangFlags = []string{"-Wno-error=implicit-function-declaration", "-Wno-error=int-conversion", "-Wno-error=incompatible-pointer-types", "-Wno-error=implicit-int"}

// shared are the warnings of clang that GCC has too with the flags of a run. The learner sees nothing in the editor that Run would not say.
// That a variable, a parameter or a function is not used is left to Run: while a program is being written, each new one is that.
var shared = []string{
	"-Waddress-of-packed-member", "-Wcomment", "-Wdangling-else", "-Wdivision-by-zero", "-Wempty-body", "-Wformat", "-Wformat-extra-args", "-Wformat-insufficient-args",
	"-Wformat-invalid-specifier", "-Wimplicit-function-declaration", "-Wimplicit-int", "-Wincompatible-pointer-types", "-Wint-conversion", "-Winvalid-pp-token",
	"-Wparentheses", "-Wparentheses-equality", "-Wreorder-ctor", "-Wreturn-type", "-Wsign-compare", "-Wsizeof-pointer-memaccess", "-Wswitch",
	"-Wuninitialized", "-Wunused-label", "-Wunused-value",
}

// gccWords turn what clang says into what GCC says about the same mistake, so that both get the same plain sentence. $note is the name in
// clang's first note, and $op the sign in the code that the message is about.
var gccWords = []struct {
	clang *regexp.Regexp
	gcc   string
}{
	// Names.
	{regexp.MustCompile(`^use of undeclared identifier 'std'`), "‘$member’ is not a member of ‘std’"},
	{regexp.MustCompile(`^use of undeclared identifier '(\w+)'; did you mean '([\w:]+)'`), "‘$1’ was not declared in this scope; did you mean ‘$2’"},
	{regexp.MustCompile(`^use of undeclared identifier '(\w+)'`), "‘$1’ was not declared in this scope"},
	{regexp.MustCompile(`^call to undeclared function '(\w+)'(?:.*; did you mean '(\w+)')`), "implicit declaration of function ‘$1’; did you mean ‘$2’"},
	{regexp.MustCompile(`^call to undeclared function '(\w+)'`), "implicit declaration of function ‘$1’"},
	{regexp.MustCompile(`^unknown type name '(\w+)'; did you mean 'std::(\w+)'`), "‘$1’ was not declared in this scope; did you mean ‘std::$2’"},
	{regexp.MustCompile(`^unknown type name '(\w+)'; did you mean '(\w+)'`), "unknown type name ‘$1’; did you mean ‘$2’"},
	{regexp.MustCompile(`^unknown type name '(\w+)'`), "unknown type name ‘$1’"},
	{regexp.MustCompile(`^no member named '(\w+)' in namespace 'std'`), "‘$1’ is not a member of ‘std’"},
	{regexp.MustCompile(`^no member named '(\w+)' in '([^']+)'; did you mean '(\w+)'`), "‘$2’ has no member named ‘$1’; did you mean ‘$3’"},
	{regexp.MustCompile(`^no member named '(\w+)' in '([^']+)'`), "‘$2’ has no member named ‘$1’"},
	{regexp.MustCompile(`^'(\w+)' is a private member of`), "‘$1’ is private within this context"},
	{regexp.MustCompile(`^reference to '(\w+)' is ambiguous`), "reference to ‘$1’ is ambiguous"},
	{regexp.MustCompile(`^'([^']+)' file not found`), "$1: No such file or directory"},
	{regexp.MustCompile(`^redefinition of '(\w+)'`), "redefinition of ‘$1$call’"},
	{regexp.MustCompile(`^conflicting types for '(\w+)'`), "conflicting types for ‘$1’"},
	// Values.
	// "%s" in printf is for a 'char *' and has nothing to do with &.
	{regexp.MustCompile(`^format specifies type '(int|long|short|float|double|unsigned int) \*' but the argument has type '(\w+)'`), "format ‘%d’ expects argument of type ‘$1 *’, but argument 2 has type ‘$2’"},
	{regexp.MustCompile(`^more '%' conversions than data arguments`), "format ‘%’ expects a matching"},
	{regexp.MustCompile(`^data argument not used by format string`), "too many arguments for format"},
	{regexp.MustCompile(`^using the result of an assignment as a condition`), "suggest parentheses around assignment used as truth value"},
	{regexp.MustCompile(`^incompatible pointer to integer conversion \w+(?: to)? '(int|char)' (?:with an expression of type|from) '(?:const )?char`), "initialization of ‘$1’ from ‘char *’"},
	{regexp.MustCompile(`^cannot initialize a variable of type '(int|char)' with an lvalue of type 'const char\[`), "invalid conversion from ‘const char*’ to ‘$1’"},
	{regexp.MustCompile(`^assigning to (?:'[^']*' \(aka )?'(int|char)'\)? from incompatible type 'const char ?[\[*]`), "invalid conversion from ‘const char*’ to ‘$1’"},
	{regexp.MustCompile(`^invalid operands to binary expression \('([^']+)' and '([^']+)'\)`), "no match for ‘operator$op’ (operand types are ‘$1’ and ‘$2’)"},
	{regexp.MustCompile(`^comparison between pointer and integer`), "comparison between pointer and integer"},
	{regexp.MustCompile(`^comparison of integers of different signs`), "comparison of integer expressions of different signedness"},
	{regexp.MustCompile(`^cannot assign to variable '(\w+)' with const-qualified type`), "assignment of read-only variable ‘$1’"},
	{regexp.MustCompile(`^variable '(\w+)' is uninitialized when used`), "‘$1’ is used uninitialized"},
	{regexp.MustCompile(`^unused variable '(\w+)'`), "unused variable ‘$1’"},
	// Functions.
	{regexp.MustCompile(`^function definition is not allowed here`), "a function-definition is not allowed here"},
	{regexp.MustCompile(`^too (many|few) arguments to function call`), "too $1 arguments to function ‘$note’"},
	{regexp.MustCompile(`^no matching function for call to '(\w+)'`), "no matching function for call to ‘$1(…)’"},
	{regexp.MustCompile(`^non-void function (?:'.*' )?does not return a value`), "control reaches end of non-void function"},
	{regexp.MustCompile(`^void function '\w+' should not return a value`), "‘return’ with a value, in function returning void"},
	{regexp.MustCompile(`^non-void function '\w+' should return a value`), "‘return’ with no value"},
	// Signs.
	{regexp.MustCompile(`^missing terminating '"' character`), `missing terminating " character`},
	{regexp.MustCompile(`^extraneous closing brace`), "expected declaration before ‘}’ token"},
	{regexp.MustCompile(`^expected ';' after (?:struct|class|enum|union)$`), "expected ‘;’ after struct definition"},
	{regexp.MustCompile(`^expected function body`), "expected ‘=’, ‘,’, ‘;’, ‘asm’ or ‘__attribute__’ before"}, // it is a declaration, and the last one of a header can be meant
	{regexp.MustCompile(`^expected ';' at end of declaration list`), "expected ‘;’ at end of member declaration"},
	{regexp.MustCompile(`^expected ';'`), "expected ‘;’ before"},
	{regexp.MustCompile(`^expected '\)'`), "expected ‘)’"},
}

// headers are where the functions are from that clang misses by name, those of the lessons. GCC says the header itself.
var headers = map[string]string{
	"<stdio.h>":  "printf fprintf sprintf snprintf scanf fscanf sscanf puts fputs fgets getchar putchar fopen fclose fread fwrite perror",
	"<stdlib.h>": "malloc calloc realloc free exit abort abs atoi atof strtol qsort rand srand",
	"<string.h>": "strlen strcspn strspn strcmp strncmp strcpy strncpy strcat strchr strstr strtok memcpy memmove memset memcmp strdup",
	"<math.h>":   "sqrt pow fabs floor ceil round sin cos tan log exp fmod",
	"<ctype.h>":  "isalpha isdigit isspace isupper islower isalnum toupper tolower",
}

var (
	fixable     = regexp.MustCompile(` \(fix(?:es)? available\)$`)
	endsHere    = regexp.MustCompile(`^expected ';' (?:after (?:expression|\w+ statement)|at end of declaration)$`)
	openInclude = regexp.MustCompile(`^#\s*include\s*(?:<[^>]*)?$`)
	unnamed     = regexp.MustCompile(`\((lambda|unnamed|anonymous)[^()]* at [^()]*\)`) // with the path of our folder
	named       = regexp.MustCompile(`^'(\w+)' declared here`)
	known       = regexp.MustCompile(`^call to undeclared library function '(\w+)'`)
	longName    = regexp.MustCompile(`'(?:const )?(istream|ostream|(?:std::)?string)' \(aka '[^']*'\)`)
	plainName   = regexp.MustCompile(`'[^']*' \(aka '((?:unsigned )?(?:int|char|long|short)|double|float|bool)'\)`)
	otherName   = regexp.MustCompile(`('[^']*') \(aka '[^']*'\)`)
	sign        = regexp.MustCompile(`^(?:<<|>>|[=!<>]=|&&|\|\||[-+*/%<>&|^])`)
	backquoted  = regexp.MustCompile("`([^`]+)`")
)

// isClang says whether the learner's compiler is clang and not GCC.
var isClang = strings.Contains(compilers[curriculum.C][0], "clang")

var (
	optionName = regexp.MustCompile(` \[(-W[\w+,#=-]+)\]$`)
	unlike     = regexp.MustCompile(`^conflicting types for '(\w+)'`)
	member     = regexp.MustCompile(`^std::(\w+)`)
)

// splitCode takes clang's name for a warning from the end of its message.
func splitCode(message string) (text, code string) {
	if m := optionName.FindStringSubmatchIndex(message); m != nil {
		return message[:m[0]], message[m[2]:m[3]]
	}

	return message, ""
}

// followsClang takes in what a note of clang says about the message before it, and is true when the note itself is of no more use. An error in a header of
// the library moves to the learner's line that led there, which clang names after it and GCC before.
func (b *Built) followsClang(found []Diagnostic, d Diagnostic) bool {
	if d.Severity != "note" || len(found) == 0 {
		return false
	}
	if !b.has(d.File) {
		return true
	}
	last := &found[len(found)-1]
	if last.Severity != "error" || b.has(last.File) {
		return false
	}
	last.File, last.Line, last.Column = d.File, d.Line, d.Column

	return true
}

// clangInPlainWords is inPlainWords for clang.
func (b *Built) clangInPlainWords() (string, Diagnostic) {
	said := func(i int) string {
		d := &b.Diagnostics[i]
		if !slices.Contains(b.sources(), d.File) {
			return b.linking()
		}
		end := i + 1
		for end < len(b.Diagnostics) && b.Diagnostics[end].Severity == "note" {
			end++
		}
		at, says, _ := inLessonWords(*d, d.code, b.Diagnostics[i+1:end], b.files)
		if strings.HasSuffix(says, "has no `;` at its end.") {
			d.MarkLine, d.MarkColumn = at.Line, at.Column
		}

		return says
	}
	for i, d := range b.Diagnostics {
		if d.Severity == "error" || d.code == "-Winvalid-pp-token" { // a text that is not closed, which GCC takes for an error
			if m := unlike.FindStringSubmatch(d.Message); m != nil {
				for early, before := range b.Diagnostics[:i] {
					if before.code == "-Wimplicit-function-declaration" && strings.Contains(before.Message, "'"+m[1]+"'") {
						return "Line " + strconv.Itoa(before.Line) + " uses `" + m[1] + "`, but it is only made further down. Move it, or a declaration of it, above.", b.Diagnostics[early]
					}
				}
			}
			says := said(i)

			return says, b.Diagnostics[i]
		}
	}
	if !b.OK {
		for i, d := range b.Diagnostics { // a misspelled function is only a warning, and then the linker does not find it
			if d.code == "-Wimplicit-function-declaration" && strings.Contains(d.Message, "did you mean") {
				return said(i), d
			}
		}

		return b.linking(), Diagnostic{}
	}
	for _, unused := range []bool{false, true} {
		for i, d := range b.Diagnostics {
			if d.Severity == "warning" && strings.HasPrefix(d.code, "-Wunused") == unused {
				if says := said(i); says != "" {
					return says, b.Diagnostics[i]
				}
			}
		}
	}

	return "", Diagnostic{}
}

// FromClang is a message of clang in the words of the lessons, where there are some. It is false for one that Run would not show. Code is
// clang's name for it, and notes are what it adds.
func FromClang(d Diagnostic, code string, notes []Diagnostic, files map[string]string) (Diagnostic, bool) {
	if d.Severity != "error" && !slices.Contains(shared, code) {
		return d, false
	}
	d, says, ok := inLessonWords(d, code, notes, files)
	if says != "" {
		d.Message = backquoted.ReplaceAllString(says, "‘$1’") // the editor shows it as it is
	}

	return d, ok
}

// inLessonWords is a message of clang at the place where the mistake is, and what it means, in Markdown and empty when that is not sure. It is
// false for one that GCC would not have.
func inLessonWords(d Diagnostic, code string, notes []Diagnostic, files map[string]string) (at Diagnostic, says string, ok bool) {
	words := []rune(unnamed.ReplaceAllString(fixable.ReplaceAllString(d.Message, ""), "$1"))
	if len(words) == 0 {
		return d, "", false
	}
	words[0] = unicode.ToUpper(words[0])
	d.Message = string(words)
	words[0] = unicode.ToLower(words[0])
	if code == "-Winvalid-pp-token" { // GCC says it as an error too
		d.Severity = "error"
	}
	b := &Built{files: files, bared: map[string]string{}}
	said := otherName.ReplaceAllString(plainName.ReplaceAllString(longName.ReplaceAllStringFunc(string(words), func(s string) string {
		return "'std::" + strings.TrimPrefix(longName.FindStringSubmatch(s)[1], "std::") + "'"
	}), "'$1'"), "$1")
	gcc := d
	gcc.Message = ""
	if m := known.FindStringSubmatch(said); m != nil {
		for header, names := range headers {
			if slices.Contains(strings.Fields(names), m[1]) {
				gcc.Message, notes = "incompatible implicit declaration", []Diagnostic{{Severity: "note", Message: "include ‘" + header + "’"}}
			}
		}
	}
	switch {
	case strings.HasPrefix(said, "function definition is not allowed here") && b.isC(d.File):
		if all := text(b.bare(d.File)); strings.Count(all, "{") <= strings.Count(all, "}") {
			return d, "", false // GCC takes it
		}
		gcc.Message = "expected ‘}’ at end of input"
	case said == `expected "FILENAME" or <FILENAME>`, said == "expected '>'": // clang is at the next word already, lines below
		line := d.Line
		for line > 0 && !openInclude.MatchString(b.code(d.File, line)) {
			line--
		}
		if line == 0 {
			break
		}
		d.Line, d.Column, gcc.Line = line, 0, line
		if said == "expected '>'" {
			gcc.Message = "missing terminating > character"
		}
	case strings.HasPrefix(said, "expected ';' after top level declarator"), strings.HasPrefix(said, "expected function body"):
		if file, above := b.above(d.File, d.Line); strings.HasSuffix(b.code(file, above), ")") && b.deeper(file, above, d.File, d.Line) {
			d.Line, d.Column = above, 0

			return d, "Behind line " + strconv.Itoa(above) + " the `{` is missing with which a function begins.", true
		}
	}
	// Anywhere else than at the end it is a list that is not closed.
	if all := text(b.bare(d.File)); said == "expected '}'" && atEnd(files[d.File], d.Line) && strings.Count(all, "{") > strings.Count(all, "}") {
		gcc.Message = "expected declaration or statement at end of input"
		d.Line, d.Column = strings.Count(strings.TrimRight(files[d.File], " \t\r\n"), "\n")+1, 0 // there is nothing to underline after the last one
	}
	// Clang names the very place where the ; belongs. At the end of a line there is nothing else it could mean.
	if endsHere.MatchString(said) && strings.TrimSpace(b.from(d)) == "" && !b.lacksBrace(d.File) {
		return d, "Line " + strconv.Itoa(d.Line) + " has no `;` at its end.", true
	}
	for _, w := range gccWords {
		m := w.clang.FindStringSubmatchIndex(said)
		if m == nil || gcc.Message != "" {
			continue
		}
		template, ok := b.fill(w.gcc, d, said[m[0]:m[1]], notes)
		if ok {
			gcc.Message = string(w.clang.ExpandString(nil, template, said, m))
		}
		if gcc.Message == "expected ‘;’ before" && strings.HasPrefix(strings.TrimSpace(b.from(d)), "}") {
			gcc.Message += " ‘}’ token"
		}

		break
	}
	if gcc.Message == "" {
		return d, "", true
	}
	b.Diagnostics = append([]Diagnostic{gcc}, notes...)
	b.mark(&b.Diagnostics[0])
	says = b.sentence(0)
	if at := b.Diagnostics[0]; at.MarkLine > 0 {
		d.File, d.Line, d.Column = at.File, at.MarkLine, at.MarkColumn
	}

	return d, says, true
}

// fill puts into GCC's words what clang's message does not say itself. It is false when that cannot be found.
func (b *Built) fill(words string, d Diagnostic, said string, notes []Diagnostic) (string, bool) {
	line := b.from(d)
	if strings.Contains(words, "$op") {
		op := sign.FindString(line)
		words = strings.ReplaceAll(words, "$op", op)
		if op == "" {
			return "", false
		}
	}
	if strings.Contains(words, "$member") {
		m := member.FindStringSubmatch(line)
		if m == nil {
			return "", false
		}
		words = strings.ReplaceAll(words, "$member", m[1])
	}
	if strings.Contains(words, "$note") {
		at := slices.IndexFunc(notes, func(n Diagnostic) bool { return named.MatchString(n.Message) })
		if at < 0 {
			return "", false
		}
		words = strings.ReplaceAll(words, "$note", named.FindStringSubmatch(notes[at].Message)[1])
	}
	call := ""
	if name := strings.Split(said, "'"); len(name) > 1 && strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(line, name[1])), "(") {
		call = "()"
	}

	return strings.ReplaceAll(words, "$1$call", "${1}"+call), true
}

// from is the code from the place of a message to the end of its line.
func (b *Built) from(d Diagnostic) string {
	lines := strings.Split(b.bare(d.File), "\n")
	if d.Line < 1 || d.Line > len(lines) {
		return ""
	}
	units := utf16.Encode([]rune(lines[d.Line-1]))

	return string(utf16.Decode(units[min(max(d.Column-1, 0), len(units)):]))
}

// atEnd says whether nothing comes after a line.
func atEnd(text string, line int) bool {
	lines := strings.Split(text, "\n")

	return line >= len(lines) || strings.TrimSpace(strings.Join(lines[line:], "")) == ""
}
