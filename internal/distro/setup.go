package distro

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"

	_ "embed" // setup.sh
)

// State is how far a computer is that cannot run the lessons' programs by itself.
type State string

// The states. Ready is also that of every system but Windows.
const (
	Ready State = "ready"
	// NoWSL needs the part of Windows that runs Linux, for which Windows asks for permission, and then a Restart.
	NoWSL   State = "no_wsl"
	Restart State = "restart"
	// NoLinux needs only the app's own Linux system, which the app sets up alone.
	NoLinux State = "no_linux"
	// Working goes on by itself.
	Working State = "working"
	// Never is a computer that cannot do it, and Error says why.
	Never State = "never"
)

// Status is what the page shows.
type Status struct {
	State State `json:"state"`
	// Step says what is done while Working, and Done is how much of everything, from 0 to 1. It is below 0 when nobody knows.
	Step string  `json:"step"`
	Done float64 `json:"done"`
	// Error is why the last try ended, in a sentence.
	Error string `json:"error"`
	// Terminal is true where the learner's terminal is one that the app opens.
	Terminal bool `json:"terminal"`
}

//go:embed setup.sh
var setupScript string

// The base system, and what the whole setup takes of the disk.
const (
	baseURL   = "https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/ubuntu-base-24.04.5-base-amd64.tar.gz"
	baseSHA   = "e77b6f10c2590cef872b33ee9f635a0e3fd1f57fb074c0e52b5c7f56147a0c86"
	baseBytes = 30028293
	needBytes = 4 << 30
)

const (
	offline   = "The download broke off. Is this computer online? Then try again."
	noVirtual = "This computer's virtualization is switched off, and Linux needs it. It is switched on in the settings that the computer shows before Windows starts, the BIOS or UEFI. Look there for Virtualization, Intel VT-x, AMD-V or SVM. Your computer's maker says how to get there."
	refused   = "Windows asked for permission, and the answer was no. Try again and choose Yes. If Windows wants a password that you do not know, ask the person who looks after this computer."
	full      = "The disk has too little room. It needs 4 GB. Make room, and try again."
	tooOld    = "This Windows is too old to run Linux. It needs Windows 11, or Windows 10 in version 2004 or newer. Settings, Windows Update brings it."
	noStart   = "The Linux system could not be set up. Restart the computer, and try again."
)

// codes are parts of what wsl.exe says in every language, and what each means.
var codes = []struct{ code, says string }{
	{"HCS_E_HYPERV_NOT_INSTALLED", noVirtual},
	{"0x80370102", noVirtual},
	{"WSL_E_VIRTUAL_MACHINE_PLATFORM_REQUIRED", noVirtual},
	{"HCS_E_SERVICE_NOT_AVAILABLE", noStart},
	{"ERROR_DISK_FULL", full},
	{"0x80070070", full},
	{"ERROR_ACCESS_DISABLED_BY_POLICY", "Whoever looks after this computer does not allow Linux on it. Ask them, or learn on another computer."},
	{"WSL_E_DISABLED_BY_POLICY", "Whoever looks after this computer does not allow Linux on it. Ask them, or learn on another computer."},
}

// meant says in a sentence what wsl.exe means, and is empty when nobody knows.
func meant(said string) string {
	for _, c := range codes {
		if strings.Contains(said, c.code) {
			return c.says
		}
	}

	return ""
}

// why is meant for the setup, which has to say something.
func why(said string) string { return cmp.Or(meant(said), noStart) }

var aptLine = regexp.MustCompile(`^(dl|pm)status:[^:]*(?::[^:0-9][^:]*)?:([0-9.]+):`)

// follow turns the lines of setup.sh into a step and how much of everything is done. The download of the base system is the first tenth.
type follow struct {
	packages bool
	done     float64
}

func (f *follow) line(text string) (step string, done float64) {
	text = strings.TrimSpace(text)
	switch text {
	case "step packages":
		f.packages, f.done = true, 0.15
	case "step end":
		f.done = 0.95
	}
	if m := aptLine.FindStringSubmatch(text); m != nil && f.packages && f.done < 0.95 {
		part, _ := strconv.ParseFloat(m[2], 64)
		from, size := 0.15, 0.4
		if m[1] == "pm" {
			from = 0.55
		}
		f.done = max(f.done, from+size*part/100)
	}
	switch {
	case f.done >= 0.95:
		step = "Almost done"
	case f.done >= 0.55:
		step = "Installing the compiler and its tools"
	case f.packages:
		step = "Downloading the compiler and its tools"
	default:
		step, f.done = "Starting Linux", max(f.done, 0.12)
	}

	return step, f.done
}
