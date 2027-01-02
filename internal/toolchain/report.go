package toolchain

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// What the program printed last can stand in front of these, on the same line.
var (
	sanitizerLine  = regexp.MustCompile(`(?:ERROR: AddressSanitizer|ThreadSanitizer): (.+)`)
	undefinedLine  = regexp.MustCompile(`([^\s:]+):(\d+):(\d+): runtime error: (.+)$`)
	assertLine     = regexp.MustCompile("([^\\s:]+):(\\d+): .*Assertion [`'](.+)' failed\\.")
	clangAssert    = regexp.MustCompile(`Assertion failed: \((.+)\), function .*, file ([^,]+), line (\d+)\.`)
	clangLibrary   = regexp.MustCompile(`(?:/c\+\+/v1/\S+:\d+: (?:libc\+\+ Hardening )?|\S+:\d+: libc\+\+ Hardening )assertion (.+?) failed: `)
	clangException = regexp.MustCompile(`terminating due to uncaught exception of type ([^:]+(?:::[^:]+)*)(?:: (.*))?$`)
	leakLine       = regexp.MustCompile(`^(Direct|Indirect) leak of (\d+) byte`)
	exceptionLine  = regexp.MustCompile(`terminate called after throwing an instance of '(.+)'`)
	otherPlaceLine = regexp.MustCompile(`^(?:(freed) by|(?:previously )?(allocated) by|  Previous (?:atomic )?(read|write) of|  Mutex M\d+ (acquired) here while)`)
	frameLine      = regexp.MustCompile(`^\s*#\d+ .*?(\S+?):(\d+)(?::(\d+))?(?: \(.*)?$`)
	variableLine   = regexp.MustCompile(`^    \[\d+, \d+\) '([^']+)' \(line (\d+)\) <== Memory access`)
	globalLine     = regexp.MustCompile(`global variable '([^']+)' defined in '([^':]+):(\d+):`)
	regionLine     = regexp.MustCompile(`is located \d+ bytes (after|before) (\d+)-byte region`)
	overlapName    = regexp.MustCompile(`^(\w+)-param-overlap`)
	libraryName    = regexp.MustCompile(`(^|[^‘\w:])(std::\w+)`)
	asserted       = regexp.MustCompile(`^the assertion (.+) failed$`)
	technical      = regexp.MustCompile(`^(?:[a-z]+(?:-[a-z]+)+|data race|memory leak|signed integer overflow): `)
)

// meanings explain what the sanitizers call a mistake, the first that fits.
var meanings = []struct{ name, meaning string }{
	{"heap-use-after-free", "this memory was freed before"},
	{"stack-use-after-return", "the function this variable belonged to has returned"},
	{"stack-use-after-scope", "the block this variable belonged to has ended"},
	{"heap-buffer-overflow", "this is outside of the memory that was allocated"},
	{"stack-buffer-overflow", "this is outside of the local array or variable"},
	{"stack-buffer-underflow", "this is in front of the local array or variable"},
	{"global-buffer-overflow", "this is outside of the global array or variable"},
	{"double-free", "this memory was freed before, and is freed again"},
	{"not malloc()-ed", "this is freed, but it did not come from malloc or new, or it points into the middle"},
	{"new-delete-type-mismatch", "this was made as one type and is deleted as another. Does the base class lack a virtual destructor?"},
	{"alloc-dealloc-mismatch", "malloc goes with free, new with delete, new[] with delete[]"},
	{"negative-size-param", "the number of bytes is negative"},
	{"data race", "two threads use this at the same time and at least one of them writes"},
	{"lock-order-inversion", "two locks are taken in one order here and in the other elsewhere, so two threads can wait for each other for ever"},
	{"unlock of an unlocked mutex", "this unlocks a mutex that is not locked by this thread"},
	{"destroy of a locked mutex", "this mutex is destroyed while it is still locked"},
	{"double lock of a mutex", "this thread has locked the mutex already, and now waits for itself"},
	{"thread leak", "this thread was started and never joined"},
	{"requested allocation size", "this asks for more memory than a program gets here. Is the size negative?"},
	{"ABRT", "the program was aborted here"},
}

func byteCount(n, one, more string) string {
	if n == "1" {
		return one
	}

	return strings.Replace(more, "%s", n, 1)
}

