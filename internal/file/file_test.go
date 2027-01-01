package file

import (
	"os"
	"path/filepath"
	"testing"
)

// What the learner made must be there again when somebody repairs the file, and the app must go on without it.
func TestADamagedFileIsPutAside(t *testing.T) {
	type state struct {
		Name string
		Ages map[string]int
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	for _, damaged := range []string{"", "{", "null\n", `{"Name":"half","Ages":{"a":1,"b":"x"}}`} {
		if err := os.WriteFile(path, []byte(damaged), 0o600); err != nil {
			t.Fatal(err)
		}
		v := state{Name: "first"}
		if found, err := Read(path, &v); found || err != nil || v.Name != "first" || v.Ages != nil {
			t.Errorf("%q was read as %+v, %v, %v", damaged, v, found, err)
		}
		if err := Write(path, v); err != nil {
			t.Fatal(err)
		}
	}
	kept, _ := filepath.Glob(filepath.Join(dir, "state.damaged-*.json"))
	if len(kept) != 4 {
		t.Errorf("of four damaged files there are %q", kept)
	}

	unreadable := filepath.Join(dir, "folder.json") // stands for rights and disks: root could read the rest
	if err := os.Mkdir(unreadable, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(unreadable, &state{}); err == nil {
		t.Error("a file that cannot be read counts as none, and would be written over")
	}
}
