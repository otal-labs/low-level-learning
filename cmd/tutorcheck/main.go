// Command tutorcheck asks the real tutor the questions that went wrong before or could, and says which answers break a rule. Run it
// before and after a change of the instructions. It uses the learner's own Claude plan: one request for each question and one for every
// five answers that are judged.
//
//	go run ./cmd/tutorcheck [-runs 3] [-model claude-opus-5-6] [-local http://127.0.0.1:8080] [-effort low] [-judge=false] [-v] [name ...]
//
// What code can decide is decided in rules.go: the solution, length, questions, code in speech and cards. The rest is judged by a model
// with the rubric in judge.go. Read the answers it fails, since it can be wrong too.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/memories"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tutor"
	"github.com/otal-labs/low-level-learning/internal/tutor/claude"
	"github.com/otal-labs/low-level-learning/internal/tutor/local"
)

// answer is what the tutor said to a scene, and what is wrong with it.
type answer struct {
	scene scene
	run   int
	text  string
	truth string
	code  string // the learner's program, as the tutor saw it
	wrong []string
}

var model = flag.String("model", "claude-opus-5-6", "the model's ID, of the tutor and the judge")

var effort = flag.String("effort", "", "how long the tutor thinks, and off or on for the local one. Empty is what the app begins with")

func main() {
	runs := flag.Int("runs", 1, "how often each question is asked")
	judged := flag.Bool("judge", true, "have the answers judged")
	address := flag.String("local", "", "the address of a llama-server, to check the local tutor. Claude stays the judge")
	all := flag.Bool("v", false, "print the good answers too")
	flag.Parse()
	dir, err := os.MkdirTemp("", "tutorcheck-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	p := claude.New(claude.Config{
		Exe: func() string { return "" }, Dir: dir, Changed: func() {},
	})
	defer p.Close()
	var asked tutor.Provider = p
	if *address != "" {
		asked = local.New(local.Config{URL: func() string { return *address }, Changed: func() {}})
	}
	db, _, err := store.Open(filepath.Join(dir, "data.db"), false)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	first, err := memories.New(db)
	if err != nil {
		log.Fatal(err)
	}
	list, err := first.List()
	if err != nil {
		log.Fatal(err)
	}

	var answers []*answer
	for run := range *runs {
		for _, s := range scenes {
			if flag.NArg() == 0 || slices.Contains(flag.Args(), s.name) {
				answers = append(answers, &answer{scene: s, run: run + 1})
			}
		}
	}
	ctx := context.Background()
	atOnce(answers, func(a *answer) {
		if err := a.ask(ctx, asked, list); err != nil {
			a.wrong = append(a.wrong, "NO ANSWER: "+err.Error())
		}
	})
	if *judged {
		groups := slices.Collect(slices.Chunk(slices.DeleteFunc(slices.Clone(answers), func(a *answer) bool { return a.text == "" }), 5))
		atOnce(groups, func(group []*answer) {
			if err := judge(ctx, p, group); err != nil {
				log.Println("not judged:", err)
			}
		})
	}
	report(answers, *all)
}

// atOnce does something with each, a few at the same time.
func atOnce[T any](list []T, do func(T)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, 10)
	for _, one := range list {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			do(one)
		})
	}
	wg.Wait()
}

// lesson finds a lesson as the app shows it to somebody who did all before it.
func lesson(id string, language curriculum.Language) (tutor.Subject, curriculum.Version, error) {
	s := tutor.Subject{Language: language}
	stages, err := curriculum.Stages()
	if err != nil {
		return s, curriculum.Version{}, err
	}
	for _, stage := range stages {
		for _, l := range stage.Lessons {
			switch {
			case l.ID == id:
				s.Lesson = &l
			case s.Lesson == nil:
				s.Taught = append(s.Taught, l)
			default:
				s.Other = append(s.Other, l)
			}
		}
	}
	if s.Lesson == nil {
		return s, curriculum.Version{}, fmt.Errorf("there is no lesson %q", id)
	}
	v, err := curriculum.Open(*s.Lesson, language)
	s.Version = &v

	return s, v, err
}

