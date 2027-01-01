# On a Mac

macOS 14 or newer, with a processor of Apple's or of Intel's.

## Opening it the first time

The app is not notarized: Apple has not looked at it, so macOS refuses to open a copy that came from the internet.

1. Move the app to Applications and open it. macOS says that it could not check it. Press **Done**, and not "Move to Trash".
2. Open **System Settings, Privacy & Security** and scroll down to Security. Press **Open Anyway** beside the app's name, and confirm.
   On macOS 14, a right click on the app and **Open** does it too.

It is asked once for each copy. In the Terminal, `xattr -dr com.apple.quarantine /Applications/LowLevelLearning.app` has the same effect.

## The compiler

It is Apple's clang, from the command line tools: `xcode-select --install`, and yes in the window that opens. The app says so when they are missing.
The lesson on CMake needs `brew install cmake` or the one from cmake.org.

## What is different

| | Linux | Mac |
| --- | --- | --- |
| Compiler | GCC | clang, whose text goes through the same `messages`, with other flags (`asText`) |
| Plain sentences | for GCC's words | `gccWords` turns clang's into them. Where that is not sure, only the compiler's own message is shown |
| A warning that had told of a crash | is shown in place of the crash | the crash is explained by itself |
| Memory that was never freed | LeakSanitizer stops the program | Apple's compiler has none, so nothing is said, and a check passes |
| `new[]` with `delete`, `new` with `free` | AddressSanitizer stops the program | the compiler warns, where it sees both. The sanitizer could look for it, but then blames Apple's own library for every exception that is caught |
| Two threads | ThreadSanitizer finds unordered access, the order of locks, and memory that was freed | unordered access only |
| A class without a virtual destructor, deleted through its base | AddressSanitizer stops the program | the compiler warns |
| A variable without a value | `-16843010` | `-1431655766` |
| Checks of the C++ library | `_GLIBCXX_ASSERTIONS` | `_LIBCPP_HARDENING_MODE_DEBUG`, with the reason in a sentence. Xcode 16.0 to 16.2 stop the program without one, and older ones leave it to AddressSanitizer |
| Memory | limits of AddressSanitizer, `ulimit -v` and a control group | `guard` looks every 50 ms and ends a program with more than 1 GB |
| Processes | a control group | `ulimit -u` and `guard` |
| Waiting for somebody to type | `/proc/<pid>/syscall` | `sample`, which takes a picture of the calls once the program has been still |
| What a program left behind | found through `/proc` | found through `libproc` and `sysctl`, by folder and environment |
| Programs beside the app, when it crashes | the kernel ends them | a shell beside each looks every two seconds whether the app is there |
| Local tutor | NVIDIA card with 26 GB free | a processor of Apple's and 36 GB of memory, of which 26 have to be free |
| Microphone and speaker | can be picked | always the system's choice |

On a processor of Apple's, a division by zero stops a program only where a sanitizer looks. In the app that is everywhere but in programs with their own Makefile
or CMake file.

## In the lessons

A line `<!-- mac: … -->` in a `lesson.md` is a note for a Mac only, and ```` ```c crash mac=run ```` says that a program ends differently there.
`curriculum/mac.go` does that. The messages and addresses shown in the lessons are GCC's on Linux.

## A release

`codesign` and disk images need macOS, and an app that only the Go linker signed opens on no other Mac. So `bun run release`, which runs on Linux, starts
`.github/workflows/macos.yml` with the version. A Mac of GitHub's builds the app for both processors, signs it ad hoc, starts it once and keeps the disk image and the archive.
The script fetches them and signs the archive for updates itself: the key for updates never leaves the computer of whoever makes the release.

Without a certificate of Apple's the disk image opens only as described above. `install.sh` has no such trouble, since only browsers mark what they download. An app that is signed
ad hoc is a new one to macOS after every update, so it asks for the microphone again. Updates for the Mac are always the whole app, where the other systems often get only what changed.

## Trying it without a Mac

`gh workflow run macos.yml --ref <branch>` runs the Go tests with every lesson, builds the app, starts it and keeps a picture, on a runner of GitHub's.
