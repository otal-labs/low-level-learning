package app

import (
	"io"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
)

func TestACompileErrorIsShownInTheTerminal(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	var kinds []RunEventKind
	err := run(t.Context(), Program{Language: curriculum.C, Files: map[string]string{"main.c": "int main(void) {\n\treturn \"é\" + missing; // no\n}\n"}},
		func() (Terminal, error) { return Terminal{}, io.EOF },
		func(e RunEvent) error {
			kinds = append(kinds, e.Kind)
			out.Write(e.Data)

			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\r\n\x1b[0m\r\n") || strings.Contains(out.String(), "\r\n\r\n") {
		t.Errorf("an empty line is in %q", out.String())
	}
	// The tab stays a tab above the mark, and é counts once.
	if len(kinds) != 2 || !strings.Contains(out.String(), "main.c:2:15:") || !strings.Contains(out.String(), "      | \t"+strings.Repeat(" ", 13)+"\x1b[1;31m^") {
		t.Errorf("%v %q", kinds, out.String())
	}
}
