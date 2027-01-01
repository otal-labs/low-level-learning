// Package proc runs the programs that work beside the app and end with it. The model servers listen on this computer only.
package proc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

// Server is a program that serves HTTP on 127.0.0.1.
type Server struct {
	URL string

	cmd  *exec.Cmd
	done chan struct{}
}

// Start runs a program with the arguments args gives for a free port, and returns once /health answers 200. The program
// ends with ctx. env is added to its environment.
func Start(ctx context.Context, log io.Writer, env []string, exe string, args func(port string) []string) (*Server, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("find a free port: %w", err)
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	_ = l.Close()
	cmd := Command(ctx, log, exe, args(port)...)
	cmd.Stdout = log
	// Its libraries are beside it, not where the loader looks.
	cmd.Env = slices.Concat(os.Environ(), libraries(filepath.Dir(exe)), env)
	if err := Begin(cmd); err != nil {
		return nil, fmt.Errorf("start %s: %w", filepath.Base(exe), err)
	}
	s := &Server{URL: "http://127.0.0.1:" + port, cmd: cmd, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(s.done)
	}()
	for {
		select {
		case <-s.done:
			return nil, fmt.Errorf("%s ended while it was starting (%s)", filepath.Base(exe), cmd.ProcessState)
		case <-ctx.Done():
			s.Stop()

			return nil, context.Cause(ctx)
		case <-time.After(100 * time.Millisecond):
			if Healthy(ctx, s.URL) == nil {
				return s, nil
			}
		}
	}
}

// Command is a program that ends with ctx and with the app, also with one that crashed: it may hold gigabytes. log gets what it says
// beside its output.
func Command(ctx context.Context, log io.Writer, exe string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stderr = log
	endsWithApp(cmd)

	return cmd
}

// Healthy asks a model server whether it is ready.
func Healthy(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/health", http.NoBody)
	if err != nil {
		return fmt.Errorf("ask the server: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("ask the server: %w", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("the server is still loading its model")
	}

	return nil
}

// Done is closed once the program ended.
func (s *Server) Done() <-chan struct{} { return s.done }

// Stop ends the program and waits until it is gone.
func (s *Server) Stop() {
	_ = s.cmd.Process.Kill()
	<-s.done
}
