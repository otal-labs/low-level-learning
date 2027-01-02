package toolchain

import (
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// A program that is taken for one of Unix loses every look for its mistakes with memory, and one that is not does not compile.
func TestOnlyWhatNeedsUnixIsBuiltForIt(t *testing.T) {
	for code, want := range map[string]bool{
		"#include <unistd.h>\nint main() { fork(); }":                                                       true,
		"#include <sys/socket.h>\nint main() { }":                                                           true,
		"#include <signal.h>\n#include <unistd.h>\nint main() { struct sigaction a; sigaction(2, &a, 0); }": true,
		"#include <signal.h>\nint main() { signal(SIGINT, SIG_IGN); }":                                      false,
		"#include <unistd.h>\nint main() { sleep(1); }":                                                     false,
		"#include <unistd.h>\nvoid pause() { }\nint main() { pause(); }":                                    false,
		"#include <unistd.h>\nint main() { game.pause(); enemy->kill(); }":                                  false,
		"#include <unistd.h>\nint main() { puts(\"call fork() now\"); } // pipe()":                          false,
		"#include <windows.h>\n#include <signal.h>\nint main() { kill(1); }":                                false,
		"#include <iostream>\nint main() { std::string s; getline(std::cin, s); }":                          false,
	} {
		if got := forUnix(Program{Language: curriculum.Cpp, Files: map[string]string{"main.cpp": code}}); got != want {
			t.Errorf("%v: %s", got, code)
		}
	}
	if !forUnix(Program{Language: curriculum.C, Files: map[string]string{"main.c": "#include <stdio.h>\nint main(void) { getline(&line, &size, stdin); }"}}) {
		t.Error("getline of C")
	}
}

// The C library of Windows takes a long double for a double, and its own scanf_s has one argument more.
func TestFormatsOfWindows(t *testing.T) {
	b := build(t, curriculum.C, `#include <stdio.h>
int main(void) {
    char word[10], out[40];
    int n;
    long double l = 0;
    sscanf_s("abc 7", "%9s %d", word, 10, &n);
    sscanf("2.5 9", "%Lf %d", &l, &n);
    snprintf(out, sizeof out, "%.3Lf %d", l, 4);
    printf("%s %d %Lf %5.1Lf %s %s\n", word, n, l, 1.5L, "end", out);
}
`)
	out, err := b.Run(t.Context(), "")
	if want := "abc 9 2.500000   1.5 end 2.500 4\n"; err != nil || out.Stdout != want {
		t.Errorf("%q and not %q, %v %s", out.Stdout, want, err, out.Stderr)
	}
}

// shown is what a program printed, without what the console draws around it.
func shown(drawn string) string {
	return strings.ReplaceAll((&console{cols: 100}).printed(drawn), "\n", "\r\n")
}

// The kit leaves most of the headers and libraries of Windows out. What a beginner finds in a tutorial has to be there.
func TestEverydayWindowsIsInTheKit(t *testing.T) {
	const code = `#include <winsock2.h>
#include <ws2tcpip.h>
#include <windows.h>
#include <commctrl.h>
#include <commdlg.h>
#include <conio.h>
#include <iphlpapi.h>
#include <mmsystem.h>
#include <shellapi.h>
#include <shlobj.h>
#include <stdio.h>
#include <tlhelp32.h>
#include <wininet.h>

static LRESULT CALLBACK answer(HWND w, UINT m, WPARAM a, LPARAM b) { return DefWindowProcA(w, m, a, b); }

int main(void) {
    WSADATA net;
    WNDCLASSA look = {.lpfnWndProc = answer, .lpszClassName = "lesson", .hbrBackground = CreateSolidBrush(RGB(1, 2, 3))};
    INITCOMMONCONTROLSEX controls = {sizeof controls, ICC_STANDARD_CLASSES};
    int ok = WSAStartup(MAKEWORD(2, 2), &net) == 0 && RegisterClassA(&look) && InitCommonControlsEx(&controls);
    HWND window = CreateWindowA("lesson", "A window", WS_OVERLAPPEDWINDOW, 0, 0, 200, 100, NULL, NULL, NULL, NULL);
    HWND button = CreateWindowA("BUTTON", "Press", WS_CHILD, 0, 0, 50, 20, window, NULL, NULL, NULL);
    printf("%d %d %d %d\n", ok, window && button, timeGetTime() > 0, _kbhit() >= 0);
    return PlaySoundA(NULL, NULL, 0) ? 0 : 1;
}
`
	b, err := Build(t.Context(), Program{Language: curriculum.C, Build: "make", Files: map[string]string{
		"main.c": code, "Makefile": "app: main.c\n\tgcc main.c -o app -lws2_32 -lgdi32 -lcomctl32 -lcomdlg32 -lwinmm -lole32 -lshell32 -liphlpapi -lwininet\n",
	}})
	if err != nil || !b.OK {
		t.Fatal(err, b)
	}
	defer b.Close()
	if out, err := b.Run(t.Context(), ""); err != nil || out.ExitCode != 0 || out.Stdout != "1 1 1 1\n" {
		t.Errorf("%+v, %v", out, err)
	}
}
