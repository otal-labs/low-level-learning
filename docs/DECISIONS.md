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
19. **On Windows the app brings its own compiler.** Version 0.1.8 ran the lessons in WSL 2, where all of them worked at once. But it asked for an administrator, a restart and ten minutes, it did
    not work with the older WSL that is a part of Windows 10, and a beginner should not have to know what WSL is.

    With clang from llvm-mingw alone, 104 of 139 lesson versions worked. What was missing, and what does it now:

    | | |
    | --- | --- |
    | No look for memory that was never freed | `windows/start.c` |
    | What `printf`, `scanf` and the like do with wrong addresses goes unseen | `windows/start.c` |
    | No ThreadSanitizer, which 9 versions need | `windows/race.c` |
    | No `fork`, `sigaction`, `mmap` or sockets that are files, which 14 need | the same clang builds these programs for Cygwin |
    | `long` has 32 bits | the lessons say `long long` where it matters |

    Now all 139 work. Tried on Windows 10 (19045) in a virtual machine.

    **The price:** the installer has about 75 MB instead of 15, and the app takes about 350 MB, 127 of them two files of clang. Of the headers and libraries of Windows only the everyday ones are in it (`scripts/kit.ts`). Programs for Cygwin have no sanitizer. A new version of the compiler can break `race.c`, and the lessons about threads say so.
    **Left out:** GCC, since there is none for Windows with sanitizers, and a small virtual machine inside the app, where compiling would have taken many times as long.
20. **The voice and the local tutor are not on Windows yet.** There the settings say so. Both need other builds of their programs, and there was no Windows with such a graphics card to try them on.
21. **On a Mac the compiler is Apple's,** from the command line tools of Xcode. It is what every Mac developer has, and GCC from Homebrew has no sanitizers on a processor of Apple's.
    The price is that memory which was never freed, and the order of locks, are not found there. The lessons say so where it matters, and a check says nothing about it.
22. **The app looks after a program's memory itself on a Mac,** every 50 ms, since the system refuses `ulimit -v` and AddressSanitizer has no limit there.
23. **`sample` says whether a program waits for somebody to type on a Mac.** The system tells nobody but a debugger in which call a program is, and this one comes with it.
    It takes about a second, so it is asked once each time a program has gone still.
