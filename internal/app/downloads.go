package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/internal/distro"
	"github.com/otal-labs/low-level-learning/internal/tools"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// Downloads are the models and programs that run on this computer. Nothing is downloaded before the learner asks for it.
type Downloads struct {
	files *tools.Store
	// away has Live where the programs run in another system, nil elsewhere.
	away *distro.Machine
	// came is called when a part is complete.
	came func(tools.Part)

	mu   sync.Mutex
	jobs map[tools.Part]*job
}

// job is a download that runs, or how the last one ended.
type job struct {
	cancel context.CancelFunc
	over   chan struct{}
	busy   bool
	done   int64
	told   time.Time
	err    string
}

// Download is something that can be downloaded.
type Download struct {
	ID   tools.Part `json:"id"`
	Name string     `json:"name"`
	// Bytes is its size, and Done how much of it came while Busy.
	Bytes int64 `json:"bytes"`
	Done  int64 `json:"done"`
	Busy  bool  `json:"busy"`
	// Ready is true when it is on this computer.
	Ready bool `json:"ready"`
	// Error is why the last try ended early.
	Error string `json:"error"`
}

// DownloadsChanged is sent when a download went on, at most twice a second. Fetch the list again.
var DownloadsChanged = mygo.NewEvent[struct{}]("downloadsChanged")

var downloadNames = map[tools.Part]string{tools.Voice: "Speech for calls", tools.Local: "Local tutor", tools.Live: "Live help"}

// List returns what there is for this computer.
func (d *Downloads) List() []Download {
	out := make([]Download, 0, 3)
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, part := range []tools.Part{tools.Voice, tools.Local, tools.Live} {
		v := Download{ID: part, Name: downloadNames[part], Bytes: tools.Bytes(part), Ready: d.files.Here(part)}
		if d.away != nil && part == tools.Live {
			if v.Ready, v.Bytes = d.away.LiveHere(); v.Bytes == 0 {
				continue
			}
		} else if !tools.Runs(part) {
			continue
		}
		if j := d.jobs[part]; j != nil {
			v.Busy, v.Done, v.Error = j.busy, j.done, j.err
		}
		out = append(out, v)
	}

	return out
}

// Start downloads a part. It returns at once, and DownloadsChanged tells the rest.
func (d *Downloads) Start(id tools.Part) error {
	if downloadNames[id] == "" {
		return fmt.Errorf("there is no download called %q", id)
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.mu.Lock()
	defer d.mu.Unlock()
	if j := d.jobs[id]; j != nil && j.busy {
		cancel()

		return nil
	}
	j := &job{cancel: cancel, over: make(chan struct{}), busy: true}
	if d.jobs == nil {
		d.jobs = map[tools.Part]*job{}
	}
	d.jobs[id] = j
	go func() {
		defer close(j.over)
		defer cancel()
		fetch := d.files.Fetch
		if d.away != nil && id == tools.Live {
			fetch = func(ctx context.Context, _ tools.Part, progress func(int64)) error {
				return d.away.FetchLive(ctx, progress)
			}
		}
		err := fetch(ctx, id, func(done int64) {
			d.mu.Lock()
			j.done = done
			tell := time.Since(j.told) > 500*time.Millisecond
			if tell {
				j.told = time.Now()
			}
			d.mu.Unlock()
			if tell {
				_ = DownloadsChanged.Broadcast(struct{}{})
			}
		})
		d.mu.Lock()
		j.busy = false
		if err != nil && !errors.Is(err, context.Canceled) {
			j.err = tutor.Sentence(err)
		}
		d.mu.Unlock()
		_ = DownloadsChanged.Broadcast(struct{}{})
		if err == nil {
			d.came(id)
		}
	}()

	return nil
}

// Stop ends a download.
func (d *Downloads) Stop(id tools.Part) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if j := d.jobs[id]; j != nil {
		j.cancel()
	}
}

// closeAll ends the downloads and waits until what came of them, up to 37 GB, is off the disk.
func (d *Downloads) closeAll() {
	d.Stop(tools.Voice)
	d.Stop(tools.Local)
	d.Stop(tools.Live)
	d.mu.Lock()
	jobs := slices.Collect(maps.Values(d.jobs))
	d.mu.Unlock()
	for _, j := range jobs {
		<-j.over
	}
}