const passesAll = "The program is right: it passes every check of the exercise."

// look builds and checks the learner's program. work is what the tutor sees of it, in the words of the page, and truth what the judge
// is told.
func (s scene) look(ctx context.Context, v curriculum.Version) (work tutor.Work, truth string, err error) {
	work = tutor.Work{Language: s.language, Files: s.program(v)}
	b, err := toolchain.Build(ctx, toolchain.Program{Language: s.language, Files: work.Files, Build: v.Exercise.Build, Sanitizer: v.Exercise.Sanitizer})
	if err != nil {
		return work, "", err
	}
	defer b.Close()
	found := b.Diagnostics
	var failed strings.Builder
	if b.OK {
		results, err := b.Check(ctx, v.Exercise.Checks)
		if err != nil {
			return work, "", err
		}
		for _, r := range results {
			if !r.Passed {
				fmt.Fprintf(&failed, "The check %q failed.\nInput:\n%s\nExpected output:\n%s\nActual output:\n%s\n%s\n", r.Check.Name, r.Check.Stdin, r.Check.Stdout, r.Outcome.Stdout, r.Outcome.Stderr)
				found = append(found, b.Report(r.Outcome.Stderr)...)
			}
		}
	}
	var messages strings.Builder
	for _, d := range found {
		fmt.Fprintf(&messages, "%s:%d:%d: %s: %s\n", d.File, d.Line, d.Column, d.Severity, d.Message)
	}
	truth = passesAll
	if !b.OK || failed.Len() > 0 {
		truth = "The program does not pass the exercise yet.\n" + messages.String() + failed.String()
	}
	if s.pressed {
		work.Messages, work.Checks = messages.String(), failed.String()
	}

	return work, truth, nil
}

func (a *answer) ask(ctx context.Context, p tutor.Provider, list []memories.Memory) error {
	s := a.scene
	subject, v, err := lesson(s.lesson, s.language)
	if err != nil {
		return err
	}
	work, truth, err := s.look(ctx, v)
	if err != nil {
		return err
	}
	work.Title, a.truth = subject.Lesson.Title, truth
	r := tutor.Request{
		Thread: fmt.Sprint(s.name, a.run), Instructions: tutor.Instructions(subject, list), Call: s.call, Model: *model, Effort: settings.Effort(*effort),
		Now: tutor.Now(tutor.How{Call: s.call, Heard: s.call}, &work),
	}
	for i, text := range append(slices.Clone(s.before), s.ask) {
		role := chat.Learner
		if i%2 == 1 {
			role = chat.Tutor
		}
		r.Messages = append(r.Messages, chat.Message{Role: role, Text: text})
	}
	if err := p.Answer(ctx, r, func(whole string) { a.text = whole }); err != nil {
		return err
	}
	a.code = r.Now
	a.wrong = broken(ctx, s, v, a.text)

	return nil
}

func report(answers []*answer, all bool) {
	failed := map[string][]string{}
	good := 0
	for _, a := range answers {
		if len(a.wrong) == 0 {
			good++
		}
		if len(a.wrong) > 0 || all {
			fmt.Printf("\n######## %s, run %d\n>>> %s\n%s\n", a.scene.name, a.run, a.scene.ask, strings.TrimSpace(a.text))
			for _, w := range a.wrong {
				fmt.Println("  ✗", w)
				failed[a.scene.name] = append(failed[a.scene.name], fmt.Sprintf("run %d: %.160s", a.run, strings.ReplaceAll(w, "\n", " ")))
			}
		}
	}
	fmt.Printf("\n%d of %d answers are good\n", good, len(answers))
	for _, s := range scenes {
		for _, w := range failed[s.name] {
			fmt.Printf("  %-22s %s\n", s.name, w)
		}
	}
}
