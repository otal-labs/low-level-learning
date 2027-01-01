package toolchain

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// withClang are the sentences that are others with clang, and right too.
var withClang = map[string]string{
	"format without a value":      "The text has a `%`, but there is no value for it after the text.",
	"too many values":             "No `add` takes these values. Compare their number, their order and their types.",
	"no such function in a class": "`std::vector` has no `push_bak`.",
	"missing include in C++":      "`std::cout` comes from `<iostream>`. Write `#include <iostream>` at the top.",
	"values in the wrong order":   "No `show` takes these values. Compare their number, their order and their types.",
}

// The messages are the installed compiler's, so a newer one with other words is noticed here.
func TestPlainWords(t *testing.T) {
	t.Parallel()
	c := func(body string) string { return "#include <stdio.h>\nint main(void) {\n" + body + "\n}\n" }
	cpp := func(body string) string { return "#include <iostream>\nint main() {\n" + body + "\n}\n" }
	for _, test := range []struct {
		name     string
		language curriculum.Language
		code     string
		want     string
		mark     int
	}{
		{"semicolon", curriculum.C, c("    printf(\"a\\n\")\n    return 0;"), "Line 3 has no `;` at its end.", 3},
		{"semicolon, named a line later", curriculum.C, c("    int x = 5 // five\n\n    printf(\"%d\\n\", x);"), "Line 3 has no `;` at its end.", 3},
		{"semicolon before a brace", curriculum.Cpp, cpp("    std::cout << 1\n"), "Line 3 has no `;` at its end.", 3},
		{"a misspelled return is no missing semicolon", curriculum.C, c("    int x = 1;\n    x return 0;"), "", 0},
		{"semicolon after a struct", curriculum.C, "struct P {\n    int x;\n}\n\nint main(void) { struct P p = {1}; return p.x; }\n", "Line 3 has no `;` at its end.", 3},
		{"semicolon after a struct in C++", curriculum.Cpp, "struct P {\n    int x;\n}\n\nint main() { P p{1}; return p.x; }\n", "Line 3 has no `;` at its end.", 3},
		{"text for a character", curriculum.C, c("    char line[] = \"ab\";\n    line[0] = \"-\";\n    puts(line);"), "This is text, but a single character belongs here. One character stands between `'` and `'`.", 0},
		{"unknown name", curriculum.C, c("    printf(\"%d\\n\", y);"), "There is no `y` here. Check the spelling, and that it is made above this line.", 0},
		{"misspelled name", curriculum.C, c("    int count = 1;\n    printf(\"%d\\n\", coumt);"), "There is no `coumt` here. Did you mean `count`?", 0},
		{"std", curriculum.Cpp, cpp("    cout << 1;"), "`cout` belongs to the standard library. Write `std::cout`.", 0},
		{"missing include", curriculum.C, "int main(void) {\n    printf(\"a\\n\");\n}\n", "This comes from `<stdio.h>`. Write `#include <stdio.h>` at the top.", 0},
		{"missing include in C++", curriculum.Cpp, "int main() {\n    std::cout << 1;\n}\n", "This comes from `<iostream>`. Write `#include <iostream>` at the top.", 0},
		{"misspelled include", curriculum.C, "#include <stdoi.h>\nint main(void) {}\n", "There is no file called `stdoi.h` to include. Check the spelling.", 0},
		{"format", curriculum.C, c("    double d = 2;\n    printf(\"%d\\n\", d);"), "`%d` is for a value of type `int`, but the value given for it is of type `double`.", 0},
		{"format without a value", curriculum.C, c("    printf(\"%d\\n\");"), "The text has a `%d`, but there is no value for it after the text.", 0},
		{"scanf", curriculum.C, c("    int n = 0;\n    scanf(\"%d\", n);"), "`scanf` has to know where to put the value. Write `&` in front of the variable.", 0},
		{"text from a number, not scanf's mistake", curriculum.C, c("    int n = 1;\n    printf(\"%s\\n\", n);"), "`%s` is for a text, but the value given for it is of type `int`.", 0},
		{"assignment in a condition", curriculum.C, c("    int x = 1;\n    if (x = 2) { x = 3; }"), "A single `=` stores a value. Write `==` to compare.", 0},
		{"brace", curriculum.C, "int main(void) {\n    if (1) {\n    return 0;\n}\n", "A `{` is never closed. A `}` is missing.", 0},
		{"brace too many", curriculum.C, c("    return 0;\n}"), "The `}` on line 5 closes nothing: every `{` above it is closed already.", 0},
		{"brace too many in C++", curriculum.Cpp, cpp("    return 0;\n}"), "The `}` on line 5 closes nothing: every `{` above it is closed already.", 0},
		{"brace after half a line", curriculum.C, c("    int x = 1;\n    int"), "", 0},
		{"text not closed", curriculum.C, c("    printf(\"a\\n);"), "On this line a text is opened with `\"` and not closed.", 0},
		{"text for a number", curriculum.Cpp, cpp("    int n = \"hi\";\n    std::cout << n;"), "This is text, but a whole number belongs here.", 0},
		{"too many values", curriculum.Cpp, "int add(int a) { return a; }\nint main() { return add(1, 2); }\n", "`add` is given more values than it takes.", 0},
		{"const", curriculum.C, c("    const int c = 1;\n    c = 2;"), "`c` is `const`, so it keeps the value it began with.", 0},
		{"no return", curriculum.C, "int f(void) { }\nint main(void) { return f(); }\n", "This function promises to return a value, but it can end without a `return`.", 0},
		{"used before it is made", curriculum.C, c("    return half(3) > 1;") + "double half(int x) { return x / 2.0; }\n", "Line 3 uses `half`, but it is only made further down. Move it, or a declaration of it, above.", 0},
		{"virtual function without a body", curriculum.Cpp, "struct S { virtual ~S(); };\nint main() { S s; }\n", "A virtual function of `S` is declared, but none of the files says what it does.", 0},
		{"linker", curriculum.C, "int add(int a);\nint main(void) { return add(1); }\n", "`add` is used, but none of the files says what it does.", 0},
		{"no main", curriculum.C, "int add(int a) { return a; }\n", "The program has no `main`, and that is where every program starts.", 0},
		{"C++ in C", curriculum.C, "#include <iostream>\nint main(void) { return 0; }\n", "`<iostream>` belongs to C++, and this is C.", 0},
		{"made in a block that is over", curriculum.Cpp, cpp("    for (int i = 0; i < 3; i++) { }\n    std::cout << i;"), "There is no `i` in this place. What is made between `{` and `}` is gone behind the `}`.", 0},
		{"a count of one's own is not the library's", curriculum.Cpp, "#include <algorithm>\nint main() { return count; }\n", "There is no `count` here. Check the spelling, and that it is made above this line.", 0},
		{"std in front of a type", curriculum.Cpp, "#include <string>\nstruct P { string name; };\nint main() { }\n", "`string` belongs to the standard library. Write `std::string`.", 0},
		{"a variable made twice", curriculum.C, c("    int x = 1;\n    int x = 2;\n    return x;"), "`x` exists already. A type in front makes a new variable, and without it the old one gets a new value.", 0},
		{"a function made twice", curriculum.C, "int f(int a) { return a; }\nint f(int a) { return a; }\nint main(void) { return f(0); }\n", "`f` is made twice. The first is on line 1.", 0},
		{"a name that the library has", curriculum.C, "#include <stdio.h>\nint getline(int a) { return a; }\nint main(void) { return getline(0); }\n", "The standard library has a `getline` already. Yours needs another name.", 0},
		{"a copy in a lambda is not const", curriculum.Cpp, "int main() { int n = 0; auto f = [n]() { n = 3; }; f(); }\n", "`n` cannot be changed here. A lambda keeps its copies of variables as they were.", 0},
		{"no return, and not the unused variable", curriculum.Cpp, "int add(int a) {\n    int sum = a + 1;\n}\nint main() { return add(1); }\n", "This function promises to return a value, but it can end without a `return`.", 0},
		{"=! is no comparison", curriculum.C, c("    int x = 1;\n    if (x =! 2) { puts(\"a\"); }"), "`=!` stores a value. Write `!=` to ask whether two values are different.", 0},
		{"a space from a web page", curriculum.C, c("\u00a0\u00a0\u00a0 puts(\"a\");"), "Something came along with copied text that only looks like a space, or like nothing. Delete the spaces in this line and type them again.", 0},
		{"cin with the wrong arrows", curriculum.Cpp, cpp("    int day = 0;\n    std::cin << day;"), "`<<` prints. To read, the arrows are `>>`, and point into the variable.", 0},
		{"cout with the wrong arrows", curriculum.Cpp, cpp("    std::cout >> \"a\";"), "`>>` reads. To print, the arrows are `<<`, and point away from the value.", 0},
		{"reading a whole vector", curriculum.Cpp, "#include <iostream>\n#include <vector>\nint main() { std::vector<int> v; std::cin >> v; }\n", "`>>` reads one value at a time, and not a whole `std::vector`.", 0},
		{"a character and a text", curriculum.Cpp, cpp("    char kind = 'e';\n    if (kind == \"e\") { }"), "What stands between `\"` is a whole text. A single character stands between `'` and `'`, and a number alone.", 0},
		{"two addresses, with a text beside them", curriculum.C, "#include <stdio.h>\nint f(void) { return 1; }\nint main(void) { if (f == 1) puts(\"a\"); }\n", "This compares an address with a number.", 0},
		{"joining two texts", curriculum.Cpp, "#include <string>\nint main() { std::string s = \"a\" + \"b\"; }\n", "`+` does not join two texts between quotes. One of them has to be a `std::string`.", 0},
		{"no such function in a class", curriculum.Cpp, "#include <vector>\nint main() { std::vector<int> v; v.push_bak(1); }\n", "`std::vector` has no `push_bak`. Did you mean `push_back`?", 0},
		{"values in the wrong order", curriculum.Cpp, "#include <string>\nvoid show(std::string, int) { }\nint main() { show(5, \"Ann\"); }\n", "Here belongs a value of type `std::string`, and this one is of type `int`.", 0},
		{"a value for an address", curriculum.C, "int f(int *p) { return *p; }\nint main(void) { int n = 0; return f(n); }\n", "Value 1 for `f` has to be the address of the `int`, and not the `int` itself.", 0},
		{"bracket not closed", curriculum.C, c("    int x = 1;\n    if (x > 0 && (x < 3) {\n    }"), "A `(` on line 4 is never closed. A `)` is missing.", 0},
		{"a comma missing, and no bracket", curriculum.C, c("    int x = 1;\n    printf(\"%d %d\\n\" x,\n        x);"), "Something is missing in front of `x`, such as a `,` or a sign like `+`.", 0},
		{"semicolon after braces with values", curriculum.C, c("    int a[] = {1, 2}\n    printf(\"%d\\n\", a[0]);"), "Line 3 has no `;` at its end.", 3},
		{"semicolon above a longer comment", curriculum.C, c("    int a = 1 /* one\n    or more */\n    printf(\"%d\\n\", a);"), "Line 3 has no `;` at its end.", 3},
		{"the brace of a function, and no semicolon", curriculum.Cpp, "#include <iostream>\nint main()\n    std::cout << 1;\n}\n", "Behind line 2 the `{` is missing with which a function begins.", 0},
		{"the brace of a function, and brackets in its first line", curriculum.Cpp, "int half(int a)\n    if (a > 2) {\n        return 1;\n    }\n    return a / 2;\n}\nint main() { return half(2); }\n", "Behind line 1 the `{` is missing with which a function begins.", 0},
		{"semicolon above a macro of several lines", curriculum.C, "int failures = 0\n\n#define TWICE(x) \\\n    ((x) + \\\n     (x))\n\nint main(void) { return TWICE(failures); }\n", "Line 1 has no `;` at its end.", 1},
		{"semicolon of a member with a value", curriculum.Cpp, "#include <array>\nstruct P {\n    std::array<int, 3> marks{}\n    int sum = 0;\n};\nint main() { return P().sum; }\n", "Line 3 has no `;` at its end.", 3},
		{"a class that ends too early", curriculum.Cpp, "struct P {\n    int a = 1;\n    void f() {\n        if (a > 1)\n            a = 2;\n        }\n    }\n    int g() { return a; }\n};\nint main() { return P().g(); }\n", "", 0},
		{"the brace of a function in a class", curriculum.Cpp, "struct P {\n    void f()\n        for (int i = 0; i < 3; i++) { }\n    }\n};\nint main() { P().f(); }\n", "", 0},
		{"semicolon above two words", curriculum.C, "enum { SIZE = 4 }\n\ntypedef struct { int a; } box;\nint main(void) { box b = {SIZE}; return b.a; }\n", "Line 1 has no `;` at its end.", 0},
		{"a parameter without std", curriculum.Cpp, "#include <string>\nstruct P { P(string f) { } };\nint main() { }\n", "`string` belongs to the standard library. Write `std::string`.", 0},
		{"bracket of a condition", curriculum.Cpp, cpp("    int a = 0;\n    if (!(std::cin >> a) {\n        return 1;\n    }"), "A `(` on line 4 is never closed. A `)` is missing.", 0},
		{"a loop outside of every function", curriculum.C, c("    puts(\"a\");\n}\n    for (int i = 0; i < 3; i++) {\n        puts(\"b\");\n    }"), "This `for` stands outside of every function. Is there a `}` too many above it, or a `{` missing?", 0},
		{"nothing wrong", curriculum.C, c("    return 0;"), "", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			b := build(t, test.language, test.code)
			mark := 0
			if len(b.Diagnostics) > 0 {
				mark = b.Diagnostics[0].MarkLine
			}
			if isClang { // it says some things in so few words that nothing is sure, and a few with less in them
				if b.Plain != "" && b.Plain != test.want && b.Plain != withClang[test.name] {
					t.Errorf("%q after %+v %s", b.Plain, b.Diagnostics, b.Log)
				}

				return
			}
			if b.Plain != test.want || mark != test.mark {
				t.Errorf("%q with the mark on line %d after %+v %s", b.Plain, mark, b.Diagnostics, b.Log)
			}
		})
	}
}

