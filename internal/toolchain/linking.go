package toolchain

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	noBody         = regexp.MustCompile("undefined reference to [`‘'](?:vtable|typeinfo) for ([^'’]+)['’]")
	linkerMissing  = regexp.MustCompile("undefined reference to [`‘']([^'’]+)['’]")
	linkerTwice    = regexp.MustCompile("multiple definition of [`‘']([^'’]+)['’]")
	templateArgs   = regexp.MustCompile(`<[^<>]*>`)
	compilerCalled = regexp.MustCompile(`^\s*\S*(?:gcc|g\+\+|cc|c\+\+|clang|clang\+\+)\s`)
	cmakeError     = regexp.MustCompile(`(?m)^CMake Error at ([^\s:]+):(\d+)[^\n]*:\n((?:\n?  [^\n]+\n)+)`)
	makeError      = regexp.MustCompile(`(?m)^([^\s:]+):(\d+): \*\*\* (.+?)\.?  Stop\.$`)
	// Apple's linker puts what it misses on a line of its own, and a name of C with a _ in front.
	appleMissing = regexp.MustCompile(`(?m)^ +"_?([^"]+)", referenced from:$`)
	appleTwice   = regexp.MustCompile(`(?m)^duplicate symbol '_?([^']+)' in:$`)
	// LLVM's linker, on Windows.
	otherMissing = regexp.MustCompile(`(?m)^ld\.lld: error: undefined symbol: (.+)$`)
	otherTwice   = regexp.MustCompile(`(?m)^ld\.lld: error: duplicate symbol: (.+)$`)
	chatter      = regexp.MustCompile(`(?m)^-- (?:The CXX? compiler|Detecting|Check for working|Found|Looking|Performing).*\n`)
	maths        = regexp.MustCompile(`^(?:sqrt|pow|sin|cos|tan|asin|acos|atan|atan2|exp|log|log2|log10|floor|ceil|round|fabs|fmod|hypot|cbrt)f?$`)
	// builds are what make, cmake and the tools they start say, and what it means.
	builds = []struct {
		log   *regexp.Regexp
		plain string
	}{
		{regexp.MustCompile(`No rule to make target '([^']+\.[oa])', needed by '([^']+)'`), "`$2` needs `$1`, and there is no rule for it and no file it could be made from."},
		{regexp.MustCompile(`No rule to make target '([^']+)', needed by '([^']+)'`), "`$2` needs `$1`, and there is no such file."},
		{regexp.MustCompile(`make: [^\s:]+:+: No such file or directory`), "`make` ran a rule as if it were a command. A rule begins at the very left, and only its commands begin with a tab."},
		{regexp.MustCompile(`make: ([\w.+-]+): No such file or directory|/bin/sh: \d+: ([\w.+-]+): not found`), "There is no command called `${1}${2}`. Check the spelling."},
		{regexp.MustCompile(`(?:cc1(?:plus)?: fatal error|gcc: error|g\+\+: error|cc: error): ([^\s:]+): No such file or directory|ld: cannot find ([^\s:-][^\s:]*):`), "A command names `${1}${2}`, and there is no such file."},
		{regexp.MustCompile(`ld: cannot find -l([^\s:]+)`), "The program is linked with a library called `$1`, and there is none."},
		{regexp.MustCompile(`Unknown CMake command "([^"]+)"`), "CMake has no command `$1`. Check the spelling."},
		{regexp.MustCompile(`Cannot find source file:\s+(\S+)`), "There is no file `$1`. Check the spelling and the folder."},
		{regexp.MustCompile(`(target_\w+) called with invalid arguments`), "`$1` cannot use what it is given. Is `PUBLIC`, `PRIVATE` or `INTERFACE` missing behind the target?"},
		{regexp.MustCompile(`Parse error\.  Function missing ending "\)"`), "A `(` is never closed. A `)` is missing."},
		{regexp.MustCompile(`The file app is not a program`), "`app` is not linked yet, so it cannot run. With `-c` the compiler stops before that."},
		{regexp.MustCompile(`The build made no program called app`), "The build came to its end, but it made no program called `app`."},
	}
)