// explain says what a sanitizer means. rest is its report.
func explain(problem, rest string) string {
	if m := overlapName.FindStringSubmatch(problem); m != nil {
		return m[1] + "-param-overlap: " + m[1] + " copies between two places that overlap, which it must not"
	}
	if strings.Contains(problem, "stack-overflow") {
		if strings.Count(rest, "\n    #") > 60 {
			return "stack-overflow: the stack is full. Does a recursion never end?"
		}

		return "stack-overflow: the stack is full. Is a local array too large for it?"
	}
	if strings.Contains(problem, "SEGV") || strings.HasPrefix(problem, "BUS ") {
		signal, _, _ := strings.Cut(rest, "#0 ")
		switch {
		case strings.HasPrefix(problem, "BUS ") && strings.Contains(signal, "WRITE memory access"): // on macOS, where the address says nothing more
			return "SEGV: this memory must not be written. Is it a text between quotes, or an address that is wrong?"
		case strings.Contains(signal, "pc points to the zero page"):
			return "SEGV: a function is called through a pointer that is null"
		case strings.Contains(signal, "address points to the zero page"):
			return "SEGV: this pointer is null, so there is nothing at its end"
		case strings.Contains(signal, "high value address"), neverFilled.MatchString(problem):
			return "SEGV: this pointer leads nowhere. Did it ever get an address?"
		case strings.Contains(signal, "WRITE memory access"):
			return "SEGV: this memory must not be written. Is it a text between quotes, or an address that is wrong?"
		}

		return "SEGV: this address is not the program's. Is a pointer or an index wrong?"
	}
	for _, m := range meanings {
		if !strings.Contains(problem, m.name) {
			continue
		}
		if strings.Contains(m.name, " ") && m.name != "data race" || m.name == "ABRT" {
			return m.meaning // the sanitizer has no short name for it
		}
		if at := regionLine.FindStringSubmatch(rest); at != nil && m.name == "heap-buffer-overflow" {
			return m.name + ": this is " + map[string]string{"after": "behind", "before": "in front of"}[at[1]] + " " + byteCount(at[2], "the byte that was", "the %s bytes that were") + " allocated"
		}

		return m.name + ": " + m.meaning
	}
	problem, _, _ = strings.Cut(problem, " (")

	return problem
}

// neverFilled is an address or a number from memory that got no value, which the compiler and the sanitizer fill with these bytes.
var (
	neverFilled = regexp.MustCompile(`0x(?:(?:fe){6}|(?:aa){6})|index (?:-16843010|-72340172838076674|18374403900871474942|-1431655766|-6148914691236517206|12297829382473034410) `)
	neverStored = regexp.MustCompile(`0x(?:be){6}|index (?:-1094795586|-4702111234474983746|13744632839234567870) `)
)

// undefined are the words of the sanitizer for what the language does not define.
var undefined = []struct {
	message *regexp.Regexp
	meaning string
}{
	{regexp.MustCompile(`^null pointer passed as argument (\d+)`), "value $1 of this call is a pointer that is null"},
	{regexp.MustCompile(`null pointer`), "this pointer is null, so there is nothing at its end"},
	{regexp.MustCompile(`misaligned address 0x0{6,}[0-9a-f]{1,3} `), "a plain number is used here as if it were an address"},
	{regexp.MustCompile(`misaligned address 0x\w+ for type '(.+?)'`), "the address is wrong for ‘$1’: it lies between the places where one can begin"},
	{regexp.MustCompile(`^index (-\d+) out of bounds for type '(?:.+?) ?\[(\d+)\]`), "index $1 is outside of this array. The first index is 0"},
	{regexp.MustCompile(`^index (\d+) out of bounds for type '(?:.+?) ?\[(\d+)\]`), "index $1 is outside of this array. It has $2 places, and the first index is 0"},
	{regexp.MustCompile(`^division by zero`), "a number is divided by zero"},
	{regexp.MustCompile(`^signed integer overflow: (.+) cannot be represented in type '(.+)'`), "signed integer overflow: the result of $1 does not fit into ‘$2’"},
	{regexp.MustCompile(`^negation of (-\d+) cannot be represented in type '([^']+)'`), "signed integer overflow: $1 without its sign does not fit into ‘$2’"},
	{regexp.MustCompile(`^shift exponent (\d+) is too large for (\d+)-bit type '(.+)'`), "a shift by $1 places is too far: this type has only $2 bits"},
	{regexp.MustCompile(`^shift exponent (-\d+) is negative`), "a shift by $1 places: the number must not be negative"},
	{regexp.MustCompile(`^load of value \d+, which is not a valid value for type '(.+)'`), "this ‘$1’ holds no value that it can have. Did it ever get one?"},
	{regexp.MustCompile(`^execution reached the end of a value-returning function`), "this function promises to return a value, and it ended without a return"},
	{regexp.MustCompile(`^variable length array bound evaluates to non-positive value (-?\d+)`), "this array is made with $1 places, and it needs at least one"},
}