// Where a mistake lies between several files, what the message names is often not where it is.
func TestPlainWordsAcrossFiles(t *testing.T) {
	t.Parallel()
	type files = map[string]string
	library := files{"src/main.cpp": "#include \"tariff/tariff.h\"\nint main() { return price(1); }\n", "tariff/include/tariff/tariff.h": "int price(int kg);\n", "tariff/src/tariff.cpp": "int price(int kg) { return kg; }\n"}
	cmake := func(rest string) files {
		all := files{"CMakeLists.txt": "cmake_minimum_required(VERSION 3.20)\nproject(parcels LANGUAGES CXX)\n" + rest}
		maps.Copy(all, library)

		return all
	}
	twoObjects := files{"main.c": "void rebuild(void);\nint main(void) { rebuild(); return 0; }\n", "rebuild.c": "void rebuild(void) { }\n"}
	makefile := func(text string) files {
		all := files{"Makefile": text}
		maps.Copy(all, twoObjects)

		return all
	}
	for name, test := range map[string]struct {
		build string
		files files
		want  string
		place string // of the first message, as file:line
	}{
		"object forgotten in the link": {"make", makefile("app: main.o\n\tgcc main.o -o app\n"), "`rebuild` is in `rebuild.c`, and that file is not part of the link.", ""},
		"link not shown":               {"make", makefile("app: main.o\n\t@gcc main.o -o app\n"), "`rebuild` is in `rebuild.c`, but the linker did not find it there.", ""},
		"spaces for a tab":             {"make", makefile("app: main.o\n    gcc main.o -o app\n"), "Line 2 of the `Makefile` begins with spaces, and a command has to begin with a tab.", "Makefile:2"},
		"only compiled":                {"make", makefile("app: main.c\n\tgcc -c main.c -o app\n"), "`app` is not linked yet, so it cannot run. With `-c` the compiler stops before that.", ""},
		"header of a library":          {"cmake", cmake("add_library(tariff tariff/src/tariff.cpp)\nadd_executable(app src/main.cpp)\n"), "The file is there, in `tariff/include`, but the compiler does not know that it has to look there.", "src/main.cpp:1"},
		"library not linked":           {"cmake", cmake("include_directories(tariff/include)\nadd_library(tariff tariff/src/tariff.cpp)\nadd_executable(app src/main.cpp)\n"), "`price` is in `tariff/src/tariff.cpp`, and that file is not part of the link.", ""},
		"misspelled command":           {"cmake", cmake("add_executible(app src/main.cpp)\n"), "CMake has no command `add_executible`. Check the spelling.", "CMakeLists.txt:3"},
		"static in the other file": {"", files{"main.c": "int total(void);\nint main(void) { return total(); }\n", "stock.c": "static int total(void) { return 0; }\nint other(void) { return total(); }\n"},
			"`total` is `static` in `stock.c`, so only that file can use it.", ""},
		"other parameters": {"", files{"main.cpp": "int total(int a);\nint main() { return total(1); }\n", "stock.cpp": "int total(double a) { return a > 1; }\n"},
			"`total(int)` is declared, but the `total` in `stock.cpp` has other parameters.", ""},
		"class left out": {"", files{"main.cpp": "#include \"box.h\"\nint main() { return Box().get(); }\n", "box.h": "struct Box { int get(); };\n", "box.cpp": "#include \"box.h\"\nint get() { return 1; }\n"},
			"The `get` in `box.cpp` stands without `Box::` in front, so it does not belong to `Box`.", ""},
		"constructor without a body": {"", files{"main.cpp": "class Box { public: Box(int n); };\nint main() { Box b(1); }\n"}, "A constructor of `Box` is declared, but none of the files says what it does.", ""},
		"variable in a header": {"", files{"main.c": "#include \"a.h\"\nint main(void) { return pieces; }\n", "a.h": "int pieces = 0;\n", "b.c": "#include \"a.h\"\nint b(void) { return pieces; }\n"},
			"`pieces` is made in the header `a.h`, so every file that includes it makes another one.", ""},
		"not declared in this file": {"", files{"main.cpp": "int main() { return twice(1); }\n", "b.cpp": "int twice(int a) { return a; }\n"},
			"`twice` is in `b.cpp`, but `main.cpp` does not know it: no declaration of it stands above this line.", "main.cpp:1"},
		"semicolon at the end of a header": {"", files{"main.c": "#include \"a.h\"\n\nint main(void) {\n    return f();\n}\n", "a.h": "#ifndef A\n#define A\nint f(void)\n#endif\n", "f.c": "int f(void) { return 0; }\n"},
			"Line 3 of `a.h` has no `;` at its end.", "a.h:3"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			language := curriculum.C
			for file := range test.files {
				if strings.HasSuffix(file, ".cpp") {
					language = curriculum.Cpp
				}
			}
			b, err := Build(t.Context(), Program{Language: language, Build: test.build, Files: test.files})
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			place := ""
			if len(b.Diagnostics) > 0 {
				place = fmt.Sprintf("%s:%d", b.Diagnostics[0].File, b.Diagnostics[0].Line)
			}
			if b.Plain != test.want || place != test.place {
				t.Errorf("%q at %q after %+v %s", b.Plain, place, b.Diagnostics, b.Log)
			}
		})
	}
}
