package curriculum_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// counted is a line of `uniq -c`, which not every system moves as far to the right.
var counted = regexp.MustCompile(`(?m)^ +(\d+ )`)

var blamed = regexp.MustCompile(`(?m)^([0-9a-f]{7})[0-9a-f] `)

// anyGit takes away what versions of git differ in: one more character in the names that blame prints, and quotes around good and bad.
func anyGit(text string) string {
	return strings.NewReplacer("'good'", "good", "'bad'", "bad").Replace(blamed.ReplaceAllString(text, "$1 "))
}

// TestHistory makes the repository of reading-a-codebase the way the learner does and types its sessions, since the text names commits
// and the smallest change to the script gives them all other names. "…" stands for lines that were left out.
func TestHistory(t *testing.T) {
	stages, err := curriculum.Stages()
	if err != nil {
		t.Fatal(err)
	}
	lesson, ok := curriculum.Find(stages, "reading-a-codebase")
	if !ok {
		t.Fatal("no lesson reading-a-codebase")
	}
	for _, language := range lesson.Languages {
		t.Run(string(language), func(t *testing.T) {
			t.Parallel()
			v, err := curriculum.Open(lesson, language)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			// Settings a learner may have, which must not change the names of the commits, nor be changed.
			settings := "[user]\n\tname = Carol\n\temail = carol@example.com\n[commit]\n\tgpgsign = true\n[init]\n\tdefaultBranch = trunk\n"
			if err := os.WriteFile(filepath.Join(dir, ".gitconfig"), []byte(settings), 0o600); err != nil {
				t.Fatal(err)
			}
			shell := func(in, command string) string {
				cmd := exec.CommandContext(t.Context(), "bash", "-c", command)
				cmd.Dir, cmd.Env = in, []string{"HOME=" + dir, "PATH=/usr/bin:/bin"}
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Errorf("%s: %v\n%s", command, err, out)
				}

				return counted.ReplaceAllString(strings.TrimRight(string(out), "\n"), "$1")
			}

			_, script, _ := strings.Cut(v.Text, "\n```sh\n")
			script, rest, _ := strings.Cut(script, "\n```\n")
			shell(dir, script)
			sessions := 0
			for _, fence := range strings.Split(rest, "\n```\n$ ")[1:] {
				fence, _, _ = strings.Cut(fence, "\n```\n")
				for _, step := range strings.Split(fence, "\n$ ") {
					sessions++
					command, want, _ := strings.Cut(step, "\n")
					want = counted.ReplaceAllString(want, "$1")
					got := "\n" + shell(filepath.Join(dir, "tram"), command) + "\n"
					got, want = anyGit(got), anyGit(want)
					left := got
					for _, part := range strings.Split("\n"+want+"\n", "…") {
						_, after, found := strings.Cut(left, strings.TrimSuffix(part, "\n"))
						if !found {
							t.Fatalf("%s prints:%s\nand the lesson says:\n%s", command, got, want)
						}
						left = after
					}
					if !strings.Contains(want, "…") && strings.TrimSpace(got) != strings.TrimSpace(want) {
						t.Errorf("%s prints:%s\nand the lesson says:\n%s", command, got, want)
					}
				}
			}
			if sessions < 10 {
				t.Errorf("found only %d commands", sessions)
			}
			after, err := os.ReadFile(filepath.Join(dir, ".gitconfig"))
			if err != nil || string(after) != settings {
				t.Errorf("the settings of git were changed: %s %v", after, err)
			}
		})
	}
}
