// Everything the tutor says beside a lesson without being asked. It costs no request: a line stands here, and only pressing one of
// the questions under it goes to the model. A line says what kind of thing happened and where to look. It never gives the answer
// away, has to be true in every case that leads to its situation, never repeats the sentence beside the code, and is glad only when something was right.
//
// {title} is the lesson, {days} how long they were away, {remember} the first line of its "Remember", {check} the check that fails.

/** A question for the model, or something the app does itself. */
export type Ask = string | { label: string; ask: string } | { label: string; do: "hint" | "talk" | "check" | "stop" | "checks" };

export interface Reaction {
  /** At least two, so that the same one never comes twice in a row. */
  lines: [string, string, ...string[]];
  /** At most two. */
  asks: [] | [Ask] | [Ask, Ask];
}

const look: Ask = { label: "Show me where to look", ask: "The check “{check}” fails. Show me where to look, but do not tell me the answer." };
const push: Ask = { label: "What should I try first?", ask: "The check “{check}” fails. What should I try first? Do not tell me the answer." };
const where: Ask = "Show me where to look, but not the answer.";
const quizMe: Ask = "Ask me something, to see if I understood this lesson.";
const readIt: Ask = "How do I read a message like this?";

export const reactions = {
  // All quiet.
  reading: {
    lines: ["Read at your own speed. I am here when a sentence makes no sense.", "Say what a program will print before you run it. A wrong guess teaches the most."],
    asks: [{ label: "Give me an example from daily life", ask: "Explain “{title}” with an example from daily life." }, quizMe],
  },
  writing: {
    lines: ["Begin with one line that works, and run it. Then the next one.", "Say in your own words what the program has to do. Then write that down in code."],
    asks: ["Give me a small push in the right direction.", "Explain the task in other words."],
  },
  example: {
    lines: ["Change one thing and see what happens. Nothing here is kept.", "Break it on purpose. The message you get is worth knowing."],
    asks: ["Explain this program line by line.", "What could I change here to learn something?"],
  },
  back: {
    lines: ["You were here {days} days ago. Your place and your code are as you left them.", "It has been {days} days. The paragraph before your place is a good way in."],
    asks: ["Remind me what this lesson is about.", quizMe],
  },

  // A program runs.
  waits: {
    lines: ["It is not stuck. It waits for you to type something and press Enter.", "Your turn: the program has asked for something and waits."],
    asks: ["How does a program wait for what I type?"],
  },
  long: {
    lines: ["It is still running. Some programs need time, and some never end. Which one is yours?", "It has been running for a while. What would make this program stop?"],
    asks: [{ label: "Stop it", do: "stop" }, "How can I find out why a loop does not end?"],
  },
  ran: {
    lines: ["It ran to its end. Is that what you expected to see?", "It ran. Now compare what it printed with the task, line by line."],
    asks: [{ label: "Check it", do: "check" }, "Explain what my program does, line by line."],
  },
  stopped: {
    lines: ["You stopped it, and nothing is lost. Which line was it at, do you think?", "Stopped. What would it have done next?"],
    asks: ["How can I see where my program is?"],
  },
  crashed: {
    lines: ["It stopped in the middle. What was the last thing it did right?", "A crash has one line where it happened. What did the program do there?"],
    asks: [where, readIt],
  },
  warned: {
    lines: ["The compiler had a doubt before the program ran, and it was right.", "The compiler had warned about this. A warning is worth a look before the next run."],
    asks: [where, "Why does this warning end in a crash?"],
  },
  leak: {
    lines: ["It came to its end, and something that it had borrowed was not given back.", "A program gives back what it asked for. Here something is left over."],
    asks: [where, readIt],
  },
  much: {
    lines: ["Something in it became very large. What is it, and what should have ended that?", "It wanted more room than a program gets here. Which line asks for it?"],
    asks: [where],
  },
  outside: {
    lines: ["Something got in the way. The message beside this says what.", "That did not work out, and the message beside this says why."],
    asks: [],
  },

  // The compiler speaks. What kind it is, and not what to write.
  marks: {
    lines: ["The compiler got stuck here. A sign is missing, or there is one too many.", "A small thing in how it is written. It happens to everybody who writes programs, every day."],
    asks: [where, readIt],
  },
  name: {
    lines: ["There is a name here that the compiler does not know.", "A name is the trouble. Its spelling is off, or nothing above this line says what it is."],
    asks: [where, readIt],
  },
  type: {
    lines: ["Two things do not fit together here: what is given, and what is expected.", "Something is given here, and something else is wanted."],
    asks: [where, "What is given here, and what is wanted?"],
  },
  linker: {
    lines: ["The compiler is done. Putting the parts together is what failed.", "This comes from the linker, the step after the compiler. It makes one program out of all the parts."],
    asks: [where, "What does the linker do?"],
  },
  build: {
    lines: ["The trouble is in how the program is put together, and not in what it does.", "This is about the build: which files there are, and how they become one program."],
    asks: [where, "What happens in a build, step by step?"],
  },
  several: {
    lines: ["Begin with the first message. The others often follow from it.", "Read the first message, and leave the rest for now."],
    asks: [where, readIt],
  },
  compiler: {
    lines: ["Read the message once more, slowly. It is the best hint there is.", "The compiler could not go on with this. Its message says what it met."],
    asks: [where, readIt],
  },
  warning: {
    lines: ["It runs, and the compiler still has a doubt. That is worth a look.", "No error, but a warning. It is often the mistake one would search for tomorrow."],
    asks: ["Why does the compiler warn here?"],
  },

  // A check fails.
  silent: {
    lines: ["It ran to its end and said nothing. Does it ever reach a line that prints?", "Silence is a clue too. Which line should have printed first?"],
    asks: [look, push],
  },
  spaces: {
    lines: ["Close. The words are right, look at the spaces.", "Every letter is right. Look at what stands between them."],
    asks: [look],
  },
  capitals: {
    lines: ["Very close. Look at how large the letters are.", "The right letters, in the wrong size."],
    asks: [look],
  },
  lines: {
    lines: ["Count the lines, yours and those that are expected.", "How many lines there are, or where they end, is what differs."],
    asks: [look, push],
  },
  value: {
    lines: ["Something else should stand there. Follow it back to the line that prints it.", "Take the piece that is different. Where does it come from?"],
    asks: [look, push],
  },
  far: {
    lines: ["Not there yet. Take the first line that differs, and forget the rest for now.", "Compare the two sides from the top. The first difference is the one to work on."],
    asks: [look, push],
  },
  some: {
    lines: ["Some of it works already. What is special about the input that fails?", "It is right for one input and wrong for another. What is different between the two?"],
    asks: [look, push],
  },
  endless: {
    lines: ["It did not come to an end by itself. What has to become true for it to stop?", "It went on and on. What changes from one round to the next?"],
    asks: [look, push],
  },
  waiting: {
    lines: ["It did nothing at all for most of its time. What was it waiting for?", "Something in it waits. For what, and who could bring it?"],
    asks: [look, push],
  },
  exited: {
    lines: ["What a program prints is one thing. What it says at its very end is another.", "The program itself reports that something went wrong. Look at how it ends."],
    asks: [look],
  },
  stuck: {
    lines: ["The same spot again. That is normal, and a good moment for help.", "This one is stubborn. Let us look at it from another side."],
    asks: [{ label: "Show me the next hint", do: "hint" }, { label: "Talk it through with me", do: "talk" }],
  },
  stuckWithoutHints: {
    lines: ["You have seen all the hints, and it still resists. Let us take it apart together.", "No hint is left. Tell me what you think the program does, and we compare."],
    asks: [{ label: "Go through it with me", ask: "I am stuck at the check “{check}”. Go through my program with me, one question at a time." }, { label: "Talk it through with me", do: "talk" }],
  },

  // All checks pass.
  passed: {
    lines: ["You can rely on this now: {remember}", "This is yours from today: {remember}"],
    asks: ["Is there a shorter way to write this?", "What could still go wrong with my program?"],
  },
} satisfies Record<string, Reaction>;

export type Situation = keyof typeof reactions;
