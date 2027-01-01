package distro

import "testing"

func TestFollowNeverGoesBack(t *testing.T) {
	var f follow
	last, steps := 0.0, map[string]bool{}
	for _, text := range []string{
		"step lists", "dlstatus:1:50.0000:Retrieving file 1 of 1", "pmstatus:ca-certificates:80.0:Installed", "step packages", "dlstatus:1:0.0:Retrieving file 1 of 90",
		"dlstatus:40:61.5:Retrieving file 40 of 90", "pmstatus:dpkg-exec:0.0000:Running dpkg", "pmstatus:libc6-dev:amd64:45.5:Unpacking libc6-dev", "nonsense", "step end",
	} {
		step, done := f.line(text)
		if done < last || done > 1 || step == "" {
			t.Errorf("%q: %q at %v after %v", text, step, done, last)
		}
		last, steps[step] = done, true
	}
	if last != 0.95 || len(steps) != 4 {
		t.Errorf("ended at %v with %v", last, steps)
	}
}