// linking says why a program could not be made although the compiler found no error.
func (b *Built) linking() string {
	shown := b.Log
	defer func() { b.Log = shown }()
	b.Log = appleTwice.ReplaceAllString(appleMissing.ReplaceAllString(b.Log, "undefined reference to `$1'"), "multiple definition of `$1'")
	b.Log = otherTwice.ReplaceAllString(otherMissing.ReplaceAllString(b.Log, "/ld: undefined reference to `$1'"), "/ld: multiple definition of `$1'")
	for _, m := range linkerTwice.FindAllStringSubmatch(b.Log, -1) {
		if !strings.HasPrefix(m[1], "__") {
			return b.madeTwice(nameOf(m[1]))
		}
	}
	if m := noBody.FindStringSubmatch(b.Log); m != nil {
		for _, file := range b.sources() {
			if regexp.MustCompile(`\b`+regexp.QuoteMeta(m[1])+`::~?\w+\s*\(`).MatchString(b.bare(file)) && b.linked(file) != yes {
				return "A virtual function of `" + m[1] + "` is missing. Is `" + file + "` part of the program?"
			}
		}

		return "A virtual function of `" + m[1] + "` is declared, but none of the files says what it does."
	}
	if m := linkerMissing.FindStringSubmatch(b.Log); m != nil {
		return b.missing(m[1])
	}
	if m := makeError.FindStringSubmatch(b.Log); m != nil && strings.HasPrefix(m[3], "missing separator") {
		line, _ := strconv.Atoi(m[2])
		if lines := strings.Split(b.files[m[1]], "\n"); line <= len(lines) && strings.HasPrefix(lines[line-1], " ") {
			return "Line " + m[2] + " of the `" + m[1] + "` begins with spaces, and a command has to begin with a tab."
		}

		return "`make` cannot read line " + m[2] + " of the `" + m[1] + "`. A rule has a `:` behind the name of what it makes."
	}
	if m := regexp.MustCompile(`target "([^"]+)" which is not built`).FindStringSubmatch(strings.Join(strings.Fields(b.Log), " ")); m != nil {
		if regexp.MustCompile(`add_(?:executable|library)\s*\(\s*` + regexp.QuoteMeta(m[1]) + `\b`).MatchString(b.files["CMakeLists.txt"]) {
			return "The target `" + m[1] + "` is only made further down. CMake reads from top to bottom."
		}

		return "There is no target called `" + m[1] + "`. Check the spelling."
	}
	for _, s := range builds {
		if m := s.log.FindStringSubmatchIndex(b.Log); m != nil {
			return string(s.log.ExpandString(nil, s.plain, b.Log, m))
		}
	}

	return ""
}

// madeTwice names the files that make the same thing.
func (b *Built) madeTwice(name string) string {
	var in []string
	for _, file := range b.sources() {
		if _, ok := b.definedIn(file, name); ok {
			in = append(in, file)
		}
	}
	switch {
	case len(in) == 1 && strings.HasPrefix(filepath.Ext(in[0]), ".h"):
		return "`" + name + "` is made in the header `" + in[0] + "`, so every file that includes it makes another one."
	case len(in) == 1:
		for _, file := range b.sources() {
			if regexp.MustCompile(`(?m)^\s*#\s*include\s*"[^"]*\b` + regexp.QuoteMeta(filepath.Base(in[0])) + `"`).MatchString(b.bare(file)) {
				return "`" + file + "` includes `" + in[0] + "`, and that file is also compiled by itself. So `" + name + "` is there twice."
			}
		}

		return "`" + name + "` comes into the program twice. Is `" + in[0] + "` linked twice?"
	case len(in) > 1:
		return "`" + name + "` is made in `" + in[0] + "` and in `" + in[1] + "`. A program can have it only once."
	}

	return ""
}

