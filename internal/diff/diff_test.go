package diff

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func written(lines []Line) string {
	var b strings.Builder
	for _, l := range lines {
		text := l.Text
		for _, m := range slices.Backward(l.Marks) {
			text = text[:m[0]] + "[" + text[m[0]:m[1]] + "]" + text[m[1]:]
		}
		b.WriteString(string(l.Sign) + text + "\n")
	}

	return b.String()
}

func TestLines(t *testing.T) {
	for _, c := range []struct{ name, before, after, want string }{
		{"nothing changed", "a\nb\n", "a\nb\n", "a\nb\n"},
		{"from nothing", "", "a\nb\n", "+a\n+b\n"},
		{"to nothing", "a\n", "", "-a\n"},
		{"one in the middle", "a\nc\n", "a\nb\nc\n", "a\n+b\nc\n"},
		{"a word", "int x = 1;\n", "int x = 12;\n", "-int x = 1;\n+int x = 1[2];\n"},
		{"two places", "a\nb\nc\nd\ne\n", "b\nc\nX\ne\n", "-a\nb\nc\n-d\n+X\ne\n"},
		{"went before came", "a\nb\nc\n", "x\nb2\ny\n", "-a\n-b\n-c\n+x\n+b[2]\n+y\n"},
		{"a missing sign", "return x\n", "return x;\n", "-return x\n+return x[;]\n"},
		{"a name in two places", "sum = sum + i;\n", "total = total + i;\n", "-[sum] = [sum] + i;\n+[total] = [total] + i;\n"},
		{"an indent", "a;\nb;\n", "a;\n    b;\n", "a;\n-b;\n+[    ]b;\n"},
		{"two signs in one line", "if (i <= 5)\n", "if (i < 5) {\n", "-if (i <[=] 5)\n+if (i < 5)[ {]\n"},
		{"lines that have nothing in common", "return 0;\n", "printf(\"x\");\n", "-return 0;\n+printf(\"x\");\n"},
		{"without an end of line", "a\nb", "a\nb\n", "a\nb\n"},
	} {
		got := written(Lines(c.before, c.after))
		if got != c.want {
			t.Errorf("%s:\n%swant\n%s", c.name, got, c.want)
		}
	}
}

// Whatever two texts are, the lines that are left and those that came are the new one, and those that went the old one.
func TestBothTextsAreInIt(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	text := func() string {
		var b strings.Builder
		for range r.IntN(12) {
			b.WriteString(strings.Repeat("é", r.IntN(3)) + string(rune('a'+r.IntN(4))) + "\n")
		}

		return b.String()
	}
	for range 3000 {
		before, after := text(), text()
		var was, is strings.Builder
		old, now := 0, 0
		for _, l := range Lines(before, after) {
			for _, m := range l.Marks {
				if m[0] >= m[1] || m[1] > len(l.Text) || !utf8.ValidString(l.Text[m[0]:m[1]]) {
					t.Fatalf("%+v marks what is not there", l)
				}
			}
			if l.Sign != Added {
				if old++; l.Old != old {
					t.Fatalf("line %d of the old one is called %d", old, l.Old)
				}
				was.WriteString(l.Text + "\n")
			}
			if l.Sign != Removed {
				if now++; l.New != now {
					t.Fatalf("line %d of the new one is called %d", now, l.New)
				}
				is.WriteString(l.Text + "\n")
			}
		}
		if was.String() != before || is.String() != after {
			t.Fatalf("%q to %q became %q and %q", before, after, was.String(), is.String())
		}
	}
}

func TestALineStandsAcrossFromWhatBecameOfIt(t *testing.T) {
	before := "int main(void) {\n    int n = 1;\n    return 0;\n}\n"
	after := "int main(void) {\n    int n = 12;\n    printf(\"%d\\n\", n);\n    puts(\"end\");\n    return 1;\n}\n"
	across := map[int]int{}
	for _, l := range Lines(before, after) {
		if l.Sign == Added {
			across[l.New] = l.Across
		}
	}
	if across[2] != 2 || across[3] != 0 || across[4] != 0 || across[5] != 3 {
		t.Errorf("across from the new lines stand %v", across)
	}
}

func TestALineThatMovedKnowsWhereItWas(t *testing.T) {
	for _, l := range Lines("one();\ntwo();\nthree();\n}\n", "}\ntwo();\nthree();\n    one();\n") {
		want := map[string]int{"one();": 4, "    one();": 1}[l.Text]
		if l.Moved != want {
			t.Errorf("%s%q moved %d, not %d", l.Sign, l.Text, l.Moved, want)
		}
	}
}
