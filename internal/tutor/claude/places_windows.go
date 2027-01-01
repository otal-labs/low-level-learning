package claude

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const howToInstall = "Open PowerShell from the Start menu, type irm https://claude.ai/install.ps1 | iex and press Enter. Then come back"

// places are where Claude Code installs itself, in the home folder: with its own installer, with npm, with Bun and with WinGet.
var places = []string{
	"~/.local/bin/claude.exe", "~/AppData/Roaming/npm/claude.cmd", "~/.bun/bin/claude.exe", "~/AppData/Local/Microsoft/WinGet/Links/claude.exe",
}

// program is what to start for a file that was found. npm puts a script for the command line beside the real program, and a script cannot be
// given the tutor's instructions: its arguments end with the first line.
func program(found string) (string, error) {
	if ext := strings.ToLower(filepath.Ext(found)); ext == ".exe" {
		return found, nil
	}
	exe := filepath.Join(filepath.Dir(found), "node_modules", "@anthropic-ai", "claude-code", "bin", "claude.exe")
	if _, err := os.Stat(exe); err != nil {
		return "", errors.New("the Claude Code on this computer is too old. Open PowerShell, type npm install -g @anthropic-ai/claude-code and press Enter. Then come back")
	}

	return exe, nil
}

// onPath finds one that something else installed.
func onPath() string {
	found, err := exec.LookPath("claude")
	if err != nil || !filepath.IsAbs(found) {
		return ""
	}

	return found
}

// signedOut says how to sign in. The installer does not put the program where a terminal finds it by its name.
func signedOut(exe string) error {
	return outHere(exe)
}

// outHere is errSignedOut with the path of the program.
type outHere string

func (o outHere) Error() string {
	return "Claude Code is not signed in. Open PowerShell from the Start menu, type & \"" + string(o) + "\" auth login and press Enter. Then come back"
}

func (outHere) Is(target error) bool { return target == errSignedOut } //nolint:errorlint // this is what errors.Is asks
