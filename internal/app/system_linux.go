package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

// dataHome is where programs keep their data, in the home folder.
const dataHome = ".local/share"

// pactl comes with every desktop that has PulseAudio or PipeWire. Without it there is only the system's choice.
const pactl = "/usr/bin/pactl"

// devices lists the microphones and speakers. MyGo knows only the system's choice of them.
func devices() (Devices, error) {
	out := Devices{Microphones: []Device{}, Speakers: []Device{}}
	if _, err := os.Stat(pactl); err != nil {
		return out, nil
	}
	list := func(what string) ([]Device, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, pactl, "-f", "json", "list", what)
		cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
		data, err := cmd.Output()
		if err != nil {
			log.Printf("%s list %s: %v", pactl, what, err)

			return nil, errors.New("this computer's microphones and speakers cannot be listed, so the system's own choice is used. Is its sound system running?")
		}
		var found []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			// Monitor is set for a source that only repeats what a speaker plays.
			Monitor string `json:"monitor_source"`
		}
		if err := json.Unmarshal(data, &found); err != nil {
			return nil, fmt.Errorf("list the %s: %w", what, err)
		}
		all := make([]Device, 0, len(found))
		for _, d := range found {
			if what == "sinks" || d.Monitor == "" {
				all = append(all, Device{ID: d.Name, Name: d.Description})
			}
		}

		return all, nil
	}
	var err error
	if out.Microphones, err = list("sources"); err != nil {
		return out, err
	}
	out.Speakers, err = list("sinks")

	return out, err
}

var cEnvironment = sync.OnceValues(func() (setenv func(name, value string, overwrite int32) int32, unsetenv func(name string) int32) {
	libc, err := purego.Dlopen("libc.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, nil
	}
	purego.RegisterLibFunc(&setenv, libc, "setenv")
	purego.RegisterLibFunc(&unsetenv, libc, "unsetenv")

	return setenv, unsetenv
})

// pick says which device MyGo's audio gets when it asks for the system's choice, empty for that itself. PulseAudio's library
// reads it from the C environment, where Go's own Setenv does not reach. It counts for the next device that is opened.
func pick(variable, id string) {
	setenv, unsetenv := cEnvironment()
	switch {
	case setenv == nil:
	case id == "":
		unsetenv(variable)
	default:
		setenv(variable, id, 1)
	}
}
