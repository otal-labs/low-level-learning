package app

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/stats"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/work"
)

// Runner compiles and runs programs.
type Runner struct {
	Course *Course

	running atomic.Int32 // programs that are compiled, run or checked
}

// Terminal is what the terminal sends to the program: what was typed, or its new size.
type Terminal struct {
	Data string `json:"data"`
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
}

// RunEventKind says which fields of a RunEvent count.
type RunEventKind string

// The kinds, in the order they come: one built, any number of outputs, one ended when it was built. Waits comes at most once among the
// outputs, when the program is seen waiting for somebody to type, and idle each time it stops or begins to work.
const (
	RunBuilt  RunEventKind = "built"
	RunOutput RunEventKind = "output"
	RunWaits  RunEventKind = "waits"
	RunIdle   RunEventKind = "idle"
	RunEnded  RunEventKind = "ended"
)

// RunEvent is something that happened to a running program.
type RunEvent struct {
	Kind RunEventKind `json:"kind"`
	// OK, Diagnostics and Log belong to "built". OK is also of "idle": true while the program only waits.
	OK          bool                   `json:"ok"`
	Diagnostics []toolchain.Diagnostic `json:"diagnostics"`
	Log         string                 `json:"log"`
	// Plain says in one sentence what went wrong, as HTML, empty when that is not sure. "built" has one and so has "ended".
	Plain string `json:"plain"`
	// At is the message that Plain is about, with line 0 when it names no place.
	At toolchain.Diagnostic `json:"at"`
	// Data is what it printed, as bytes for the terminal.
	Data []byte `json:"data"`
	// ExitCode, Report and Stopped belong to "ended". Report is where in the learner's files a sanitizer stopped it.
	ExitCode int                    `json:"exitCode"`
	Report   []toolchain.Diagnostic `json:"report"`
	// Stopped is why the app ended it, empty when it ended by itself.
	Stopped string `json:"stopped"`
}

// Program is what to run.
type Program struct {
	// LessonID is the lesson whose exercise it is, empty for an example.
	LessonID  string              `json:"lessonId"`
	Language  curriculum.Language `json:"language"`
	Files     map[string]string   `json:"files"`
	Build     string              `json:"build"`
	Sanitizer string              `json:"sanitizer"`
	// Colours are for the code in the compiler's messages.
	Colours render.Colours `json:"colours"`
}

// Run compiles a program and runs it in a terminal until it ends or the page cancels the call.
func (r *Runner) Run(ctx context.Context, p Program, input *mygo.Source[Terminal], events *mygo.Channel[RunEvent]) error {
	r.running.Add(1)
	defer r.running.Add(-1)

	if p.LessonID != "" {
		if _, err := r.Course.keep(p.LessonID, p.Language, p.Files, history.Ran); err != nil {
			log.Print(err) // the program is worth more than its history
		}
	}

	return run(ctx, p, input.Recv, events.Send)
}

func run(ctx context.Context, p Program, input func() (Terminal, error), send func(RunEvent) error) error {
	b, err := toolchain.Build(ctx, toolchain.Program{Language: p.Language, Files: p.Files, Build: p.Build, Sanitizer: p.Sanitizer, First: inFirstStage(p.LessonID)})
	if err != nil {
		return err
	}
	defer b.Close()
	if err := send(RunEvent{Kind: RunBuilt, OK: b.OK, Diagnostics: b.Diagnostics, Log: b.Log, Plain: render.Inline(b.Plain), At: b.At}); err != nil {
		return err
	}
	if text := messages(p, b); len(text) > 0 {
		if err := send(RunEvent{Kind: RunOutput, Data: text}); err != nil {
			return err
		}
	}
	if !b.OK {
		return nil
	}
	end, err := b.RunInTerminal(ctx, func() (toolchain.Input, error) {
		in, err := input()

		return toolchain.Input(in), err
	}, func(data []byte) error { return send(RunEvent{Kind: RunOutput, Data: data}) },
		func() { _ = send(RunEvent{Kind: RunWaits}) }, // a page that is gone ends the run
		func(idle bool) { _ = send(RunEvent{Kind: RunIdle, OK: idle}) })
	if err != nil {
		return err
	}

	return send(RunEvent{Kind: RunEnded, ExitCode: end.ExitCode, Report: end.Report, Stopped: end.Stopped, Plain: render.Inline(end.Plain), At: end.At})
}

// inFirstStage is false for an example, which belongs to no lesson here.
func inFirstStage(lessonID string) bool {
	stages, err := curriculum.Stages()

	return err == nil && slices.ContainsFunc(stages[0].Lessons, func(l curriculum.Lesson) bool { return l.ID == lessonID })
}

