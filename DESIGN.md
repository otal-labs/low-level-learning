# Design

A calm page where the conversation is the main thing. The names of the colours are in `src/style.css`, the themes in
`src/theme`.

- **Colour.** Soft grounds, no white and no black: body text is 10 to 12 to 1 on them, everything else at least 4.5. A theme is a ground, a
  text, an accent, C, C++ and the colours of code, and `variables` makes all the others. The main button, the switch and the slider have the accent. Blue is C and orange is C++, and nothing else has these two.
  Green is right, ready or live, red is wrong, amber is a warning. A colour never says something alone: there is a word or a mark with it.
- **Depth.** The frame (sidebar, bar, tabs) is a shade deeper than the panels in it, and a tab in front has the ground of its panel. In a panel the message
  box, code and the terminal lie a little deeper, an empty memory cell deeper still. One hairline between panels. Shadows only on what floats.
- **Code** has one grammar and one set of colours, in lessons, answers, the terminal and the editor: words of the language, types, functions, texts,
  escapes and the gaps of printf, numbers, comments, directives and operators each have their own. Code inside a sentence has none.
- **Type.** Inter 14 for controls, 13 for what is secondary, 15 with 1.72 lines for reading, 19 to 34 for titles with tighter letters. JetBrains
  Mono 13 for code. No capitals for labels.
- **Shape.** Pills for actions, 14 to 20 px corners for blocks, 26 px for the message box and dialogs.
- **Buttons in the accent** are for Check, for call, send or stop in the message box, and for the one next step on a screen. Run is quiet.
- **Reading.** A column of at most 700 px, for lessons and answers alike.
- **Motion.** Under 200 ms and only for what changed place. What is used all day does not move. Reduced motion switches it off.

## What is only here

- **Progress is memory.** A lesson is a byte with two halves, C above C++, and passing the checks fills one. The lesson to do now
  stands at the top with its large byte and nowhere else, and the half to do has an edge in its colour. A strip of small bytes is the only way a
  stage shows how far it is. Pressing a half opens the lesson in that language. Ticks come from passed
  checks, or by hand at the end of a lesson. What is finished folds away at the next visit.
- **A lesson has kinds, not boxes.** Filled is a program, with what it prints attached below it. Tinted is what a compiler or sanitizer says. Outlined is a
  drawing. The large pale panel is the exercise with its button and hints. A line in ink begins "Remember".
- **A title has two forms.** In a lesson each letter stands above its own byte, with the zero at the end, in the colour of the language. On Home the same bytes
  are the foot of the block, each at most 58 px wide. In a panel narrower than 400 px the title is smaller and has no bytes.
- **Themes.** Eight are finished, four for the day and four for the night, and the learner can make more. The editor of a theme stands beside the page, which makes room for it so that nothing is covered, a press on a part of its small page picks that colour,
  which shows every step at once. A theme also has a shape: how round its corners are, and how far the frame lies below the panels. Paper and Charcoal have the middle of both. The frame can have the accent in it (Meadow, Blush, Plum), and the block of Home is soft, a line (Mist, Moss) or full (Meadow, Plum), and with a line a pointer is an outline too.
  What is hovered, selected and pressed is worked out from the grounds, each with a contrast to the one before (1.14 to 1.2), so that no theme can lose it. Each moves everything: grounds, accent, code, its own pair of blue and orange for C and C++, and the drawings of memory,
  which take a little of its accent. A colour that is hard to read is marked and allowed. Numbers, constants, escapes, keywords and functions are at least 24 degrees of hue apart in all eight, which a test holds.
- **Code of a lesson is never cut.** A line that is too long wraps, further in than it begins, as in the editor. What has columns scrolls: the output of a program, a table, a drawing of letters.
- **The result panel** is as high as what it holds once a result is there, at most half, and never changes while a program prints. Whoever sizes it by hand keeps that height.
  What is said later, such as that the result is older than the code, stands beside its tab and takes no height. A passed check is whole at every size: mark, next lesson, quiz and "What was checked".
  Panels below each other that are too low to be of use become tabs, as panels side by side do.
- **What scrolls fades** at the end where it goes on (`.fade-y`), and the editor does at its foot. Nothing is cut in the middle of a line.
- **Boxes in a text** are all filled and have no outline: code, drawings and questions.
- **One form for one thing.** What went wrong has one block in Terminal and Checks (`src/editor/verdict.tsx`): sentence, place, "Ask the tutor", what shows it, what could not happen,
  and the offer. In a narrow panel the expected line stands right above the learner's own. One of a few is `Segments`. Whatever a dialog lies over is blurred and darker, and a
  menu is one step above the card it lies on. Every panel has one left edge, 20 px in, which its first tab has too.
- **Look again** is one line of text below the block on Home, and only when questions are due. They come one at a time in the card of the quiz, where the first pick counts.
  The end lists what was known and what comes back, and when. No score, no number that grows, no word about days that were missed.
- **The statistics say one thing first**, large, and the chart that shows it stands right below. The totals are one quiet line. The first sentence that fits is
  taken, and it never counts what was not done (`src/stats/says.ts`):
  1. Back after more than three weeks: how long, and that what was finished is still there. For three days.
  2. The first day: what was finished, or the checks, or the time.
  3. In the week after a year: what was finished since.
  4. The first week: on how many days, and what was finished.
  5. The week with the most finished so far, from the third week on.
  6. The lesson that took the most checks, three or more, beside one that passed on the first try.
  7. The lesson with the most time, from half an hour on.
  8. What was finished so far. Without that, no sentence.
