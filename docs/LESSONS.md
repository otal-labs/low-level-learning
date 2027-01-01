# Writing a lesson

The format is in [ARCHITECTURE.md](ARCHITECTURE.md#lessons), and what may be used in [LICENSING.md](LICENSING.md). Everything is
written from scratch: do not open another course while writing.

## The reader

Somebody clever who has not done this before. In stage 1 they have never programmed. Later they know what the earlier
lessons taught and nothing else, so use nothing that has not been taught, or teach it here.

## The text (`lesson.md`), 700 to 1400 words

1. Open with the problem the idea solves, in two or three sentences. No "in this lesson you will learn".
2. The smallest program that shows it, with its real output, then what each new part does.
3. Build on it one step at a time. Most steps are a program the reader can run. Say what they should predict before they run it.
4. Show the usual mistake with a `fails` or `crash` program, and read the compiler's or sanitizer's message with them.
5. What happens in memory or in the machine, where it explains the behaviour. Memory is drawn, see below. Other pictures are
   small text diagrams.
6. End with `## Remember`: three to five lines they could look up later.

Start with `# <title>`. Short sentences, plain words, "you". Explain a term the first time. No filler, no jokes that need a culture, no
exclamation marks. Never say that something is easy.

The C and C++ versions are separate lessons that each stand alone. The C++ version is idiomatic C++20, not C with `cout`, and says
where it differs from C only when that helps.

## Drawing memory

A fence with the language `memory` holds JSON that becomes boxes and arrows, in the lesson and in the chat. Use it for everything that is
memory: variables, arrays, frames, the heap, padding. A pipeline, a tree or threads over time stay text in a fence without a language.

```memory
{"areas": [
  {"name": "frame of `main`", "cells": [{"label": "n", "value": "3"}, {"label": "p", "to": "heap"}], "note": "lives until `main` returns"},
  {"name": "heap", "array": ["7", "8", ""]}
]}
```

| Where | Field | Meaning |
| --- | --- | --- |
| card | `areas` | one picture |
| card | `steps` | several pictures, such as before and after, each with `title` and `areas` |
| card | `title`, `text` | above and below the picture |
| area | `name`, `note` | above and below its boxes |
| area | `cells` | boxes with their names in front, one below the other |
| area | `row` | the cells stand side by side, with their labels or indexes above |
| area | `array` | short for a row of plain values. `""` is a free place |
| area | `bad` | all of its cells are `bad`, such as a block after `free` |
| area | `below` | under the area before it and not beside it, such as the frame of the caller |
| cell | `label`, `value` | a pointer without a value gets the address of its target, which stands at the target too |
| cell | `address` | only where the made up one does not fit |
| cell | `to` | an arrow: the label of a cell, the name of an area for its first cell, or `name[label]` |
| cell | `bytes` | the size, drawn to scale. In a row the numbers above count bytes then |
| cell | `outside` | a place that is not yours, such as the one behind the end of an array, with a dashed edge |
| cell | `free`, `bad` | room with nothing in it, such as padding, and memory that must not be used any more |

Titles, names and notes are Markdown, and labels and values are code. Areas with pointers stand left of what they point at. A question of the quiz may
have such a card as `memory`. The words for a
screen reader are made from the fields. `go test ./curriculum -run TestDrawings` fails when a drawing cannot be read, has a field that does
not exist, or an arrow to nowhere.

## The exercise

- One program that uses this lesson's idea and at most the earlier ones. 10 to 40 lines for the learner to write.
- The task says exactly what is read and what is printed, with one example. The checks test only what the task says.
- 3 to 6 checks, or one for a program that reads nothing: the example, the ordinary case, and the edges (zero, empty, negative, largest).
- The starter compiles, has the frame and a `// TODO`, and fails at least one check. The solution is what a good teacher
  would write, without a warning, a leak or undefined behaviour.
- 2 to 4 hints, from a nudge to nearly there. None is the solution.
- 3 quiz questions about understanding, not memory. The wrong options are mistakes people really make. Vary the position of the answer.

## `lesson.json`

`summary` is one line of at most 60 characters, which Home shows in full. `minutes` are for the first language; the page
shows half of them for the second one, since the idea is known by then.

## Width

A line of code has at most 76 characters. That is what fits beside the tutor without wrapping, and a test holds it. In a narrower panel a line wraps with an indent. What a compiler says wraps, and may be longer.

## Code in short texts

Code stands between backquotes in hints, questions, options, reasons and names of checks too, also a single name such as `x`.

## What is different on a Mac

Write for Linux. When the workflow for macOS shows that a program ends differently there, put `mac=run` or `mac=crash` behind its first word, as in
```` ```c crash mac=run ````, and below it a line `<!-- mac: what happens there. -->`, which only a Mac shows. `mac=other` behind `output` is for an output that is another
one there. Commands in a lesson have to work with the tools of both: `sed -i`, for one, does not.

## Check it

`go test ./curriculum -run 'TestLessons/<stage>/<lesson>'` compiles and runs every program in it.
