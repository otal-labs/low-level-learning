# Licensing

## Content rules

1. **Every lesson, example, exercise and diagram is written from scratch.** The one exception is material adapted from
   OSER under rule 4.
2. **CS50** ([CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/), [its licence page](https://cs50.harvard.edu/x/license/))
   is an inspiration for which concepts to teach, never for wording, problem sets or code. If any CS50 material is ever
   adapted, the product must stay free, credit CS50 and share the adapted material under the same licence. That is the
   owner's decision and not one to make in a lesson's pull request.
3. **learncpp.com** is all rights reserved and allows private copies only. Link to it. Never copy, translate or
   paraphrase closely.
4. **OSER** ([sampsn/oser](https://github.com/sampsn/oser))
   may be adapted. Its code is MIT and its curriculum is CC BY 4.0. Everything adapted from it:
   - credits **Gabriel Sampson and OSER contributors**, links to <https://oser.cc/> and to the licence, and says what changed;
   - has a row in the table below;
   - keeps the MIT copyright notice when it is code.

   The manuals, books and other third-party material OSER bundles keep their own terms and are not covered by this.
5. The books and courses in `curriculum/optional-expert-tracks` are linked, never copied.

### Adapted material

| File here | Taken from | Licence | What changed |
| --- | --- | --- | --- |
| none yet | | | |

Claude, Anthropic and Qwen are trademarks of their owners. The app names them in plain text, to say which model answers, and has none of their logos.

## What is built into the app

Read on 1 January 2027 from what a build really holds: `go version -m` of the program, and the list that Vite makes of the page. What this file says about law is
our reading and not a lawyer's advice.

`scripts/notices.ts` runs in every build. It collects the licences of all of it into `THIRD-PARTY-NOTICES.txt`, which is inside the app and shown in the settings under
This app, Made by others. That file has every name, version and copyright line, so they are not repeated here. Nothing installed does both halves: Vite's `build.license` lists the
npm packages and is used for them, and Go has nothing of its own. The build fails when something has no licence, or one that is not in the script's list `kinds`.
Three things no package says about itself, and they are kept by hand in `scripts/notices/`: the components of shadcn/ui, the editor's icons and the Public Suffix List.

| Licence | What has it | Under the AGPL-3.0? | What it asks for |
| --- | --- | --- | --- |
| MIT, ISC, 0BSD | MyGo, goldmark, Chroma, creack/pty, React, Radix, Monaco, xterm.js, Tailwind, shadcn/ui, Lucide, Sonner and most others | yes | its text goes along (0BSD asks for nothing) |
| BSD | Go and `golang.org/x`, `modernc.org/*`, google/uuid, generic-list-go, bigfft | yes | its text goes along |
| Apache 2.0 | purego, Anthropic's Go SDK (since 2.0), OpenTelemetry, logr, stdr, ordered-map, class-variance-authority, and a part of yaml | yes, with version 3 of the GPL family only | its text and any `NOTICE` go along |
| OFL 1.1 | the fonts Inter and JetBrains Mono, and the licence of a font that Chroma names | yes, as fonts beside the program | its text goes along, and the fonts are not sold alone |
| CC BY 4.0 | Codicons, the icons in the editor | yes | Microsoft is named, with a link |
| MPL 2.0 | the Public Suffix List, in MyGo, only in the app for Windows | yes | its text goes along, and where its source is |
| Public domain | SQLite | yes | nothing |

Nothing that is built in stands in the way of the AGPL-3.0. [The FSF's list](https://www.gnu.org/licenses/license-list.html) says so of Apache 2.0, MPL 2.0, ISC and CC BY 4.0, and it is common knowledge for
MIT and BSD. Of the OFL it says only that it is free and that a font is not sold alone. The fonts are files beside the code and not a part of it.

The Go modules are collected for Linux, Windows and macOS together, so the list may name one or two that a system does not use. The web view belongs to the
system and is not in the app. The installer for Windows is made with NSIS, which was not looked at.

**Beside the app for Windows,** in its folder `kit`, are a compiler and tools as their makers built them. They are programs of their own that the app starts, and not a part of it.
Their licences are in `kit/licences`, and `SOURCES.txt` there says where the source of each is.

| Licence | What has it | What it asks for |
| --- | --- | --- |
| Apache 2.0 with LLVM exceptions | clang, lld, lldb, clangd and their libraries, from llvm-mingw | its text goes along |
| MIT and the like | the headers and libraries of mingw-w64, CMake, ncurses, PCRE2, Python's library | their texts go along |
| GPL 3, LGPL 2.1 and 3 | make, bash, coreutils, grep, sed and Cygwin's library | their texts go along, and the source in the same versions, which is in our release `windows-kit-1` |
| GPL 3 with the runtime library exception | libstdc++ and libgcc | the same. What a learner builds with them is the learner's |

## What the app downloads

The app has none of these files and no copy of them on a server of ours. The learner presses Download, and they come from their makers' pages or those who packed them
(`internal/tools/tools.json`). So the learner gets them from there, under these licences. None of them forbids commercial use.

| What | Licence | The sentence that decides | May the app fetch it? |
| --- | --- | --- | --- |
| Qwen4 35B-A3B, packed by Unsloth | Apache 2.0 | "a perpetual, worldwide, non-exclusive, no-charge, royalty-free, irrevocable copyright license", [LICENSE at the pinned version](https://huggingface.co/unsloth/Qwen4-35B-A3B-GGUF/blob/e1bd2361e113c6445bcacb4f1f9c8b99e46a2dda/LICENSE), [Qwen's own](https://huggingface.co/Qwen/Qwen4-35B-A3B/blob/main/LICENSE) | yes |
| llama.cpp b13874 | MIT | "to deal in the Software without restriction", [LICENSE](https://github.com/ggml-org/llama.cpp/blob/b13874/LICENSE) | yes |
| CUDA runtime: `libcudart`, `libcublas`, `libcublasLt`, from the release of llama.cpp | NVIDIA's agreement | "This Agreement can be accepted only by an adult of legal age of majority", [EULA, chapter 1](https://docs.nvidia.com/cuda/eula/index.html) | yes, when the page says so first, see below |
| Freya STT (miskal 0.3.1) and its three model files | Apache 2.0 | "License-Expression: Apache-2.0", [the package](https://pypi.org/project/miskal/0.3.1/), and "Apache 2.0.", [the model's page](https://huggingface.co/freyavoice/miskal-en/blob/3a52f56d4dd30a6acf32ab60dca34a95f88d4fe4/README.md) | yes |
| Kokoro 82M, packed by audio.cpp | Apache 2.0 | "We welcome the deployment of the model in real use cases", [the model's page](https://huggingface.co/hexgrad/Kokoro-82M), and "Apache-2.0" in [the list of the packed files](https://huggingface.co/audio-cpp/audio.cpp-gguf/blob/0dc9c9307387635eb7731ae879671026c6994824/README.md) | yes |
| audio.cpp 0.9.10-preview | Apache 2.0 | "Licensed under the Apache License, Version 2.0", [LICENSE](https://github.com/0xShug0/audio.cpp/blob/v0.9.10-preview/LICENSE) | yes |
| eSpeak NG 1.52.0, packed by espeakng-loader 0.2.4 | GPL 3 or later | "released under the GPL version 3 or later license", [README](https://github.com/espeak-ng/espeak-ng/blob/1.52.0/README.md#license-information) | yes, see below |
| clangd 23.1.0 | Apache 2.0 with LLVM exceptions | "The LLVM Project is under the Apache License v2.0 with LLVM Exceptions", `LICENSE.TXT` in [the download](https://github.com/clangd/clangd/releases/tag/23.1.0) | yes |

misaki, Kokoro's own helper for English, is not used: audio.cpp asks eSpeak NG.

- **NVIDIA.** The three files are in Attachment A of the agreement, the ones that may be passed on with an application. The app does not pass them on. But whoever does not accept the
  agreement must "not download, install or use" them, and a learner under age cannot accept it. So the settings link to it and say both, beside the button. The agreement also forbids
  to use the files so that they "become subject to an open source software license". They run in llama.cpp's own process, and the licence of this app does not reach them. They must never be put into its package.
- **eSpeak NG.** It is loaded by audio.cpp's server, in a process of its own, and never by the app. Under the AGPL it would be no question even inside the app, since the two licences
  go together. It stays outside the app all the same. The package it comes in has no licence file, so the settings
  name the licence and link to the source.
- **Freya STT** is the only one of them that is loaded into the app's own process. Apache 2.0 allows that under the AGPL and in a closed program.
- **Kokoro** was trained among others on recordings under CC BY: Koniwa and SIWIS. Its page names them.

## Claude

The app starts the learner's own Claude Code, or uses the learner's own key. It ships neither, and never offers a Claude login itself. What the learner may do with either is in their own agreement with Anthropic.

## Is anything in the lessons copied?

On 1 January 2027 one unusual sentence from each of 20 lessons, picked at random, was searched for on the web. None was found anywhere. CS50 and learncpp.com were covered only as far as
that search knows them. A look through ten solutions and a search for the names of CS50's problem sets found nothing either. This is a sample: it does not prove the other lessons.

## Our own licences

They are in `LICENSE` and `curriculum/LICENSE`.

| What | Licence | In plain words |
| --- | --- | --- |
| The code of the app | AGPL-3.0 or later | Everybody may use, change and sell it. Who passes on a changed one, or lets others use it over a network, has to give them its source under the same licence. |
| The texts of the lessons | CC BY-SA 4.0 | Everybody may use and change them, for money too, if they name where they are from and share their version in the same way. |
| The small example programs | MIT-0 | Everybody may do anything with them and has to name nobody, so a learner can use what they learned from. |

What it means:

- **Other terms are possible.** Who holds the copyright of all the code may also give it out under other terms. That ends with the first change by somebody
  else that is taken in without their written consent to it. So that has to be settled before the first one.
- **Others may sell the app as well,** if they keep to the AGPL. The name is not part of the licence.
- **The border:** code in `curriculum/` is MIT-0, also the blocks of code in a text. The rest there is CC BY-SA 4.0.
- **Material from OSER,** if any is ever taken in, stays CC BY 4.0 or MIT and keeps its credit.