// messages writes what the compiler said for the terminal, the way it does itself.
func messages(p Program, b *toolchain.Built) []byte {
	var out bytes.Buffer
	if p.Build != "" { // make and cmake print the messages in between their own
		if !b.OK || len(b.Diagnostics) > 0 {
			out.WriteString(b.Log + "\n")
		}

		return bytes.ReplaceAll(out.Bytes(), []byte("\n"), []byte("\r\n"))
	}
	colours := map[string]string{"error": "\x1b[1;31m", "warning": "\x1b[1;33m", "note": "\x1b[1;36m"}
	shown := toolchain.Diagnostic{}
	for _, d := range b.Diagnostics {
		if d.File != "" {
			fmt.Fprintf(&out, "\x1b[1m%s:%d:%d:\x1b[0m ", d.File, d.Line, d.Column)
		}
		fmt.Fprintf(&out, "%s%s:\x1b[0m %s\n", colours[d.Severity], d.Severity, d.Message)
		lines := strings.Split(p.Files[d.File], "\n")
		if d.Line < 1 || d.Line > len(lines) || d.File == shown.File && d.Line == shown.Line && d.Column == shown.Column {
			continue
		}
		shown = d
		line := strings.TrimRight(lines[d.Line-1], "\r")
		fmt.Fprintf(&out, "%5d | ", d.Line)
		var coloured bytes.Buffer
		_ = render.Terminal(&coloured, string(p.Language), line, "xterm-256color", "truecolor", p.Colours) // a bytes.Buffer does not fail
		out.Write(bytes.ReplaceAll(coloured.Bytes(), []byte("\n"), nil))                                   // one follows a comment
		// The mark stands under the column whatever the tabs before it are worth.
		before := []rune(line)
		before = before[:min(max(d.Column-1, 0), len(before))]
		for i, r := range before {
			if r != '\t' {
				before[i] = ' '
			}
		}
		fmt.Fprintf(&out, "\x1b[0m\n      | %s%s^\x1b[0m\n", string(before), colours[d.Severity])
	}
	if b.Log != "" {
		out.WriteString(b.Log + "\n")
	}

	return bytes.ReplaceAll(out.Bytes(), []byte("\n"), []byte("\r\n"))
}

// Check runs the checks of a lesson's exercise on the files, and ticks the lesson when all pass.
func (r *Runner) Check(ctx context.Context, lessonID string, language curriculum.Language, files map[string]string) (CheckReport, error) {
	r.running.Add(1)
	defer r.running.Add(-1)
	_, v, err := open(lessonID, language)
	if err != nil {
		return CheckReport{}, err
	}
	version, err := r.Course.keep(lessonID, language, files, history.Checked)
	if err != nil {
		log.Print(err)
	}
	b, err := toolchain.Build(ctx, toolchain.Program{Language: language, Files: files, Build: v.Exercise.Build, Sanitizer: v.Exercise.Sanitizer, First: inFirstStage(lessonID)})
	if err != nil {
		return CheckReport{}, err
	}
	defer b.Close()
	report := CheckReport{Built: b.OK, Diagnostics: b.Diagnostics, Log: b.Log, Plain: render.Inline(b.Plain), At: b.At}
	if !b.OK {
		r.checked(lessonID, language, version, false)

		return report, nil
	}
	if report.Results, err = b.Check(ctx, v.Exercise.Checks); err != nil {
		return report, err
	}
	for i := range report.Results {
		report.Results[i].Check.Name = render.Inline(report.Results[i].Check.Name)
		report.Results[i].Plain = render.Inline(report.Results[i].Plain)
	}
	report.Passed = !slices.ContainsFunc(report.Results, func(r toolchain.CheckResult) bool { return !r.Passed })
	for _, result := range report.Results {
		if len(result.Report) > 0 {
			report.Diagnostics = append(report.Diagnostics, result.Report...)

			break // the others are nearly always the same mistake
		}
	}
	r.checked(lessonID, language, version, report.Passed)
	if report.Passed {
		return report, r.Course.SetDone(lessonID, language, true)
	}

	return report, nil
}

// checked keeps how a check ended, for the statistics and the history.
func (r *Runner) checked(lessonID string, language curriculum.Language, version int64, passed bool) {
	if err := r.Course.db.Write(func(tx *sql.Tx) error {
		if err := stats.Checked(tx, lessonID, language, passed, time.Now()); err != nil || !passed {
			return err
		}

		return work.Passed(tx, version)
	}); err != nil {
		log.Print(err) // the learner waits for the report
	}
}

// Missing says what has to be installed before a program can be compiled, empty when nothing.
func (r *Runner) Missing() string { return toolchain.Missing() }
