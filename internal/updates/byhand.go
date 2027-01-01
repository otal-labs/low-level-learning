package updates

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"runtime/debug"
	"strings"

	"github.com/egoist/mygo"
)

// byHand is a version that the learner has to download and install.
type byHand struct{ version, page string }

func (b byHand) Version() string { return b.version }
func (b byHand) Page() string    { return b.page }

func (b byHand) Install(context.Context, func(downloaded, total int64)) error {
	return errors.New("this copy cannot install an update")
}

// releases is the page of the newest release. The module is named after its repository.
func releases() string {
	info, _ := debug.ReadBuildInfo()

	return "https://" + info.Main.Path + "/releases/latest"
}

// newer asks GitHub for the newest release, whose page answers with the way to its tag. It returns nil when current is as new.
func newer(ctx context.Context, page, current string) (Candidate, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, page, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("look for a release: %w", err)
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("look for a release: %w", err)
	}
	_ = resp.Body.Close()
	tag := resp.Header.Get("Location")
	if !strings.Contains(tag, "/releases/tag/v") {
		return nil, fmt.Errorf("look for a release: GET %s: %s", page, resp.Status)
	}
	version := strings.TrimPrefix(path.Base(tag), "v")
	if mygo.CompareUpdateVersions(version, current) <= 0 {
		return nil, nil
	}

	return byHand{version, page}, nil
}
