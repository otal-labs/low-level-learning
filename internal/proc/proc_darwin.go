package proc

import "os/exec"

// endsWithApp has a program end when the app is gone, also when it crashed. Only Linux does that by itself, so a shell that becomes the program
// leaves somebody behind who looks every two seconds whether both are still there.
func endsWithApp(cmd *exec.Cmd) {
	if cmd.Err != nil {
		return
	}
	const watch = `while kill -0 $$; do kill -0 $PPID || kill -9 $$; sleep 2; done`
	cmd.Args = append([]string{"/bin/sh", "-c", "(" + watch + `) </dev/null >/dev/null 2>&1 & exec "$@"`, "sh", cmd.Path}, cmd.Args[1:]...)
	cmd.Path = "/bin/sh"
}

// libraries says where a program finds those that came with it, for its environment. Here it knows that itself.
func libraries(string) []string { return nil }
