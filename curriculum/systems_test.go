package curriculum

import "testing"

func TestWhatIsForOneSystemIsOnlyThere(t *testing.T) {
	const text = "a\n\n```c crash mac=run\nA\n```\n```output mac=other windows=other\n1\n```\n\n<!-- mac: no report. -->\n<!-- windows: also. -->\n"
	for system, want := range map[string]string{
		"mac":     "a\n\n```c run\nA\n```\n```\n1\n```\n\n**On a Mac:** no report.\n\n",
		"windows": "a\n\n```c crash\nA\n```\n```\n1\n```\n\n\n**On Windows:** also.\n",
		"":        "a\n\n```c crash\nA\n```\n```output\n1\n```\n\n\n\n",
	} {
		if got := forSystem(text, system); got != want {
			t.Errorf("on %q %q", system, got)
		}
	}
}