// missing says why the linker does not find what is used.
func (b *Built) missing(reference string) string {
	if strings.Contains(reference, "operator") {
		return ""
	}
	name := nameOf(reference)
	at, ok := b.defined(name)
	if !ok && name == "main" {
		return "The program has no `main`, and that is where every program starts."
	}
	if !ok && maths.MatchString(name) {
		return "`" + name + "` is in the maths library, and the linker did not find that. It has to come behind the files that use it."
	}
	if !ok && strings.Contains(name, "::") {
		return b.outside(name, reference)
	}
	if !ok {
		if regexp.MustCompile(`(?m)^\s*extern\b[^;(]*\b` + name + `\b`).MatchString(b.all()) {
			return "`" + name + "` is declared with `extern`, but none of the files makes it."
		}

		return "`" + name + "` is used, but none of the files says what it does."
	}
	header := strings.HasPrefix(filepath.Ext(at.file), ".h")
	switch link := b.linked(at.file); {
	case strings.Contains(at.before, "static"):
		return "`" + name + "` is `static` in `" + at.file + "`, so only that file can use it."
	case strings.Contains(at.before, "template") && !header:
		return "`" + name + "` is a template. The files that use it have to see all of it, so it belongs in the header."
	case strings.Contains(at.before, "inline") && strings.HasSuffix(reference, name) && b.isC(at.file):
		return "In C, `inline` alone makes no `" + name + "` that the linker could find."
	case header:
		return ""
	case link == no:
		return "`" + name + "` is in `" + at.file + "`, and that file is not part of the link."
	case link == yes && strings.Contains(reference, "(") && !b.isC(at.file) && !strings.Contains(b.bare(at.file), "namespace"):
		return "`" + tidyReference(reference) + "` is declared, but the `" + name + "` in `" + at.file + "` has other parameters."
	}

	return "`" + name + "` is in `" + at.file + "`, but the linker did not find it there."
}

// outside is for a name of a class or a namespace.
func (b *Built) outside(name, reference string) string {
	scope, rest, _ := strings.Cut(name, "::")
	if strings.HasSuffix(name, "::"+nameOf(scope)) && !strings.Contains(rest, "::") {
		return "A constructor of `" + scope + "` is declared, but none of the files says what it does."
	}
	class := regexp.MustCompile(`\b(?:class|struct)\s+` + scope + `\b`).MatchString(b.all())
	if at, ok := b.defined(rest); ok && strings.HasSuffix(at.file, ".cpp") {
		space := regexp.MustCompile(`(?m)^\s*(?:inline\s+)?namespace\s+(?:\w+::)*` + scope + `\b`).MatchString(b.bare(at.file))
		switch {
		case class && !at.indented:
			return "The `" + rest + "` in `" + at.file + "` stands without `" + scope + "::` in front, so it does not belong to `" + scope + "`."
		case class:
		case !space:
			return "The `" + rest + "` in `" + at.file + "` stands outside of the namespace `" + scope + "`, so it is not `" + name + "`."
		case b.linked(at.file) == no:
			return "`" + name + "` is in `" + at.file + "`, and that file is not part of the link."
		default:
			return ""
		}
	}
	if class && !strings.Contains(reference, "(") {
		return "`" + name + "` is only declared in its class. None of the files makes it."
	}

	return "`" + name + "` is used, but none of the files says what it does."
}

// place is where something is made.
type place struct {
	file     string
	line     int
	before   string // what stands in front of its name
	variable bool
	indented bool
}

func (b *Built) sources() []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(b.files)), func(file string) bool {
		return !slices.Contains([]string{".c", ".h", ".cpp", ".hpp"}, filepath.Ext(file))
	})
}

func (b *Built) all() string {
	var text strings.Builder
	for _, file := range b.sources() {
		text.WriteString(b.bare(file) + "\n")
	}

	return text.String()
}

// defined finds where a function or a global variable is made, and not only declared.
func (b *Built) defined(name string) (place, bool) {
	for _, file := range b.sources() {
		if at, ok := b.definedIn(file, name); ok {
			return at, true
		}
	}

	return place{}, false
}

var notMade = regexp.MustCompile(`^\s*(?:return|else|extern|typedef|using|throw|new|case|goto|class|struct|enum|union|namespace)\b[^()]*$|^\s*(?:return|else|extern|using)\b`)

