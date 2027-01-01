# Architecture

One Go program built with [MyGo](https://github.com/egoist/mygo), pinned at `v1.0.0-beta.20`. Its window shows a React
page in the system's webview. Go does everything that touches the computer: it compiles and runs programs, talks to the
tutor's model, records and plays sound, and saves. The page draws, and calls Go through `src/mygo.ts`, which
`mygo generate` writes from the bound services.

```
React page (src/)
   │  typed calls · channels (one answer, one run) · events (state that changes by itself)
internal/app            the services the page calls, and the learner's own files for each lesson; the only package that knows all the others
   ├── curriculum       stages and lessons, built into the program
   ├── internal/progress   the C and C++ ticks
   ├── internal/render     Markdown to finished blocks, code to colours
   ├── internal/toolchain  compile, run in a terminal, check an exercise
   ├── internal/live       help while code is written, from clangd
   ├── internal/distro     on Windows: a small Linux system of the app's own, in which those two do their work
   ├── internal/chat       conversations, saved
   ├── internal/tutor      what the tutor is told, and the Provider interface
   │      ├── internal/tutor/local    llama-server
   │      ├── internal/tutor/claude   the Claude Code program
   │      └── internal/tutor/anthropic   Anthropic's API with a key
   ├── internal/memories   standing instructions, put into every request to a model
   ├── internal/voice      a spoken conversation: hear, answer, speak
   ├── internal/settings   what the learner chose
   ├── internal/work       the learner's code for each lesson, and its versions
   ├── internal/stats      the days, the time and the checks
   ├── internal/again      the questions that come back
   ├── internal/history    what a version is, and internal/diff which lines changed
   ├── internal/store      the one file all of these keep their things in
   ├── internal/updates    new versions from the releases on GitHub
   └── internal/tools      pinned downloads (tools.json), internal/proc the programs beside the app
```

Packages under `internal/` do not import `internal/app`, and each other only so: everything may use `internal/file`, `internal/store`,
`internal/secret`, `internal/proc` and `internal/tools`, `internal/live` uses `internal/toolchain`, `internal/distro` both of them, `internal/tutor` and its providers the messages of `internal/chat`, `internal/tutor` the memories, and the providers import it for its
interface. `internal/voice` gets the tutor as a function. `main.go` binds the services and opens the window, nothing else.

## Rules

- **Local by default.** Speech, code and progress stay on the computer. One thing can leave it: with Claude picked as
  the tutor, what the tutor is shown goes to Anthropic, through the learner's own Claude Code login or their own API key. The page always says
  which tutor is on. Sound never leaves; Claude gets the words.
- **What depends on the system is in files of its own,** `system_linux.go`, `system_darwin.go` and `system_windows.go` (or the same endings on another
  name), with the same few functions in each. `system_unix.go` is for what Linux and macOS share. Everything else has to compile on all three:
  `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...` say so. A program in `tools.json` names its system in `for`, and a part without one for this computer is not offered.
- **No Python,** neither at run time nor in the build.
- **Tools and models are pinned** by URL and SHA-256 in `tools.json` and never looked up on `PATH`. Two programs belong to
  the learner and are not ours to ship: the compiler, used from `/usr/bin`, and Claude Code, whose path is a setting.
- **No cgo.**
- **The model never does what code can decide.** Whether a program is right is decided by running the checks, and ticks
  come from checks. The tutor explains.

## Lessons

Each stage is a folder with a `stage.json`: its title, its summary and the order of its lessons. A lesson is a folder in it:

```
curriculum/03-memory/pointers/
  lesson.json            {"title", "summary", "minutes"}
  c/                     the C version; the folder being there is what says the lesson has one
    lesson.md            the text
    exercise.json        the task, its checks, hints and quiz
    starter/main.c       what the learner begins with, any number of files
    solution/main.c      passes every check
  cpp/                   the C++ version, the same shape
```

**Every program in a lesson is compiled and run by a test.** The word after the language in a code fence says what must
happen, so a lesson cannot claim something the compiler does not do:

| Fence | Meaning |
| --- | --- |
| ` ```c run ` | builds without a warning, runs, exits 0. If the next fence is ` ```output `, it prints exactly that. A ` ```input ` fence between them is its stdin |
| ` ```c fails ` | does not compile |
| ` ```c crash ` | builds, and a sanitizer or an assertion stops it |
| ` ```c ` | a fragment, only shown |

C++ is the same with `cpp`. The page puts a Run button on `run`, `fails` and `crash`. What is different on a Mac is said there and only there, see [MAC.md](MAC.md).

`exercise.json`:

```json
{
  "title": "Swap two numbers",
  "task": "Markdown: what to write, and what it must print.",
  "build": "",
  "checks": [{ "name": "swaps", "stdin": "3 4\n", "args": [], "stdout": "4 3\n" }],
  "hints": ["First hint.", "Second, more direct."],
  "quiz": [{ "question": "…", "options": ["…", "…"], "answer": 0, "why": "…" }]
}
```

`build` is empty to compile every source file, or `make` or `cmake`; both have to make a program called `app`. The test
also proves that the starter does not pass already.

## Progress

`internal/progress` keeps a tick for each language of a lesson, with the time it was set. The page gets them as

```json
{ "pointers": { "c": { "done": true, "completedAt": "2027-01-02T10:00:00Z" }, "cpp": { "done": false, "completedAt": null } } }
```

- The two ticks are independent. Passing every check of a version ticks it. The learner can also tick and untick by hand.
- A lesson is done when every language it offers is ticked. A stage counts C and C++ separately, over the lessons that
  offer that language.
- It is saved by Go and not in the page's `localStorage`: the development app and the installed one have different origins.

C systems lessons are only in C, and the C++ bridge and modern C++ only in C++. One tick finishes such a lesson.

## Running programs

`internal/toolchain` writes the files to a new folder under `/tmp`, compiles with
`-Wall -Wextra -g -fsanitize=address,undefined`, C17 or C++20, and removes the folder afterwards. Variables without a first
value are filled with a pattern (`-ftrivial-auto-var-init`), so that a forgotten one is wrong every time and not only sometimes. Compiler messages are
read from GCC's text (`messages`), so the editor can mark the line. An error inside a header of the C++ library is moved to the learner's line that
led there, and one inside a macro to where the macro is used. The folder's name has the app's process in it: what an app that was killed left
in `/tmp` or running is cleared at the next start.

- **Run** gives the program a real terminal (a pseudo-terminal, shown by xterm.js), so it can ask for input.
  It may run as long as the learner wants, and is stopped after 1 MB of output. What a sanitizer, an assertion or an uncaught
  exception prints at the end is read into the same diagnostics as the compiler's.
- **In plain words.** `internal/toolchain/plain.go` turns the messages that beginners meet most into one sentence, and moves the mark to
  where the mistake is when GCC noticed it later, also into a header. `linking.go` does it for the linker, make and cmake, and looks into the
  learner's files for what was not found. `report.go` does it for what stops a running program, with the same words in Run and in a check.
  It says nothing when the meaning is not sure. The compiler's own words stay below it.
  When the program waits in a read from its terminal, which `/proc` shows, the page is told once and says that it reads.
- **The cause before the crash.** Where the compiler had warned about what then crashed, `cause.go` says the warning first and the crash second, and only
  where the two surely belong together. `At` is the message that a sentence is about, and the page links to it: the linker's sentences have none.
  In a lesson of the first stage the sentences about crashes do without pointers and the stack.
- **Check** runs it once per check, with its input from a pipe, and compares stdout. That is a terminal too, as in a run, since what goes into a pipe is
  kept back and lost in a crash. Trailing spaces and line ends do not matter. The first check that runs
  into the time limit is the last one.

Learners write programs that never end, so a run has limits: ten seconds for a check, an amount of output, file size,
memory and 256 processes. The last two belong to a control group of the program's own (`systemd-run --scope`), so what else the learner
runs does not count. Without systemd it is `ulimit -u`, or `-p` where `sh` is dash, which counts everything of the user and so leaves much more room. The compiler has limits of memory and file size too. At the end the whole process group is killed, and every process that
left it but still has the folder in its environment, such as a daemon. This guards against accidents. It is no sandbox: the learner's
program can do what the learner can.

This is how it is on Linux. [MAC.md](MAC.md) says what does the same on macOS.

Programs without a sanitizer (a lesson's own Makefile) get their memory limit from `ulimit` instead of AddressSanitizer.

ThreadSanitizer cannot be used together with AddressSanitizer. A lesson about threads says `"sanitizer": "thread"`.

## Windows

Windows has no GCC, no `fork` and no leak sanitizer, so the app has a Linux system of its own there, a distribution for WSL 2 with the app's name. Nothing in the
lessons knows of it. Why it is so is in [DECISIONS.md](DECISIONS.md), number 19.

```
LowLevelLearning.exe ── wsl.exe ──▶ /opt/lessons/helper (cmd/helper, in the app's distribution)
  internal/distro: Machine    one JSON object in a line    internal/distro: Serve
                                                             ├── internal/toolchain
                                                             └── internal/live and the download of clangd
```

- **The seam** is `toolchain.Elsewhere`. When it is set, `Build` asks the helper, and the `Built` that comes back has `Away`, which does what `Run`, `Check` and
  `RunInTerminal` do. It is nil on every other system. Live help has the same five methods in `live.Help` and in `distro.Machine`.
- **The helper** is a program for Linux inside of the app (`scripts/helper.ts` builds it at the end of `bun run build:web`). The app puts it into the distribution when its
  SHA-256 is another one than the last time. It ends when its input does, so nothing runs on when the app is gone.
- **The setup** is `setup_windows.go`. It reads from the registry what is there, since the `wsl.exe` of a Windows without WSL waits for a key. The steps: Windows installs WSL
  (`wsl --install --no-distribution`, as administrator, in a hidden console, without which it refuses), a restart, `wsl --import` of Ubuntu's base system, and `setup.sh` in it, which installs
  the tools of one pinned day. `notes.json` beside the disk remembers that it was finished and whether to go on after the restart. What `wsl.exe` says is told apart by its error codes, which are the
  same in every language. What happened is in `logs/linux.log`.
- **In the distribution** the learner has `sudo` without a password and the tools the lessons name. It sees no drive of Windows and starts no program there. `System.Terminal` opens
  a terminal in it, in the settings and in lessons that say `sudo apt install`.
- **Programs beside the app** start with `proc.Begin`, which puts them into a job that Windows ends with the app, and `proc.Quiet`, without which each would open a console window.
- **Uninstalling** (`scripts/installer.nsh`) removes the distribution, and asks about the learner's work. An update replaces only the app's files.
- **Trying it:** `GOOS=windows go test -c ./curriculum` makes a program that runs every lesson through the app's own distribution, on a Windows where the app has set it up. Tests of the
  conversation with the helper run on Linux.

## Live help

`internal/live` runs clangd 23.1.0 beside the app and asks it about code that is being written: what Run would find wrong, what the name under the
pointer is, what a function takes, and with Ctrl+Space which names exist there. It is a download, offered in the settings and once below a build that failed (`src/editor/offer.tsx`). Without it, and
when it fails, the editor is what it was before, and nobody is told.

- **It says no more than Run.** clangd reads the code with the flags of `internal/toolchain` and the headers of the system's GCC. Of its warnings only
  those count that GCC has too (`shared` in `internal/toolchain/clang.go`). A test reads the solution of every lesson and wants no mark at all.
  That something is not used is left to Run, since every variable is that when it was just made. Of several mistakes that come from one, only the one is
  marked (`follows` in `internal/live/answers.go`).
- **In the same words.** `clang.go` turns a message of clang into GCC's, and `plain.go` has the sentence. Without one it is clang's own message.
- **It does not flash.** The page (`src/editor/live.ts`) asks 0.6 s after the last key. What is wrong in or below the line that is being written waits until
  the cursor is below it, or for two seconds. Nothing is marked before the first key. What Run or Check marked in a line counts more.
- **It does not write the exercise.** Only names, no keywords and no lines, and only when asked for. No fixes. A name says how it is declared and not how
  large it is or what it holds, which the lessons ask for.
- **A call answers, no event.** `Live.Mistakes` returns when clangd is done with exactly the draft it was given, and a draft that is older than the last
  one is refused. An event would have needed the same number to tell old answers from new ones.
- **The files** of one lesson are in a folder of their own under `/tmp`, as for a run. What is wrong in a header is taken from the files that include it.
  With `make` and `cmake` the flags are read from the learner's `Makefile` or `CMakeLists.txt` and nothing is run, so a target without its library is
  noticed by Run only. The linker's mistakes are too.
- **The process** starts with the first code that is opened, gets 4 GB of addresses at most, and ends after ten minutes without a question. After five
  crashes it stays off until the app is started again. One that hangs is ended after ten seconds of silence, or two in which it does not read, and the next
  question starts another.
- **Done is asked twice.** clangd says that it is idle when it has read a changed `#include`, a moment before it looks at the code again with that. So
  `wait` then asks it something else about the file, which it answers after that look.

Measured on a computer with 24 threads while somebody types nine letters a second: a mark appears 0.62 to 0.72 s after the last key, 2.0 s in the line itself. In C
it takes 47 MB and 1 to 2 % of one processor, in C++ 140 to 190 MB and 10 to 20 %. In the page it is 135 KB more of Monaco.
`LIVE_TOOLS=<folder>` lets the tests of `internal/live` use a clangd from another folder than the app's. Without one they are skipped.

## Tutor

```go
type Provider interface {
	// Answer calls show with the whole reply so far each time it changed, and returns when it is complete.
	Answer(ctx context.Context, r Request, show func(answer string)) error
}
```

`Request` has the instructions, the conversation, what belongs to the last question only, whether it is a call, and the model. All providers get the same request, so
switching in the middle of a conversation works.

**Each conversation has its own tutor,** model and effort (`threads.provider`, `model` and `effort`; an empty effort is medium, and a call always asks for low: `tutor.Request.Thinks`. The local tutor has `off` and `on` instead, where empty is on and a call is always off. `ProviderID.Has` says which effort belongs to whom, and `Choice.Fitting` drops one that does not), from its first question on. It is picked at the message box
(`src/chat/picker.tsx`, with the plain functions in `src/chat/switching.ts`; the stars are kept in the page's own storage). The settings keep what new conversations begin with, which is also what was picked last. A pick
counts from the next question on, and an answer that is on its way goes on. `Tutor.Send`, `Tutor.Retry` and `Voice.Start` are told who stood at the message box, and nobody else gets
the question, whatever is picked while it is on its way. `asksIn` in `src/chat/threads.ts` says which conversation a question goes to, and the line below the message box speaks of that one. A question is kept with who got it (`Message.Provider`), and the line in the conversation is worked out
from that. Nothing of a switch is stored, so one that was taken back leaves no trace.

**Handing a conversation over** (`tutor.Handover`): a short one goes whole. Of a long one go what was said last on both sides, the first question, and then
as many others as fit, the newest first, each whole or not at all. Notes say how many are missing where, and which answer was broken off. The new question is
never shortened. Another effort goes to the process that runs (`session.think`), which keeps what it has read, so that a call begins and ends without a new one. A Claude Code process that comes back to a conversation gets only what it missed (`session.missed`). Another model of Claude Code is another process, and gets the
conversation anew. The local model leaves the graphics card when the learner picks another tutor, after the last answer that needs it, and when nobody asked it for ten minutes while new
conversations begin with another one.

- **Local** runs llama-server with Qwen4 35B-A3B, 4-bit, and calls its chat completions endpoint. It needs an NVIDIA card with 26 GB free, and takes 25.
  A setting can point at a server that runs already, here or elsewhere: a llama-server, or one that answers like it. It is asked what it has
  (`internal/tutor/local/served.go`): its model's name, which the answers are kept under, whether that is loaded, how much it reads (at most 65,536 tokens are used,
  since reading more takes long), and the levels of thinking that its template takes (`reasoning_effort not in (...)`). What it does not say is as for a plain llama-server.
  Its own errors are shown in its words.
  It thinks before it answers, which takes about three seconds and makes it right more often: 92 of 116 answers of `tutorcheck` instead of 383 of 609. The thinking is dropped as
  it comes. It has 3,000 tokens (`reasoning_budget_tokens`), then the server has the model answer, and the window has that much less room for the conversation. An answer
  that is all thinking, as from a server that knows no such limit, is asked for once more without it.
- **Claude** runs `claude -p` with stream-json in both directions, no tools, no settings and no saved session, one process
  per conversation. The Agent SDKs are for TypeScript and Python and start this same program, so Go starts it directly.
  It signs itself in. The app never reads a credential. When the connection breaks in the middle, the program asks again and the answer
  begins anew, which is why a provider gives the whole reply so far. It tries four times, and after 45 seconds without a word it is ended.
- **Anthropic's API** through its Go SDK, with a key the learner enters. Off until there is one, and billed to it.

**What the tutor sees.** The learner's code, the last compiler messages, the end of the terminal and the lesson text go
with each question as a marked block, and a line above the message box says so. The learner can turn it off. Here the text itself is
at hand, so there is no picture of the screen to misread, and the model does not decide by itself whether to look.

**What it answers with.** Markdown. Fenced blocks with the languages `quiz` and `memory` hold JSON that the page draws as a
card: a question to answer, or boxes and arrows of memory. A block that does not parse is shown as code.

**How it teaches.** One step at a time, a question back, no finished solution for an exercise. The instructions are in
`internal/tutor` and are the same for all providers. The local model loses sight of some of them, so its provider repeats those behind each question
(`reminder` in `internal/tutor/local`). A change there is tried with `tutorcheck -local` and in a conversation of several turns: single questions do not show a tutor
that comes back to the same mistake in every answer.

## Memories

Standing instructions the learner writes: "I know Python", "explain with drawings". `internal/memories` keeps them in
`internal/store`, each with a title, a text, a switch and a category:

- **tutor**: how the learner wants to be taught.
- **design**: how it looks and behaves.
- **project**: how the app and its course are built. The page folds these two away. They came from the people who made it, and a learner can delete them.

Every request to a model carries the switched-on ones of all categories. There is one place that builds the
instructions, `tutor.Instructions`, and it takes the memories as an argument, so no request can leave them out. The first start
writes the first list. After that it is the learner's: a deleted memory does not come back by itself, only out of its history.

## Voice

The microphone's sound is cut into sentences by the voice detection of MyGo's `audiocapture`. Freya STT Nano writes them down, also
while somebody still talks, the provider answers, and Kokoro speaks the answer sentence by sentence. Kokoro uses the graphics inside the
processor where there are any, which takes a third of the time, and else the processor itself. A graphics card is left to the local
tutor, and voice works with Claude on a computer without one. Both models stay loaded for ten minutes after a call.

A call belongs to a conversation and is no place of its own. Everything said is a message in it. A message typed there during a call goes
through the same `Tutor.Send`, and its answer is also spoken.

**One answer, two parts.** During a call the model says a few sentences first. When there is something to see, it writes a line with only
`<chat>` and puts the code or the card below it. `tutor.Split` takes the two apart while the answer arrives. Code begins the second part
even without the mark, so it is never read out. `<quiet>` is an answer to words that want none. The local model at times
announces something for the chat and stops, or is silent when it was asked something, so its provider then asks once more.

**Talking over it.** What the learner says stops the answer, a nod or a cough does not. Only what was heard of the answer is kept, and the model
is told where it was stopped. An answer that was stopped before its first word is dropped, and the next one answers everything
said until then. That is why an answer can be made at once, without waiting whether more comes.

**The tutor must not hear itself.** There is no echo cancellation in MyGo or in Go, so it is a setting:

- *Headphones*: the microphone is always open, and talking over the tutor works.
- *Speakers*: the microphone is closed while the tutor speaks and 300 ms after. The hush button stops it.

For somebody who has speakers and forgot the setting, words that are mostly the sentence being spoken are taken for an echo.

## What is kept

One SQLite file, `data.db` in the app's folder (`~/.config/<app name>` on Linux). `internal/store` opens, checks, changes and copies it. Each
package writes the queries for its own things, and `Store.Write` is the only way to change something: one connection, one transaction.
Not in it are the secrets (files of their own, see Updates), `proven.json`, which only saves time, and how the window was arranged.

- **Safe:** a write-ahead log that is on the disk before a save returns. A crash loses at most the last moment of typing.
- **Changes of the file** are numbered in `internal/store/migrations`, and `PRAGMA user_version` says how many it had. Never edit one that was
  released: add the next. Before they run, the file is copied to `data.version-<number>.db`. A file of a newer app is left alone, and the app
  says so and ends. Only when the updater went back because the newer version never came up, that copy takes the file's place.
- **Damaged:** the file is checked at every start. A damaged one is renamed, and `data.copy.db` takes its place, which is made at every start and
  every hour. The page says so once. Nothing is deleted. A file that is empty while there is a copy counts as damaged: SQLite would take it for a new one.
- **Private:** the folder is for its owner only (0700), and so are the database and its copies (0600). What is deleted is overwritten in the file
  (`secure_delete`), and gone from `data.copy.db` within the hour. Copies from before a change of the file and `before-database/` keep what was in them,
  but for a conversation: deleting one deletes it in all of them at once (`DeleteInCopies`, `forgetOlder`). A damaged copy that cannot be read is named.
- **The files of before:** up to the first version with the database everything was JSON. `internal/app/older.go` takes it over in one
  transaction, reads it back and compares. Once the window is there, the files move to `before-database/`. Until then the version before would
  still find them.

## Histories

Every version of the learner's code and of a memory is kept, and one dialog (`src/history/`) shows both: what happened when, the lines that came and
went, and a button that brings a version back. Bringing back and starting over make a new version, so nothing is lost by them.

- **Code** becomes a version when it is run or checked, when the learner starts over, when it was left alone for two minutes and then changed, and every ten minutes of writing
  (`work.Save`). The same text twice is one version, which then says the most that was done with it. The code the exercise began with is none. What is in the
  editor and no version yet stands at the top with the ID 0. A file that an exercise got in an update is added to the learner's own when the lesson opens
  and when a version comes back (`complete`).
- **Thinning:** of versions older than four weeks that nothing was done with, the last of each day stays. One that was run, checked or passed stays for ever.
- **Memories** have a version for each save that changed something, and what they were before the first one. The deleted ones are at the end of the list.
- `internal/diff` compares lines in Go, and finds for each line that went the one it became (`Line.Across`) and the signs that changed in it. Both texts are
  coloured whole, and the page only folds what stayed and puts the two beside each other.
- A version opens with a sentence about what changed (`history.Says`). It names a change only where the lines leave no doubt, such as a renamed variable or a
  sign that was added. Otherwise it counts lines.

With 200 versions for every lesson in both languages (27,800) and 300 conversations the file has 32 MB, the app's store opens in 30 ms, and a history
in 10 to 20 ms. With 200 versions of a file of 400 lines the list takes 0.1 s, nearly all of it for counting lines, and one version 30 ms.

## Statistics

"Your progress over time" on Home (`src/stats/`) says one thing first (`says.ts`, the kinds are in DESIGN.md), and shows the days, what was finished in each week in C and in C++, and what took longest. `internal/stats` puts it
together when it is opened, from what has a date anyway (ticks, questions, those of deleted conversations too, and what was answered in Look again) and from two things that are counted for it: every check, and the time.
The page says every 15 seconds that somebody is at a lesson: it is open, the window has the focus, and something was touched in the last two minutes or
there is a call. So the time is rough. Days are those of the learner's time zone, and what a wrong clock dated before December 2026 or after tomorrow is left out. There are no streaks and no points, and a day without learning is only empty.

## Look again

Home has a line when questions of finished lessons are due, at most ten on a day. `internal/again` decides which, and `src/again/` asks them. They are
the quiz questions of the lessons, and nothing is made up for it.

- **When:** two days after the lesson was finished. Then 2, 7, 21 and 60 days after the first, second, third and every further right answer in a row. A wrong
  one comes on the next day and begins at 2 again. Days are those of the calendar where the learner is.
- **Which:** first what went wrong the last time, since the page promised it for that day, then what waited longest, with the lessons mixed. What does not fit
  waits and is not mentioned. So lessons that were finished long ago come back little by little.
- **The table `again`** has every answer, and the schedule is worked out from it. A question is its lesson and a hash of its text, drawing, options and answer. One that an
  update changed is new, and the answers to the old one are ignored. `keyOf` must never give another hash. The language is not part of it: 66 questions are the same in C
  and C++, and nobody is asked the same twice.
- An answer is saved when it is given. "Not now" is kept for the day, and a switch in the settings takes the line away.
- The options begin with another one each time. The tutor hears what went wrong only with a question that is asked from that page.

## Downloads

`internal/tools/tools.json` pins three parts, by URL and SHA-256: speech (306 MB), the local tutor (37 GB) and live help (118 MB, 225 MB unpacked). Nothing is downloaded
before the learner asks. Files are used from the app's own folder `~/.local/share/<app name>` (or in `XDG_DATA_HOME`), or from the folder in the settings. Each is checked against its SHA-256 once, and `proven.json` remembers size and date. A download that loses its connection goes
on where it was. One that is cancelled, or cut by the end of the app, begins again with the file it was at. The local tutor starts by itself once its files are here.
macOS has builds of all three, the local tutor only for processors of Apple's. `FETCH_TOOLS=<folder> go test ./internal/tools` downloads and checks speech and live help for the computer it runs on.

## Updates

`internal/updates` looks for a release at the start and every six hours, and MyGo's updater downloads it, checks its signature and puts it in
place. The running app stays the old one until the learner presses Restart, which is refused during a call, an answer, a program or a download,
or until the app is started the next time. A version that dies at its start makes room for the one before, and the page says so once. An update
replaces the app's own folder, `~/.local/<app>.app`, and never touches the learner's files. Development builds do not update.

A copy from a package is in `/opt`, where it cannot replace itself. It asks GitHub for the newest release too (`internal/updates/byhand.go`), and the page says that
there is one, with a link to it (`by_hand`).

- **One place for the repository's name:** `updates.github` in `mygo.config.ts`. MyGo's updater and the release script read it there.
- **Secrets** are files of `internal/secret`: the key for Anthropic's API. It goes in and never back to the page.
- **Releases** are made with `bun run release <version>`, see `scripts/release.ts`. Each system is an entry in its `systems`: the files that a release
  has to have for it, what is made beside `mygo build`, and how it is tried. Linux has the archive with `install.sh`, a `.deb`, an `.rpm` and a package for Arch,
  Windows an installer with `install.ps1`, and the Mac a disk image and an archive, which are built on one, see [MAC.md](MAC.md).
- **What the packages need** is `linux.depends` in `mygo.config.ts`, which `install.sh` asks for too. What only the voice needs is recommended in
  `internal/app/mygo-plugin.json`, where MyGo looks for that.
- **A rehearsal** of an update on this computer: build two versions in a copy of the folder with another `name`, `identifier` and key, and with
  `updates: { publicKey, url: "http://127.0.0.1:<port>/" }`, and serve the files of the newer one there.

## Page

`src/` has one folder per part: `shell/`, `lesson/`, `editor/`, `chat/`, `call/`, `progress/`, `settings/`. The conversation is the
main pane. A lesson brings its panels: lesson, code, terminal, checks and chat. `src/shell/arrangement.ts` is the tree they stand in, as plain
functions with tests, `layout.ts` the one in use and what is closed, and `dock.tsx` shows it. Go is the source of truth: the page
keeps only what is being typed, and in `localStorage` how the window was arranged. What outlives a component, such as an answer that
goes on while another conversation is open, is in the small stores of `editor/work.ts`, `chat/threads.ts` and `call/call.ts`.

- **What a part of the page keeps** (a picked answer, an opened hint, the output of an example) goes through `useKept` in `lib/kept.tsx`. Plain
  `useState` is gone with the component, and a tab, a narrower window or another lesson takes the component away.
- **What is saved** goes through `inOrder` in `lib/store.ts`. Every call runs in its own goroutine, so of two the older could be saved last.
- **Where the keys go** when a menu, a dialog or a moved tab took them away is in `shell/focus.ts`: back to what somebody was writing.
- **What comes next** is decided by `whatNext` in `lib/next.ts` and nowhere else.
- **The texts in the editor** outlive it, one for each file that was opened, and with them undo and the place of the cursor.
- **What takes long to make waits.** The editor is made when somebody looks at the code of a lesson (`shell/seen.tsx`), a terminal takes its new size when a
  handle stops (`lib/settled.ts`), and a conversation begins with its last question and brings the messages before it in groups (`chat/earlier.ts`).

**Without Go.** `bun run dev:web` and `http://localhost:5173/?fake=full` show the page in a browser with made-up services. `long`,
`empty` and `error` are the other three. They are in `src/fake/` and not in the built app. `go run src/fake/generate.go` writes their
texts with the real renderer.

**Go renders the text.** `internal/render` parses Markdown with goldmark and colours code with Chroma, and gives the page a list of
blocks: finished HTML, a program with its Run button, a card, what a compiler says, a drawing made of letters, or what stands below "Remember".
The last three are told apart by what is in a fence without a language and by the heading. Titles, questions and hints are lines of HTML from
`render.Inline`, so code between backquotes looks the same everywhere. An answer that is still arriving is rendered again with each
piece and only the blocks that changed are sent, so its code is never drawn without colours. Raw HTML in Markdown is left out,
since a model wrote some of it. `internal/render` also has the grammar of C and C++, which the
editor gets from there, so that a program looks the same where it is read and where it is written.

**Every colour is a variable.** `src/theme` makes them from the few colours of a theme, and code, editor, terminal and drawings read
them there. The corners and the frame of a theme go the same way, as `--corner`, `--pill` and `--frame`: write `rounded-(--pill)` for a button, and no fixed radius. For a state use `hover:bg-accent` and the utility `chosen`, never a fixed share of a colour: those are washes that `states` in `colours.ts` works out for every ground. The learner's own themes are kept like the settings.

Components are shadcn/ui on Tailwind and Radix, copied into `src/components/ui`. Monaco (editor) and xterm.js (terminal) are
bundled. Bun and Vite build the page. Nothing of them is in the
app: the built program is one Go binary with the page's files inside.

**What others made.** `scripts/notices.ts` ends `bun run build:web`. It writes the licences of all that is built in to `THIRD-PARTY-NOTICES.txt` among the page's files, where the settings
read it, and fails when one is missing. See [LICENSING.md](LICENSING.md).

## Checks

`bun run check` runs the typechecker, the tests of the page, `go vet` and all Go tests, which include compiling and running every program of every lesson.
A version of a lesson that passed is not compiled again until it, the compiler or `internal/toolchain` changes. `LESSONS=fresh` does all of them.

`go run ./cmd/tutorcheck -runs 3` (with `-local <address>` the local one behind a llama-server) asks the real tutor 29 questions that went wrong before or could, three times each, on the learner's own
Claude plan (about 105 requests, one minute). Run it before and after a change of `internal/tutor/instructions.go`. `cases.go` has the
questions, `rules.go` what code decides, and `judge.go` the rubric for a model that decides the rest.