- **The dialogs are one family.** The settings have one height in every section, and the history of code in every version, so that no button moves away. Where a dialog goes on, it fades, and a thin line stands below it, since a list may end between two rows. So does the sidebar. What opens more of it stands below the line.
  No dialog opens on another one: the history of a memory stands in the settings, with a way back.
- **Home says each thing once.** The strip has a mark for every lesson below the number of its stage, and the stages below it have words only.
- **The history says what changed** before it shows it, and names it only where that is certain. Otherwise it counts lines. What changed in a line is tinted and nothing else.
- **The checks are one story.** A short headline says what is wrong, and names both values where they fit on two lines, the two outputs beside each other show it. Quietly above it stands which check it was. Both outputs
  share their lines, also where one wraps. Passed: the block of Home fills its half and draws its tick in half a second, a sentence says what one can do now,
  and there is one button. It is the one celebration, and nothing moves with reduced motion.
- **The tutor's mark** is a cell that looks at you. It blinks while it thinks.
- **The memory drawing is the signature,** the same in lessons, answers and questions, and as wide as the text. A pointer is a box of solid ink
  that holds an address, its arrow is ink, and what it leads to has an edge in ink and the same address. So does the tutor's mark, which is a cell
  too. Variables are boxes with their names in front, an array is one row of joined cells with its indexes above, sizes are to scale with a line
  for each byte, free room is an outline. What must not be used is dashed, hatched and struck out in red, and a pointer to it is red. Before and after stand next to each other. Violet and teal were tried for pointers: ink needs no explanation and leaves blue and orange alone. The fields are in `docs/LESSONS.md`.
- **A call** is a bar on the message box, and writing goes on below it. While the tutor answers or speaks there is one stop, in the bar, with the sign of every other stop.

## Rules

- An empty conversation has its message box in the middle, and the box glides to the end with the first question.
- One left edge for code, terminal and checks, 20 px from the edge of the panel. The text of a lesson stands in the middle.
- What is typed for a program reaches nothing else. The terminal has the cursor from the start of a run and keeps it at the end. Only a run that nobody
  typed for gives it back to the editor.
- A long message is shown from its beginning. What a running program prints is followed at its end.
- A warning of the compiler stands above failed checks, and quietly below passed ones.
- What goes to whom is never cut: it wraps. A tutor that is not running says so, with a way to try again and to choose another.
- A failed check begins with one sentence that is certain. The characters that differ are marked on both sides: a space among them is a dot,
  whole words and numbers are marked, and a space that is missing is an empty cell in the learner's own. What is expected never shows anything that is not to be printed.
- On Home colour means progress. What is not done yet is faint, and the names lead.
- One red and one amber, in the terminal too. One size of switch.
- A lesson never says beforehand that a program fails, since the learner is asked to predict it.
- Lists fade where they go on. Code that goes on sideways fades into its block. Text is at least 4.5:1, code included.
- Everything works by keyboard: F6 goes between the sidebar, the message box and the lesson, Ctrl+B hides the sidebar, Ctrl+N begins a
  conversation, Ctrl+/ goes to the message box, Ctrl+Enter runs, Ctrl+Shift+Enter checks, Esc stops the tutor.
- A sent question goes to the top and stays there while its answer arrives. The page follows the end only for somebody who went there.
- Output that a lesson knows is hidden until it is asked for, since the learner is to predict it.
- Errors stand where the thing failed. A toast is for what has no place, or for undo.
- **Panels.** Lesson and Code are tabs in the middle, Terminal and Checks lie under the code, and the chat stands on the right. Each tab goes where it is
  dragged, every size and place is remembered, and what moves goes on with what it does. A panel that is closed is one press away in the bar. What a program
  prints goes away with the code when the lesson is in front of it. Without a lesson the chat has the whole place.
- **Every panel can be small.** At 340 by 180 px nothing touches or is cut through: the tutor says one sentence, then one thing to ask, then the rest, each whole or not at all. In a low panel the
  task is there instead of the code, and it never ends inside of an output. A line of code wraps and goes on further in. Only the pane in use has the line above its tab.
- **No slivers.** The chat has at least 340 px, lesson and code about 400. Where that does not fit, panes that stand side by side become tabs of one, the chat first,
  and the learner's own arrangement is back once the window is wide enough. The sidebar makes room before that. The smallest window is 720 px wide.
- Tabs are as wide as their word with 20 px on both sides. Only the one in front has a cross. The way out of a lesson is the arrow at the left of the bar, far from those crosses. What can be undone is said at the bottom, as wide as its words.
- The task stands beside the code from 900 px on, above it and folded in a narrower panel, and nowhere when the lesson can be seen too.
- In a conversation the tutor says something by itself only about what happened after the last question.
- What stands in a column ends on the same pixel, 2 px at most apart. Text in the code panel begins 20 px from its edge.
- In dark, what is selected is clearly lighter than its ground. In the sidebar one row has a fill: the open lesson, or else the
  conversation or Home.
- The message box always says what goes to Anthropic, or that nothing leaves the computer. Whoever goes from the local tutor to Claude reads there, in ink and before
  sending, that the conversation goes along.
- **The list of tutors** has each with its models below it, and what it does with what it sees, or why it cannot answer, with the way to change that. Ctrl+Shift+M opens it, a number
  with Ctrl picks, Ctrl+Shift with an arrow goes to the next tutor, and then the keys are in the message box.
- **Another tutor** is a hairline with both names above the question that went over, and at the end of the conversation before it is sent. Another model of the same one is only a note
  below the question. Who gave an answer stands below it.
- A compile error begins with one plain sentence, when it is sure, and a way to ask the tutor.
- **A history** is a list on the right, newest first, and the comparison beside it. What came is green with a plus, what went red with a minus, and the
  characters that changed in a line are marked stronger. Code that passed is green with a tick in the list and one press away.
