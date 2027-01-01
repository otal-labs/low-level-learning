# Decisions

What was chosen where there was a choice, and why.

1. **System compiler.** GCC from `/usr/bin`, not a pinned download: sanitizers need the C library's headers, which come with it.
   Change it in `internal/toolchain`.
2. **Two ways to Claude.** The Claude Code program with your own login is the main one and uses your plan. The API with a key,
   through Anthropic's Go SDK, is off until a key is saved. The Agent SDK exists only for TypeScript and Python, and starts the same program.
   A learner signing in to their own unmodified Claude Code is allowed by its terms, but the app must never offer a Claude login itself.
3. **The tutor reads code as text and takes no pictures of the screen.** The code, the messages and the terminal are in the app
   already.
4. **C17 and C++20,** because GCC 13, which Ubuntu 24.04 has, supports them well. No `std::print`, which needs GCC 14.
5. **New libraries:** Chroma, goldmark and creack/pty in Go, Monaco and xterm.js in the page. All are free and MIT.
   The components bring Radix, Lucide (icons, ISC), Sonner and react-resizable-panels, and the fonts are Inter and JetBrains Mono (OFL).
   Bun and Vite build the page and are not in the app. MyGo's own tooling needs them, so they stay build-only.
6. **Memories of the "project" category go into the tutor's prompt too,** in every request. They are labelled as
   background, so the tutor does not start talking about deadlines. Switch them off on the Memories page.
7. **Headphones or speakers is a setting,** since nothing in Go cancels echo. With speakers the microphone is closed while the tutor speaks.
8. **Claude answers with little effort in calls and medium effort in writing.** The first word of a spoken answer matters more than the last bit
   of care. Change it in `internal/tutor/claude/session.go`.
9. **The API key is a file only your account can read** (`anthropic-key.json`), as `gh` keeps its token. It is never given to the page.
10. **The system's `pactl` lists microphones and speakers,** because MyGo knows only the default ones. Without it there is just the system's choice.
11. **Updates** come from the releases on GitHub through MyGo's updater. Each reason of a failure has its own sentence. `--rehearsal` of the release script
    uploads nothing.
12. **The key that signs updates** is not in the repository. Without it
    installed apps cannot be updated any more. The same is true when `identifier` in `mygo.config.ts` changes after the first release.
13. **Panels that can be dragged come from react-resizable-panels,** which was in the app already (MIT). Its `Workspace` has what this needs: tabs that
    go to an edge or to other tabs, a preview, Escape, moving by keyboard, and content that is not made anew when it moves. Dockview does the same and
    would have been a second library for it. Where a panel goes that is closed, and which arrangement fits a window, is in `src/shell/arrangement.ts`.
14. **The database is `modernc.org/sqlite`,** (BSD-3) and not MyGo's own plugin. It makes a file in 11 ms, and a program with nothing
    else in it is 6.5 MB. It is plain Go, so `go test` and the small commands use it as they are. MyGo's plugin is a native library that came with no build for a
    program outside of `mygo build` ("Sqlitecore has no build for linux-amd64"), and it has an API of its own instead of `database/sql`.
15. **A conversation that is deleted goes from every copy too.** From the database, its copies, files put aside and
    `before-database/`. A damaged file that cannot be read is named, for the learner to delete.
16. **The tutor belongs to the conversation,** and can be changed in the middle of it. The settings show what was picked last, and there is no second default beside it, so the two cannot
    contradict each other. Another model of Claude Code starts its process again with the conversation.
17. **GCC's messages are read as text.** Its JSON ended with GCC 15, and GCC 16 refuses the option, so nothing compiled in Arch. SARIF is in every version from 13 on, but
    names the beginning of an expression and not the place of the mistake. Of 1,503 broken and right programs made from the lessons, the text gives the same messages with
    GCC 13 as the JSON did. Different are 12: places inside a macro of the system such as `assert`, which are more exact now, and two notes without a place, which are gone.
18. **Packages depend on all tools of the lessons,** also gdb and CMake, which only some need: a learner should not have to install something in the middle of a lesson.
    Perl is there for one program that the lesson about pipes starts, and Debian has it anyway.
    Git, curl, LLDB and perf stay out. The lessons that want them say how to get them.
