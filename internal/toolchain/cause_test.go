package toolchain

import (
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// The crash names a line and what was wrong there, the warning what the learner wrote. A warning that has nothing to do with it must
// never get the blame.
func TestAWarningThatToldOfTheCrashComesFirst(t *testing.T) {
	if isClang {
		t.Skip("only GCC's warnings are known, and with clang the crash itself is told")
	}
	t.Parallel()
	c := "#include <stdio.h>\n#include <string.h>\n"
	for name, test := range map[string]struct {
		language curriculum.Language
		code     string
		want     string
	}{
		"scanf without &": {curriculum.C, c + "int main(void) {\n  int n = 0;\n  scanf(\"%d\", n);\n}\n",
			"In line 5: `scanf` has to know where to put the value. Write `&` in front of the variable. That stopped the program."},
		"a number for a text": {curriculum.C, c + "int main(void) {\n  printf(\"%s\\n\", 5);\n}\n",
			"In line 4: `%s` is for a text, but the value given for it is of type `int`. That stopped the program."},
		"a character for a text": {curriculum.C, c + "int main(void) {\n  char a = 'a';\n  return strlen(a) == 1;\n}\n",
			"In line 5: Value 1 for `strlen` has to be a whole text, and this is a single character or a number. That stopped the program."},
		"a number where a function wants an address": {curriculum.C, "void set(int *p) {\n  *p = 3;\n}\nint main(void) {\n  int n = 7;\n  set(n);\n}\n",
			"In line 6: Value 1 for `set` has to be the address of the `int`, and not the `int` itself. That stopped the program in line 2."},
		"what a function returns is gone": {curriculum.C, "int *make(void) {\n  int n = 4;\n  return &n;\n}\nint main(void) {\n  int *p = make();\n  return *p;\n}\n",
			"In line 3: The variable is gone when the function returns. Its address leads to nothing then. That stopped the program in line 7."},
		"= for ==": {curriculum.C, c + "int main(void) {\n  int a[3] = {1}, i = 0;\n  if (i = 3) puts(\"end\");\n  return a[i];\n}\n",
			"In line 5: A single `=` stores a value. Write `==` to compare. That stopped the program in line 6."},
		"; behind a for": {curriculum.C, c + "int main(void) {\n  int a[3] = {1}, i;\n  for (i = 0; i < 3; i++);\n    printf(\"%d\", a[i]);\n}\n",
			"In line 5: The `;` at the end of this line is all that the `for` does. What stands below is not part of it. That stopped the program in line 6."},
		"& and ==": {curriculum.C, "#include <assert.h>\nint main(int argc, char **argv) {\n  (void)argv;\n  assert((argc + 5) & 2 == 2);\n}\n",
			"In line 4: `==` comes before a single `&`. For bits, the `&` needs `(` and `)` around it. Two conditions are joined with `&&`. That stopped the program."},

		"another value without one in the same line": {curriculum.C, c + "int main(void) {\n  int n;\n  int *p = NULL;\n  printf(\"%d %d\", n, *p);\n}\n",
			"In line 6, this pointer is null, so there is nothing at its end."},
		"another wrong % in the same line": {curriculum.C, c + "int main(void) {\n  long n = 5;\n  int *p = NULL;\n  printf(\"%d %d\", n, *p);\n}\n",
			"In line 6, this pointer is null, so there is nothing at its end."},
		"<= and not the sign of the size": {curriculum.Cpp, "#include <vector>\nint main() {\n  std::vector<int> v{1};\n  int sum = 0;\n  for (int i = 0; i <= v.size(); i++) sum += v[i];\n}\n",
			"In line 5, there is no element with this index. The first is 0, and the last is the size less one."},
		"a new value after the =": {curriculum.C, c + "int main(void) {\n  int a[3] = {1}, i = 0;\n  if (i = 1) puts(\"end\");\n  i = 3;\n  return a[i];\n}\n",
			"In line 7, index 3 is outside of this array. It has 3 places, and the first index is 0."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := build(t, test.language, test.code)
			if !b.OK { // from version 14 on GCC refuses some of these, and says the same before there is a crash
				if b.Plain == "" || !strings.Contains(test.want, b.Plain) {
					t.Errorf("%q", b.Plain)
				}

				return
			}
			results, err := b.Check(t.Context(), []curriculum.Check{{Stdin: "5\n", Stdout: "-"}})
			if err != nil {
				t.Fatal(err)
			}
			if got := results[0].Plain; got != test.want {
				t.Errorf("%q", got)
			}
		})
	}
}

// Pointers and the stack are stages away from the first lessons, where a crash can be about them all the same.
func TestTheFirstStageHearsOfNoPointers(t *testing.T) {
	t.Parallel()
	b := build(t, curriculum.C, "int main(void) {\n  int *p = 0;\n  return *p;\n}\n")
	b.first = true
	results, err := b.Check(t.Context(), []curriculum.Check{{}})
	if err != nil {
		t.Fatal(err)
	}
	if got := results[0].Plain; got != "In line 3, this needs a place in memory, and it got none." {
		t.Errorf("%q", got)
	}
	if r := results[0].Report; len(r) != 1 || strings.Contains(r[0].Message, "pointer") {
		t.Errorf("the report is %+v", r)
	}
}

// The link beside a sentence goes to what the sentence is about, and the linker names no line. A warning about something else did.
func TestTheLinkersSentenceLeadsNowhere(t *testing.T) {
	t.Parallel()
	b := build(t, curriculum.C, "int total(void);\nint main(void) {\n  int unused;\n  return total();\n}\n")
	if b.Plain != "`total` is used, but none of the files says what it does." || b.At.Line != 0 || len(b.Diagnostics) == 0 {
		t.Errorf("%q leads to %+v", b.Plain, b.At)
	}
}
