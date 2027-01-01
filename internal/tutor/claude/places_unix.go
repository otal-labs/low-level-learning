//go:build !windows

package claude

const howToInstall = "Install it from claude.com/claude-code"

// places are where Claude Code installs itself, in the home folder or for everybody.
var places = []string{"~/.local/bin/claude", "~/.claude/local/claude", "~/.npm-global/bin/claude", "~/.bun/bin/claude", "/usr/local/bin/claude", "/usr/bin/claude", "/opt/homebrew/bin/claude"}

// program is what to start for a file that was found.
func program(found string) (string, error) { return found, nil }

// onPath is for Windows, where more programs install others in places of their own.
func onPath() string { return "" }

// signedOut says how to sign in.
func signedOut(string) error { return errSignedOut }
