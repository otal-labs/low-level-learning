package toolchain

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"syscall"
	"time"
)

// terminal is the screen of a program and its keyboard.
type terminal interface {
	io.ReadCloser
	io.StringWriter
	resize(cols, rows int)
	// ended is called when the program has. What it printed can still be read, and then Read fails.
	ended()
	// printed is the text of the program in what Read gave.
	printed(read string) string
}

const (
	// maxTerminal is what a program may print into a terminal, a hundred thousand short lines.
	maxTerminal = 1 << 20
	// keptTerminal is how much of the end is searched for a sanitizer's report.
	keptTerminal = 64 << 10
)

// Input is what the terminal sends: what was typed, a new size, or both.
type Input struct {
	Data       string
	Cols, Rows int
}

// Ended is how a run in a terminal went.
type Ended struct {
	ExitCode int
	// Report is where a sanitizer or an assertion stopped it.
	Report []Diagnostic
	// Plain says in a sentence what stopped it, empty when it ended as it should or that is not sure.
	Plain string
	// At is the message that Plain is about: the crash, or the warning that had told of it.
	At Diagnostic
	// Stopped is why the app ended it, empty when it ended by itself.
	Stopped string
}

// RunInTerminal runs the program in a terminal until it ends or ctx does. input is asked again and again until it fails,
// and once more after the end, so its source has to close then. output gets what the program prints. waits is called once, when the
// program is seen waiting for somebody to type. idles says every second in which that changed whether it did next to nothing in it.
func (b *Built) RunInTerminal(ctx context.Context, input func() (Input, error), output func([]byte) error, waits func(), idles func(idle bool)) (Ended, error) {
	running, stop := context.WithCancel(ctx)
	defer stop()
	cmd := b.Command(running)
	cmd.Env = append(cmd.Env, "TERM=xterm-256color", "COLORTERM=truecolor")
	tty, err := inTerminal(running, cmd, 80, 24)
	if err != nil {
		return Ended{}, fmt.Errorf("run the program in a terminal: %w", err)
	}
	defer tty.Close()
	tooMuch := guard(cmd)
	go func() {
		for {
			in, err := input()
			if err != nil {
				return
			}
			if in.Cols > 0 && in.Rows > 0 {
				tty.resize(min(in.Cols, 1000), min(in.Rows, 1000))
			}
			if _, err := tty.WriteString(in.Data); err != nil {
				return
			}
		}
	}()
	ended, why := make(chan struct{}), ""
	go func() {
		defer close(ended)
		_ = cmd.Wait()
		why = tooMuch()
		b.endRest(cmd)
		tty.ended()
	}()

	go func() {
		look := time.NewTicker(100 * time.Millisecond)
		defer look.Stop()
		seen, before, last := false, worked(cmd), -1
		for tick := 1; ; tick++ {
			select {
			case <-ended:
				return
			case <-look.C:
				if !seen && reads(cmd) {
					seen = true
					waits()
				}
				if tick%10 > 0 {
					continue
				}
				now := worked(cmd)
				idle := 0
				if now-before < 5 { // of a hundred
					idle = 1
				}
				if before = now; idle != last {
					last = idle
					idles(idle == 1)
				}
			}
		}
	}()

	var end Ended
	var tail []byte
	printed := 0
	buf := make([]byte, 32<<10)
	for {
		n, readErr := tty.Read(buf)
		if n > 0 && end.Stopped == "" {
			tail = append(tail, buf[:n]...)
			tail = tail[max(0, len(tail)-keptTerminal):]
			if err = output(bytes.Clone(buf[:n])); err != nil {
				break
			}
			if printed += n; printed > maxTerminal {
				end.Stopped = "It printed more than 1 MB. Does a loop never end?"
				stop()
			}
		}
		if readErr != nil { // EIO once nobody has the terminal open any more
			break
		}
		time.Sleep(4 * time.Millisecond) // gathers small pieces into one
	}
	stop()
	<-ended
	if ctx.Err() != nil {
		return end, ctx.Err() //nolint:wrapcheck // the caller's own
	}
	if err != nil {
		return end, fmt.Errorf("show what the program printed: %w", err)
	}
	text := tty.printed(string(tail))
	end.Report = b.Report(text)
	if strings.Contains(text, "hard rss limit exhausted") {
		end.Stopped = fmt.Sprintf("It used more than %d MB of memory.", memoryMB)
	}
	if why != "" {
		end.Stopped = why
	}
	var signal syscall.Signal
	end.ExitCode, signal = ending(cmd.ProcessState)
	if signal == tooLarge {
		end.Stopped = fmt.Sprintf("It wrote more than %d MB into a file.", maxFileKB>>10)
	}
	if end.Plain, end.At = b.account(end.Report); end.Plain == "" && end.Stopped == "" {
		end.Plain = signals[signal]
	}
	end.Report = b.taught(end.Report)

	return end, nil
}