func explainUndefined(message string) string {
	what := "pointer"
	if strings.HasPrefix(message, "index") {
		what = "index"
	}
	if neverFilled.MatchString(message) {
		return "this " + what + " never got a value"
	}
	if neverStored.MatchString(message) {
		return "this " + what + " was read from allocated memory that never got a value"
	}
	for _, u := range undefined {
		if m := u.message.FindStringSubmatchIndex(message); m != nil {
			return string(u.message.ExpandString(nil, u.meaning, message, m))
		}
	}

	return message
}

// conditions are what the C++ library checks, and what it means when that is not so.
var conditions = []struct {
	condition *regexp.Regexp
	meaning   string
}{
	{regexp.MustCompile(`^__(?:n|i|pos|idx) <=? (?:this->)?(?:size\(\)|_M_len)$`), "there is no element with this index. The first is 0, and the last is the size less one"},
	{regexp.MustCompile(`^!(?:this->)?empty\(\)$`), "there is no element to take: this is empty"},
	{regexp.MustCompile(`_M_is_engaged\(\)$|^(?:this->)?has_value\(\)$`), "this optional has no value"},
	{regexp.MustCompile(`^(?:get\(\) != pointer\(\)|_M_get\(\) != nullptr|__ptr_ != nullptr)$`), "this smart pointer is null, so there is nothing at its end"},
}

// libraryStopped says why the C++ library stopped a program, from what should have been true.
func libraryStopped(condition string) string {
	for _, c := range conditions {
		if c.condition.MatchString(condition) {
			return c.meaning
		}
	}

	return "the C++ library stopped this, because " + condition + " is not true"
}

// uncaught explains what the exceptions of the library say about themselves.
var uncaught = []struct {
	what    *regexp.Regexp
	meaning string
}{
	{regexp.MustCompile(`^vector::_M_range_check: __n \(which is (\d{1,10})\) >= this->size\(\) \(which is (\d+)\)|^array::at: __n \(which is (\d{1,10})\) >= _Nm \(which is (\d+)\)|^basic_string::at: __n \(which is (\d{1,10})\) >= this->size\(\) \(which is (\d+)\)`), "there is no index ${1}${3}${5} when the size is ${2}${4}${6}"},
	{regexp.MustCompile(`__n \(which is \d{11,}\)`), "the index is negative"},
	{regexp.MustCompile(`^(?:vector|deque|array::at|basic_string)$`), "there is no such index"}, // all that libc++ says
	{regexp.MustCompile(`^(?:unordered_)?map::at(?::  key not found)?$`), "this key is not in the map"},
	{regexp.MustCompile(`^basic_string::\w+: __pos \(which is (\d+)\) > this->size\(\) \(which is (\d+)\)`), "there is no place $1 in a text of $2 characters"},
	{regexp.MustCompile(`^cannot create std::vector larger than max_size|^vector::(?:reserve|_M_default_append|_M_fill_insert)`), "nothing can be that large. Is the size negative?"},
	{regexp.MustCompile(`construction from null`), "a std::string cannot be made from a pointer that is null"},
	{regexp.MustCompile(`^(?:std::)?bad_function_call$`), "this std::function is empty"},
	{regexp.MustCompile(`^std::get: wrong index for variant$|^bad_variant_access$`), "the variant holds another type"},
	{regexp.MustCompile(`^bad[ _]optional[ _]access$`), "the optional has no value"},
}

func explainException(kind, what string) string {
	what = strings.TrimSuffix(strings.TrimSuffix(what, ": no conversion"), ": out of range") // of libc++
	if what == "stoi" || what == "stol" || what == "stod" || what == "stof" || what == "stoul" || what == "stoll" {
		if strings.Contains(kind, "out_of_range") {
			return "the number is too large for std::" + what
		}

		return "std::" + what + " got a text that does not begin with a number"
	}
	for _, u := range uncaught {
		if m := u.what.FindStringSubmatchIndex(what); m != nil {
			return string(u.what.ExpandString(nil, u.meaning, what, m))
		}
	}

	return what
}