19. **On Windows the lessons run in WSL 2,** in a small distribution that belongs to the app. The app itself is a Windows program. Tried on
    GitHub's `windows-latest` (Windows Server 2025, 2 processors and 4 GB for WSL 3.0.5), against the other way, llvm-mingw 20261215, a compiler the app
    would download.

    | | WSL 2, GCC 13 | llvm-mingw, Clang 23 |
    | --- | --- | --- |
    | Lessons that work, of 139 versions | 139 | 99 |
    | Programs that fail, of 822 | 0 | 89 |
    | Exercises whose own solution fails | 0 | 22 |
    | On the disk | 1.3 GB | 0.7 GB |
    | The learner has to install | WSL, as administrator, with a restart | nothing |

    **What fails with llvm-mingw.** It has no thread sanitizer, which 9 versions need. All 13 versions about the operating system fail: they use `fork`, sockets,
    `sigaction` or `mmap`. In 11 versions a mistake goes by without a word, 7 times because Windows has no leak sanitizer. `long` has 32 bits there, so right programs overflow
    in 5. Three more fail because Clang and its library are stricter than GCC, one of them
    with a false alarm. (One version counts twice.) The sentences that explain an error are also written for GCC's messages.

    **How it feels in WSL.** A small Linux program in the distribution stays running and does the work of `internal/toolchain`. The app talks to it through the
    standard input and output of one `wsl.exe`.

    | | |
    | --- | --- |
    | First start, the virtual machine with it | 2.8 s, with systemd 4.2 s |
    | The helper is ready, in a distribution that runs | 85 ms |
    | Build a small program in C, in C++ | 59 ms, 0.67 s |
    | Run a small program to its end | 11 ms |
    | A key and its echo | 4.5 ms |
    | Stop an endless program that had forked | 5 ms |
    | Memory of the virtual machine after that | 0.9 GB |

    The terminal, a new size, Ctrl+C, "the program waits for input" and the limit on output worked through it, with the code there is. ConPTY is not needed, since the terminal
    is in Linux. When the app was killed, its program was gone a second later. All tests of `internal/toolchain` pass with two at a time. With all at once the one that
    fills 1 GB of memory ran into its three seconds, and alone it takes one or two.

    **A distribution of its own,** not the learner's. `wsl --import` left theirs the default one and `wsl --unregister` took only ours away. Where there is none yet, ours
    becomes the default. An account without administrator rights could import it. It sees no drive of Windows and could start no program of Windows, so a mistake of the
    learner stays inside. It stops by itself within 16 seconds after its last program. A server in it answers the browser at `localhost`.

    **What is in it.** Ubuntu's base 24.04.5 (30 MB, pinned by its SHA-256) with `g++ make cmake` and systemd from Ubuntu's snapshot of one day, which pins every version. Setting
    it up took a minute on the runner. A finished file would take 6 seconds, but it has 151 MB that somebody has to host, with the duties of the GPL. systemd costs 20 MB and
    1.4 s, and the limits on processes and memory then work as on Linux, without new code.

    **Files stay inside** and go through the helper. 100 small files took 0.3 s inside, 0.5 s over `\\wsl.localhost` and 1.8 s on `/mnt/c`.

    **Since built and tried** in a Windows 11 Pro virtual machine, in the app's window: from the one line that installs the app over WSL and the restart to every lesson. On the disk it is 1.5 GB with the
    tools for the terminal. **Not tried:** Windows 10, and a computer that is not a virtual machine.
20. **The voice and the local tutor are not on Windows yet.** There the settings say so. Both need other builds of their programs, and there was no Windows with such a graphics card to try them on.
21. **On a Mac the compiler is Apple's,** from the command line tools of Xcode. It is what every Mac developer has, and GCC from Homebrew has no sanitizers on a processor of Apple's.
    The price is that memory which was never freed, and the order of locks, are not found there. The lessons say so where it matters, and a check says nothing about it.
22. **The app looks after a program's memory itself on a Mac,** every 50 ms, since the system refuses `ulimit -v` and AddressSanitizer has no limit there.
23. **`sample` says whether a program waits for somebody to type on a Mac.** The system tells nobody but a debugger in which call a program is, and this one comes with it.
    It takes about a second, so it is asked once each time a program has gone still.
