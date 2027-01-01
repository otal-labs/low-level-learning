# LowLevelLearning

A free desktop app for learning C and C++, from the first program to upper-intermediate, with a tutor you talk to.

- 89 lessons in nine stages, more than half of them in C and in C++ with a tick for each.
- A practical bridge from exercises to real codebases: building, linking, debugging, sanitizers, profiling and testing.
- Programs are compiled and run inside the app, with sanitizers on, so a memory bug shows where it happened.
- A tutor that reads your code when you ask it something, gives one hint at a time and does not hand over the solution. You can
  write to it or call it.
- No account. Speech, code and progress stay on the computer, unless you pick Claude as the tutor: then what it is shown goes to
  Anthropic, and the app says so.

The stages are in [curriculum/README.md](curriculum/README.md).

## Run

Needs [Go](https://go.dev/dl/) 1.27.3+, GCC (`build-essential`), [Bun](https://bun.sh) and, on Linux, GTK 4.6+ and WebKitGTK 6.0
(`libwebkitgtk-6.0-4`). `bunx mygo doctor` checks the computer.

```sh
bun install
bun run dev       # the app, rebuilt on every change
bun run check     # typecheck, tests of the page, go vet, Go tests with every program of every lesson
bun run build     # the app and its archive, in build/
```

## Install

One line installs the app, and it then updates itself. Everything can also be downloaded from the page of the
[newest release](https://github.com/otal-labs/low-level-learning/releases/latest).

| | One line | Or a file |
| --- | --- | --- |
| Windows 11, or 10 from version 2004 on | `install.ps1` | `.exe` |
| macOS 14 or newer, Apple silicon or Intel | `install.sh` | `.dmg` |
| Linux on 64-bit Intel or AMD | `install.sh` | `.deb`, `.rpm`, `.pkg.tar.zst` |

### Windows

Open PowerShell from the Start menu and type:

```powershell
irm https://github.com/otal-labs/low-level-learning/releases/latest/download/install.ps1 | iex
```

The app opens by itself, and the lessons can be read at once. To run programs it needs a small Linux system of its own, which it sets up when you press the button on Home. Windows
asks for your permission for that, and the computer restarts once. It takes about ten minutes and 2 GB. The app is removed in the settings of Windows, under Apps, and its Linux system goes with it.

The `.exe` is not signed, so Windows may warn about it: press **More info** and **Run anyway**.

### macOS and Linux

```sh
curl -fsSL https://github.com/otal-labs/low-level-learning/releases/latest/download/install.sh | sh
```

It asks for no password. On a Mac the programs need Xcode's command line tools (`xcode-select --install`), and on Linux the script says what else has to be installed.
It needs OpenSSL 3 there, which Ubuntu 22.04, Debian 12 and Fedora 36 and everything newer have.

The app in the `.dmg` is not notarized, so macOS refuses to open it the first time: press **Done**, open **System Settings, Privacy & Security**, and press
**Open Anyway** beside the app's name. The line above avoids that. [docs/MAC.md](docs/MAC.md) has the rest.

### Packages for Linux

They bring the compiler and the other tools of the lessons along. The app then says when there is a newer version, and that is installed in the same way. Open a
terminal in the folder of the file:

```sh
sudo apt install ./lowlevellearning_*_amd64.deb                                  # Ubuntu 24.04 or newer, Debian 13 or newer
sudo dnf install ./lowlevellearning-*.x86_64.rpm                                 # Fedora
sudo zypper install --allow-unsigned-rpm ./lowlevellearning-*.x86_64.rpm         # openSUSE Tumbleweed
sudo pacman -U lowlevellearning-*-x86_64.pkg.tar.zst                             # Arch, CachyOS
```

Nothing else is needed to learn. A tutor, the voice and help while you type are set up in the app's settings, each when you want it.

## Release

`bun run release <version>` makes a release from a clean `main` with a section in [CHANGELOG.md](CHANGELOG.md), and with `--rehearsal` it only builds and
checks. It needs Docker and NSIS (`sudo apt install nsis`), which makes the installer for Windows: the package for Arch is made in Arch, and every package is installed in a clean system before anything is published.
The Mac's files are built on a Mac of GitHub's, see [docs/MAC.md](docs/MAC.md).

## Trying the local tutor

On Linux with an NVIDIA card that has 26 GB free (or a Mac with a processor of Apple's and 36 GB of memory, which nobody has tried yet):

1. Close what else uses the card. `nvidia-smi` shows what holds the card's memory.
2. Start the app, open the settings and pick **Qwen4 on this computer**. Press Download there (37 GB), and it starts by itself once
   that is here.
3. The line under it says what is going on: *Looking at the graphics card*, *Checking the model's files* (once, half a
   minute, for files that the app did not download itself), *Loading the model*, then *ready*. When something is missing it says what, and what to do about it.
4. Ask something. If it stops or answers strangely, what the model server said is in `~/.config/<app name>/logs/tutor-server.log`.

Picking another tutor, or closing the app, stops the model and frees the card. To use a llama-server that runs on another computer, give its
address in the settings, for example `http://127.0.0.1:8080` through an SSH tunnel.

Claude is the other way: install Claude Code, sign in once with `claude auth login`, and pick **Claude Code**.
`go run ./cmd/tutorcheck -runs 3` asks it 29 questions three times and says which answers break a rule, for before and after a change of the
instructions. It uses about 105 requests of your own plan.

The packages and how they fit together are in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), the look in [DESIGN.md](DESIGN.md).

## Licence

Copyright (c) 2026-2027 Onik.

The app is free software under the [AGPL-3.0](LICENSE) or later: use it, change it, share it, and give others the source of what you changed.
The texts of the lessons are [CC BY-SA 4.0](curriculum/LICENSE), and the programs in them are MIT-0, so what you learn from is yours to use.
What other people made is listed in the app, and in [docs/LICENSING.md](docs/LICENSING.md).