// called is the learner's file that a report names. On macOS it names one in a folder without that.
func (b *Built) called(file string) string {
	file = inOurWords(strings.TrimPrefix(filepath.ToSlash(file), filepath.ToSlash(b.dir)+"/"))
	if b.has(file) || strings.Contains(file, "/") {
		return file
	}
	same := slices.DeleteFunc(b.sources(), func(own string) bool { return filepath.Base(own) != file })
	if len(same) == 1 {
		return same[0]
	}

	return file
}

// Report reads what sanitizers, assertions and uncaught exceptions print, and finds the lines in the learner's own files.
// Errors come first, each followed by notes such as where the memory was freed.
func (b *Built) Report(out string) []Diagnostic {
	var found []Diagnostic
	var waiting *Diagnostic // for a line of the learner's in the list of calls that follows
	why := ""               // what an abort was about, printed before it
	kind := ""              // of an exception
	frame := ""             // the last of the learner's files in a list of calls
	place := func(file, line, column string) bool {
		file = b.called(file)
		if !b.has(file) {
			return false
		}
		frame = file
		if waiting == nil {
			return false
		}
		waiting.File = file
		waiting.Line, _ = strconv.Atoi(line)
		waiting.Column, _ = strconv.Atoi(column)
		found, waiting = append(found, *waiting), nil

		return true
	}
	begin := func(severity, message string) {
		if waiting != nil && waiting.Severity == "error" {
			found = append(found, *waiting) // it happened nowhere in the learner's files
		}
		waiting = &Diagnostic{Severity: severity, Message: message}
	}
	read := 0
	for line := range strings.Lines(out) {
		read += len(line)
		rest := out[read:]
		line = strings.TrimRight(line, "\r\n")
		if m := frameLine.FindStringSubmatch(line); m != nil {
			place(m[1], m[2], m[3])
		} else if m := undefinedLine.FindStringSubmatch(line); m != nil {
			begin("error", explainUndefined(m[4]))
			place(m[1], m[2], m[3])
		} else if m := assertLine.FindStringSubmatch(line); m != nil {
			why = "the assertion " + m[3] + " failed"
			begin("error", why)
			if !place(m[1], m[2], "") {
				waiting = nil // in the C++ library: the abort's calls lead to the learner's line
				why = libraryStopped(m[3])
			}
		} else if m := clangAssert.FindStringSubmatch(line); m != nil {
			why = "the assertion " + m[1] + " failed"
			begin("error", why)
			place(m[2], m[3], "")
		} else if m := clangLibrary.FindStringSubmatch(line); m != nil {
			why = libraryStopped(m[1])
		} else if m := clangException.FindStringSubmatch(line); m != nil {
			why = "nothing caught this " + m[1]
			if strings.Contains(rest, "__clang_call_terminate") || strings.Contains(rest, "std::terminate()") && !strings.Contains(rest, "__cxa_throw") {
				why += ", because the function it left is noexcept, as every destructor is"
			} else if what := explainException(m[1], m[2]); what != "" && what != m[1] {
				why += ": " + what
			}
		} else if m := exceptionLine.FindStringSubmatch(line); m != nil {
			kind = m[1]
			if strings.HasPrefix(kind, "std::__cxx11::basic_string<char") {
				kind = "std::string"
			}
			why = "nothing caught this " + kind
			if strings.Contains(rest, "__cxa_call_terminate") {
				why = "nothing caught this " + kind + ", because the function it left is noexcept, as every destructor is"
			}
		} else if what, ok := strings.CutPrefix(line, "  what():  "); ok && why != "" {
			if what = explainException(kind, what); what != kind && !strings.Contains(why, "because") {
				why += ": " + what
			}
		} else if strings.HasPrefix(line, "pure virtual method called") || strings.Contains(line, "Pure virtual function called") {
			why = "a virtual function without a body was called. Is the object still being made, or gone already?"
		} else if (strings.HasPrefix(line, "terminate called without an active exception") || strings.HasSuffix(line, "libc++abi: terminating")) && why == "" {
			why = "std::terminate ended the program"
			if strings.Contains(rest, "thread::~thread()") {
				why = "a std::thread came to the end of its life, and nobody had joined or detached it"
			} else if strings.Contains(b.all(), "std::thread") { // Apple's library leaves the destructor out of the list
				why += ". Is a std::thread neither joined nor detached?"
			}
		} else if m := leakLine.FindStringSubmatch(line); m != nil {
			lost := "memory leak: " + byteCount(m[2], "this byte was", "these %s bytes were") + " never freed"
			if m[1] == "Direct" {
				begin("error", lost)
			} else if len(found) == 0 && waiting == nil { // otherwise it was lost together with the first
				begin("error", lost+", because they only hold each other")
			}
		} else if m := otherPlaceLine.FindStringSubmatch(line); m != nil {
			switch what := m[1] + m[2] + m[3] + m[4]; {
			case what == "acquired" && waiting != nil: // the first of the two is where the report begins
			case what == "acquired":
				begin("note", "the other order is here")
			case len(found) > 0 && strings.HasPrefix(found[len(found)-1].Message, "heap-use-after-free"):
				if what != "allocated" {
					what = "freed" // the thread sanitizer calls that a write
				}
				begin("note", "the memory was "+what+" here")
			case what == "read" || what == "write":
				begin("note", "the other thread's "+what)
			default:
				begin("note", "the memory was "+what+" here")
			}
		} else if m := variableLine.FindStringSubmatch(line); m != nil && frame != "" && len(found) > 0 {
			if made := "‘" + m[1] + "’ is made here"; found[len(found)-1].Message != made { // it can be both of two places
				begin("note", made)
				place(frame, m[2], "")
			}
		} else if m := globalLine.FindStringSubmatch(line); m != nil {
			begin("note", "‘"+m[1]+"’ is made here")
			place(m[2], m[3], "")
		} else if m := sanitizerLine.FindStringSubmatch(line); m != nil && !strings.Contains(line, "SUMMARY:") && !strings.Contains(line, "hard rss limit") {
			abort := strings.Contains(m[1], "ABRT")
			switch {
			case abort && len(found) > 0: // the assertion said it already
			case abort && why != "":
				begin("error", why)
			default:
				begin("error", explain(m[1], rest))
			}
		}
	}
	if waiting != nil && waiting.Severity == "error" {
		found = append(found, *waiting)
	}
	if len(found) == 0 && why != "" { // without a sanitizer nobody says where
		found = append(found, Diagnostic{Severity: "error", Message: why})
	}

	return found
}

