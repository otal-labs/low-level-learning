package curriculum

import "testing"

func TestWhatIsForAMacIsOnlyThere(t *testing.T) {
	const text = "a\n\n```c crash mac=run\nA\n```\n\n<!-- mac: no report. -->\n"
	if got := forMac(text, true); got != "a\n\n```c run\nA\n```\n\n**On a Mac:** no report.\n" {
		t.Errorf("on a Mac %q", got)
	}
	if got := forMac(text, false); got != "a\n\n```c crash\nA\n```\n\n\n" {
		t.Errorf("elsewhere %q", got)
	}
}
