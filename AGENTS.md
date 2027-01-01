# Working on this app

Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) first. For a lesson, read [docs/LESSONS.md](docs/LESSONS.md) and
[docs/LICENSING.md](docs/LICENSING.md) too, and for the page [DESIGN.md](DESIGN.md). Why things are as they are is in
[docs/DECISIONS.md](docs/DECISIONS.md).

## The course

1. C and C++ only.
2. Lesson text and examples are written from scratch. Never copy CS50 or learncpp.com text: concepts only.
3. Each lesson has a tick for C and one for C++, and is done when both are ticked. A lesson in one language is done with that one.
4. The ceiling is upper-intermediate. Expert topics only link out to CS:APP, OSTEP and xv6, Crafting Interpreters, Nand2Tetris, Ginger
   Bill's allocator series and Effective Modern C++.
5. Emphasise the practical bridge: CMake and Make, compiling and linking, debugging, sanitizers, profiling, memory
   alignment and cache-friendly code, and testing in larger codebases.
6. The tutor guides and does not hand over solutions, whichever model answers.

## The app

7. It is built with MyGo, which is in beta. Read its docs before using its APIs: they are in
   `$(go list -m -f '{{.Dir}}' github.com/egoist/mygo)/docs`, for the pinned version.
8. All code is highlighted. Go does it with Chroma for everything that is only read: lessons, quizzes, chat (also while an answer is
   still arriving) and terminal output, where it falls back to 256 or 16 colours or plain text when a terminal cannot show all. Languages:
   C, C++, CMake, Make, shell, GAS and NASM. Monaco is the editor wherever code is written, compiled or tested, in themes with the same
   colours, and shows compiler and sanitizer messages as markers. Everything is bundled and works offline.
9. Neither Node nor Bun runs in the app. They are build-time only, for the React page. What Go can do, Go does.
10. shadcn/ui (Tailwind and Radix) for every component and for the look as a whole, copied into `src/components/ui` and compiled at build time.

## Rules of the code

- The app's name is set in `mygo.config.ts` only. Read `mygo.App.Name()` in Go. Do not write the name in the page.
- Lesson folder names are keys of saved progress: never change or reuse a released one.
- `src/mygo.ts` is generated. Change the Go service and run `bun run generate`.
- Keep the module path's dotted host (`github.com/...`). MyGo's generator skips other modules without a word, and Go constants
  then arrive in TypeScript as `string`.
- State is saved with `internal/store`, one SQLite file. Change it only with a new migration, never by editing a released one. A damaged file is put
  aside under a new name, its copy takes its place, and the page says so once. Nothing is ever deleted or overwritten, except a conversation the learner deletes: that goes from every copy. Secrets stay files (`internal/secret`).
- Every request to a model gets its instructions from `tutor.Instructions`, which puts the memories in.
- What is ours has the licences in `LICENSE` and `curriculum/LICENSE`. Something new of somebody else's needs a licence that fits, see docs/LICENSING.md.
- `bun run check` has to pass before a push.