func (b *Built) definedIn(file, name string) (place, bool) {
	bare := b.bare(file)
	quoted := regexp.QuoteMeta(name)
	function := regexp.MustCompile(`(?m)^((?:template\s*<[^{};()]*>\s*)?(?:[ \t]*[\w:<>,*&\[\]]+[\s*&]+)*[ \t]*)` + quoted + `\s*\([^;{}]*\)[\s\w:,&()>-]*\{`)
	variable := regexp.MustCompile(`(?m)^((?:[\w:<>]+[ *&]+)+)` + quoted + `\s*(?:\[[^\]]*\]\s*)*[=;{]`)
	for i, made := range []*regexp.Regexp{function, variable} {
		for _, m := range made.FindAllStringSubmatchIndex(bare, -1) {
			before := bare[m[2]:m[3]]
			if notMade.MatchString(before) || strings.TrimSpace(before) == "" && !strings.Contains(name, "::") {
				continue
			}

			return place{
				file: file, line: 1 + strings.Count(bare[:m[3]], "\n"), before: before, variable: i == 1,
				indented: strings.HasPrefix(before, " ") || strings.HasPrefix(before, "\t"),
			}, true
		}
	}

	return place{}, false
}

// nameOf is the name alone of what the linker calls by its parameters too.
func nameOf(reference string) string {
	name, _, _ := strings.Cut(reference, "(")
	for templateArgs.MatchString(name) {
		name = templateArgs.ReplaceAllString(name, "")
	}
	words := strings.Fields(name)
	if len(words) == 0 {
		return reference
	}

	return words[len(words)-1]
}

func tidyReference(reference string) string {
	return strings.ReplaceAll(reference, "std::__cxx11::basic_string<char, std::char_traits<char>, std::allocator<char> >", "std::string")
}

// answer is for a question that the output of a build may leave open.
type answer int

const (
	unsure answer = iota
	yes
	no
)

var (
	listFile       = regexp.MustCompile(`@CMakeFiles\S+\.rsp`)
	objectsArchive = regexp.MustCompile(`\S*objects\.a\b|\S*--out-implib,\S+`)
)

// linked says whether a source file went into the program, from the command that linked it.
func (b *Built) linked(file string) answer {
	if b.build == "" {
		return yes
	}
	link := ""
	if text, err := os.ReadFile(filepath.Join(b.dir, "build/CMakeFiles/app.dir/link.txt")); err == nil {
		// On Windows lists of files are in files of their own, and the learner's are put together into objects.a.
		link = objectsArchive.ReplaceAllString(listFile.ReplaceAllStringFunc(string(text), func(s string) string {
			list, _ := os.ReadFile(filepath.Join(b.dir, "build", filepath.FromSlash(strings.ReplaceAll(s[1:], `\`, "/"))))

			return string(list)
		}), "")
	} else if before, _, found := strings.Cut(strings.Replace(b.Log, "Undefined symbols for architecture", "/ld: ", 1), "/ld: "); found {
		lines := strings.Split(before, "\n")
		if len(lines) > 1 && compilerCalled.MatchString(lines[len(lines)-2]) && !strings.Contains(lines[len(lines)-2], " -c ") {
			link = lines[len(lines)-2]
		}
	}
	stem := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	switch {
	case link == "" || strings.ContainsAny(link, "*@"):
		return unsure
	case regexp.MustCompile(`(?:^|[\s/])` + regexp.QuoteMeta(stem) + `\.`).MatchString(link):
		return yes
	case regexp.MustCompile(`\.(?:a|so)\b`).MatchString(link):
		return unsure // it may be in the library
	}

	return no
}

// inBuildFiles finds what make and cmake say about a line of their own files.
func (b *Built) inBuildFiles(out string) []Diagnostic {
	var found []Diagnostic
	for _, m := range slices.Concat(makeError.FindAllStringSubmatch(out, -1), cmakeError.FindAllStringSubmatch(out, -1)) {
		if b.has(m[1]) {
			line, _ := strconv.Atoi(m[2])
			found = append(found, Diagnostic{File: m[1], Line: line, Column: 1, Severity: "error", Message: strings.Join(strings.Fields(m[3]), " ")})
		}
	}

	return found
}
