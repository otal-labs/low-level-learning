package history

import (
	"strings"
	"testing"
)

const before = `#include <stdio.h>

int main(void) {
    int sum = 0;
    for (int i = 0; i <= 5; i++) {
        sum = sum + i;
    }
    printf("%d\n", sum);
    return 0;
}
`

func edited(was, is string) string { return strings.ReplaceAll(before, was, is) }

func TestSays(t *testing.T) {
	head := "#include <stdio.h>\n\nint main(void) {\n"
	for _, c := range []struct{ name, before, after, want string }{
		{"nothing", before, before, "Nothing changed since the version before."},
		{"one sign", "int a = 1\nint b;\n", "int a = 1;\nint b;\n", "You added `;` at the end of line 1."},
		{"one sign and two lines", "int a = 1\nint b;\n", "int a = 1;\nint b;\nint c;\nint d;\n", "You added two lines and added `;` at the end of line 1."},
		{"another sign", before, edited("i <= 5", "i < 5"), "You changed `<=` to `<` in line 5."},
		{"another number", before, edited("i <= 5", "i <= 50"), "You changed `5` to `50` in line 5."},
		{"a name", before, edited("sum", "total"), "You renamed `sum` to `total`."},
		{"not all of a name", before, edited("sum = sum + i", "sum = total + i"), "You changed `sum` to `total` in line 6."},
		{"another function is no new name", "    puts(x);\n    puts(y);\n", "    print(x);\n    print(y);\n", "You changed `puts` to `print` in line 1 and changed `puts` to `print` in line 2."},
		{"a type is no name", "int a;\nint b;\n", "long a;\nlong b;\n", "You changed `int` to `long` in line 1 and changed `int` to `long` in line 2."},
		{"a line that moved", "one();\ntwo();\nthree();\n", "two();\nthree();\none();\n", "You moved one line."},
		{"an indent", head + "return 0;\n}\n", head + "    return 0;\n}\n", "You changed the indent of one line."},
		{"spaces at the end", "a();\nb();\n", "a();  \nb();\n", "You changed the spaces at the end of one line."},
		{"spaces in an empty line", "a();\n\nb();\n", "a();\n    \nb();\n", "You changed the spaces at the end of one line."},
		{"an empty line", "a();\nb();\n", "a();\n\nb();\n", "You added an empty line."},
		{"lines that went", before, head + "    return 0;\n}\n", "You took out five lines."},
		{"another line", "    return 0;\n", "    printf(\"x\");\n", "You added one line and took out one line."},
		{"much of a line", "int a = 1 + 2;\n", "int b = 1 + 3;\n", "You renamed `a` to `b` and changed `2` to `3` in line 1."},
		{"two things in a line", "x = 1 + 2;\n", "x = 4 + 3;\n", "You changed line 1."},
		{"a space", "printf(\"%d\", a);\n", "printf(\"%d \", a);\n", "You added a space in line 1."},
		{"spaces that went", "puts(\"a   b\");\n", "puts(\"a b\");\n", "You took two spaces out of line 1."},
		{"a space for a sign", "printf(\"%d\\n\", a);\n", "printf(\"%d \", a);\n", "You changed line 1."},
		{"a name and a sign", before, strings.Replace(edited("sum", "total"), "i <= 5", "i < 5", 1), "You renamed `sum` to `total` and changed `<=` to `<` in line 5."},
		{"many", "int a = 1;\nint b = 1;\nint c = 1;\n", "int a = 2;\nint b = 3;\nint c = 4;\n", "You changed three lines."},
	} {
		if got := Says(Changes([]Part{{"main.c", c.before}}, []Part{{"main.c", c.after}}), Wrote); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
	two := func(a, b string) []Part { return []Part{{"main.c", a}, {"list.h", b}} }
	if got := Says(Changes(two("a;\n", "b;\n"), two("a;\n", "b;\nc;\n")), Ran); got != "You added one line, in `list.h`." {
		t.Error(got)
	}
	if got := Says(Changes(two("a;\n", "b;\n"), two("a;\nx;\n", "b;\nc;\n")), Ran); got != "You added two lines, in two files." {
		t.Error(got)
	}
}

func TestSaysOfMemory(t *testing.T) {
	was := []Part{{"Title", "Pace"}, {"Text", "Slowly."}, {"Category", "How you want to be taught"}, {"Switched on", "yes"}}
	is := []Part{{"Title", "Pace"}, {"Text", "Slowly."}, {"Category", "How you want to be taught"}, {"Switched on", "no"}}
	if got := SaysOfMemory(was, is, Changed); got != "Switched off. It was on before." {
		t.Error(got)
	}
	if got := NameOfMemory(was, is, Changed); got != "Switched off" {
		t.Error(got)
	}
	is[0].Text, is[3].Text = "Speed", "yes"
	if got := SaysOfMemory(was, is, Changed); got != "You renamed it. It was called “Pace” before." {
		t.Error(got)
	}
}