// story is a report in a sentence or two, in Markdown, with the lines that it names.
func (b *Built) story(report []Diagnostic) string {
	if len(report) == 0 {
		return ""
	}
	at := func(d Diagnostic) string {
		if d.Line == 0 {
			return ""
		}
		where := "in line " + strconv.Itoa(d.Line)
		if len(b.files) > 1 {
			where += " of `" + d.File + "`"
		}

		return where
	}
	says := strings.TrimPrefix(technical.ReplaceAllString(report[0].Message, ""), "SEGV: ")
	if m := asserted.FindStringSubmatch(says); m != nil && !strings.Contains(m[1], "`") {
		says = "the assertion `" + m[1] + "` failed"
	} else {
		says = markdown(libraryName.ReplaceAllString(says, "$1‘$2’"))
	}
	if where := at(report[0]); where != "" {
		says = strings.ToUpper(where[:1]) + where[1:] + ", " + says
	} else {
		says = strings.ToUpper(says[:1]) + says[1:]
	}
	says += "."
	var notes []string
	for _, d := range report[1:] {
		if d.Severity != "note" || d.Line == 0 {
			break // another mistake
		}
		switch {
		case strings.HasSuffix(d.Message, "freed here"):
			notes = append(notes, "was freed "+at(d))
		case strings.HasSuffix(d.Message, "allocated here"):
			notes = append(notes, "was allocated "+at(d))
		case strings.HasPrefix(d.Message, "the other thread's"):
			says += " The other thread does it " + at(d) + "."
		case strings.HasPrefix(d.Message, "the other order"):
			says += " The other order is " + at(d) + "."
		default:
			says += " " + markdown(strings.Replace(d.Message, " here", "", 1)) + " " + at(d) + "."
		}
	}
	if len(notes) > 0 {
		says += " It " + strings.Join(notes, " and ") + "."
	}

	return strings.ReplaceAll(says, "?.", "?")
}

// markdown keeps the words of a message as they are, and makes what stands between ‘ and ’ code.
func markdown(message string) string {
	var out strings.Builder
	for i, part := range strings.FieldsFunc("\x00"+message, func(r rune) bool { return r == '‘' || r == '’' }) {
		if i%2 == 1 {
			out.WriteString("`" + part + "`")
		} else {
			out.WriteString(strings.NewReplacer("\x00", "", "\\", `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "<", `\<`).Replace(part))
		}
	}

	return out.String()
}
