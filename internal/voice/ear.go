package voice

import (
	"log"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/plugins/audiocapture"
)

const (
	// pause is the quiet that ends a sentence.
	pause = 500 * time.Millisecond
	// lead is kept from before the voice detection noticed somebody, so that a soft first sound is not lost.
	lead = hearRate * 3 / 10
	// pass is how much more sound there is before the open sentence is written down again.
	pass = hearRate / 5
	// longest is after how much sound a sentence is closed although nobody took a breath.
	longest = 15 * hearRate
)

// Ear cuts the microphone's sound into sentences and has them written down. Freya finds words in every noise, so it gets only
// what the voice detection takes for somebody talking.
type Ear struct {
	write          func(samples []float32) (string, error)
	begins         func()
	hearing, heard func(text string)

	chunks chan []float32
	vad    *audiocapture.VAD
	open   []float32 // the last moments, or the whole sentence while somebody talks
	talks  bool
	done   int    // how much of open was written down last
	last   string // what that was
	next   int    // how much more is needed before the next time
}

// NewEar returns one that has clips written down by write.
func NewEar(write func([]float32) (string, error)) *Ear {
	return &Ear{
		write: write, chunks: make(chan []float32, 1500), // half a minute
		vad: audiocapture.NewVAD(audiocapture.VADOptions{ThresholdDB: -50, AdaptiveNoiseFloor: true, MinSpeech: 150 * time.Millisecond, MinSilence: pause}),
	}
}

// Listen takes sound at hearRate and never waits. nil is a stretch in which the microphone was not to be heard.
func (e *Ear) Listen(samples []float32) {
	select {
	case e.chunks <- slices.Clone(samples):
	default: // the computer does not keep up, and old sound is of no use
	}
}

// Close ends Run. Nothing may listen any more.
func (e *Ear) Close() { close(e.chunks) }

// Run works until Close. begins is told that somebody begins to speak, hearing the sentence so far, heard the finished one.
func (e *Ear) Run(begins func(), hearing, heard func(text string)) {
	e.begins, e.hearing, e.heard = begins, hearing, heard
	for chunk := range e.chunks {
		if chunk == nil {
			if e.talks { // what was said until then was meant to be heard
				e.finish(len(e.open))
			}
			e.open, e.talks, e.done = nil, false, 0
			e.vad.Reset()

			continue
		}
		e.take(chunk)
	}
}

func (e *Ear) take(chunk []float32) {
	e.open = append(e.open, chunk...)
	length := time.Duration(len(chunk)) * time.Second / hearRate
	switch e.vad.Process(audiocapture.ComputeLevel(chunk), length) {
	case audiocapture.VADSpeechStart:
		e.talks, e.done = true, 0
		e.begins()
	case audiocapture.VADSpeechEnd:
		// Half of the pause is left out: silence is where it hears words nobody said.
		e.finish(len(e.open) - int(pause/2*hearRate/time.Second))
		e.talks = false
	}
	switch {
	case !e.talks:
		e.open = append([]float32(nil), e.open[max(0, len(e.open)-lead):]...)
	case len(e.open) >= longest:
		cut := quietest(e.open)
		e.done = 0 // the last time went past the cut
		e.finish(cut)
		e.open, e.done = append([]float32(nil), e.open[cut:]...), 0
	case len(e.open)-e.done >= max(pass, e.next):
		begun := time.Now()
		e.last, e.done = e.words(e.open), len(e.open)
		// A busy computer gets time to keep up.
		e.next = int(2 * time.Since(begun) * hearRate / time.Second)
		if e.last != "" {
			e.hearing(e.last)
		}
	}
}

func (e *Ear) finish(end int) {
	text := e.last
	if e.done < end { // else the last time was after the last word already
		text = e.words(e.open[:max(0, end)])
	}
	e.last = ""
	if text != "" {
		e.heard(text)
	}
}

// words are what was said in a clip. One that could not be written down is as if it was not heard: the learner says it again.
func (e *Ear) words(samples []float32) string {
	text, err := e.write(samples)
	if err != nil {
		log.Print(err)
	}

	return text
}

// quietest is the middle of the quietest tenth of a second in the later part of a clip, most likely between two words.
func quietest(samples []float32) int {
	const width = hearRate / 10
	best, at := math.Inf(1), len(samples)
	for from := len(samples) * 6 / 10; from+width < len(samples)*9/10; from += width / 5 {
		if level := float64(audiocapture.ComputeLevel(samples[from : from+width]).RMS); level < best {
			best, at = level, from+width/2
		}
	}

	return at
}
