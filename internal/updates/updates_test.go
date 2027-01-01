package updates

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"syscall"
	"testing"
)

type fake struct {
	found  bool
	page   string
	err    error
	checks int
}

func (f *fake) Enabled() bool   { return true }
func (f *fake) Current() string { return "0.1.0" }
func (f *fake) Version() string { return "0.2.0" }
func (f *fake) Page() string    { return f.page }
func (f *fake) Check(context.Context) (Candidate, error) {
	f.checks++
	if !f.found {
		return nil, f.err
	}

	return f, nil
}

func (f *fake) Install(_ context.Context, progress func(int64, int64)) error {
	progress(1, 2)

	return f.err
}

// The version that runs would find the update that is ready again and again, every six hours.
func TestAnUpdateIsInstalledOnce(t *testing.T) {
	app := &fake{found: true, err: errors.New("the disk is full")}
	var went []string
	m := New(app, func(s Status) { went = append(went, string(s.State)) })
	m.Check(t.Context())
	app.err = nil
	m.Check(t.Context())
	m.Check(t.Context())
	if got := strings.Join(went, " "); app.checks != 2 || got != "checking downloading downloading failed checking downloading downloading ready" {
		t.Errorf("%d checks: %s", app.checks, got)
	}
	if now := m.Status(); now.Version != "0.2.0" || now.Current != "0.1.0" {
		t.Errorf("%+v", now)
	}
}

// A copy from a package says that there is a newer version, leaves the folder alone, and goes on looking.
func TestACopyFromAPackageOnlyTells(t *testing.T) {
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "https://example.com/releases/tag/v0.2.0")
		w.WriteHeader(http.StatusFound)
	}))
	defer github.Close()
	for current, want := range map[string]string{"0.1.9": "0.2.0", "0.2.0": "", "0.10.0": ""} {
		up, err := newer(t.Context(), github.URL, current)
		if err != nil || want == "" && up != nil || want != "" && (up == nil || up.Version() != want || up.Page() != github.URL) {
			t.Errorf("%s finds %v, %v", current, up, err)
		}
	}
	app := &fake{found: true, page: "https://example.com", err: errors.New("it was installed")}
	m := New(app, func(Status) {})
	m.Check(t.Context())
	m.Check(t.Context())
	if now := m.Status(); now.State != ByHand || now.Version != "0.2.0" || now.Page != app.page || app.checks != 2 {
		t.Errorf("%+v after %d checks", now, app.checks)
	}
}

// A full disk is no missing network: the learner would look for the mistake at the wrong place.
func TestTheReasonIsTheRightOne(t *testing.T) {
	disk := func(errno syscall.Errno) error { return &os.PathError{Op: "write", Path: "/app", Err: errno} }
	for want, err := range map[string]error{
		"disk is full":             disk(syscall.ENOSPC),
		"cannot be written to":     disk(syscall.EROFS),
		"GitHub has trouble":       errors.New("mygo: checking for updates: GET https://example.com/update.json: 503 Service Unavailable"),
		"broke off":                errors.New("mygo: installing the update: the download stalled: the connection sent nothing"),
		"Is this computer online?": &url.Error{Op: "Get", URL: "https://example.com", Err: &net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.ENETUNREACH)}},
	} {
		if got := reason(err); !strings.Contains(got, want) {
			t.Errorf("%v is %q", err, got)
		}
	}
}
