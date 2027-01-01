import assert from "node:assert/strict";
import { test } from "node:test";
import { differences, headline, matter, rows } from "./outputs";

// The sentences are those of internal/toolchain/verdict_test.go.
test("a headline leaves out what the outputs show", () => {
  for (const [plain, short] of [
    ["Line 2 of the output is missing two spaces.", "Line 2 is missing two spaces."],
    ["Line 1 of the output is missing two spaces between <code>Total:</code> and <code>9</code>.", "Line 1 is missing two spaces."],
    ["Line 1 of the output has a space too many between <code>a</code> and <code>b</code>.", "Line 1 has a space too many."],
    ["Line 2 of the output has two spaces too many at its beginning.", "Line 2 has two spaces too many at its beginning."],
    ["Line 1 of the output says <code>Closed</code>, and it should say <code>+--+</code>. It has one line and should have three.", "Line 1 is different."],
    ["Line 1 of the output is missing <code>!</code> at its end.", "Line 1 is different."],
    ["Line 1 of the output is the first that is different.", "Line 1 is different."],
    ["Line 1 of the output is right except for capital and small letters.", "Line 1 is right except for capital and small letters."],
    ["Line 2 of the output is missing.", "Line 2 is missing."],
    ["The last two lines of the output are missing.", "The last two lines are missing."],
    ["Your program printed nothing.", "Your program printed nothing."],
    ["<code>-1094795586</code> is what a number holds here that never got a value. Which one is printed there?", "<code>-1094795586</code> is what a number holds here that never got a value. Which one is printed there?"],
  ] as const)
    assert.equal(headline(plain, "", ""), short);
});

test("both values are named where they are short", () => {
  const other = "Line 1 of the output is the first that is different.";
  assert.equal(headline(other, "first half: 310 at 1\nsecond half: 305 at 4\n", "first half: 31 at 31\n"), "Line 1 should say <code>310 at 1</code>. <span class=\"inline-block\">Yours says <code>31 at 31</code>.</span>");
  assert.equal(headline("Line 2 of the output says <code>Open</code>, and it should say <code>Closed</code>.", "+--+\n| Closed |\n", "+--+\n| Open |\n"), "Line 2 should say <code>Closed</code>. <span class=\"inline-block\">Yours says <code>Open</code>.</span>");
  assert.equal(headline(other, "a < 1\n", "a < 2\n"), "Line 1 should say <code>1</code>. <span class=\"inline-block\">Yours says <code>2</code>.</span>");
  // Too long for two lines, nothing in common, and a word that is only missing.
  assert.equal(headline(other, "the quick brown fox jumps\n", "the slow white rabbit sleeps\n"), "Line 1 is different.");
  assert.equal(headline(other, "Total: 9\n", "I do not know\n"), "Line 1 is different.");
  assert.equal(headline("Line 1 of the output is missing <code>!</code> at its end.", "Hello!\n", "Hello\n"), "Line 1 is different.");
});

test("lines that are wrong in the same way are told of together", () => {
  const one = "Line 1 of the output is missing a space between <code>3</code> and <code>###</code>.";
  assert.equal(headline(one, "3 ###\n1 #\n5 #####\nTotal: 9\n", "3###\n1#\n5#####\nTotal: 9\n"), "Lines 1 to 3 are each missing a space.");
  assert.equal(headline("Line 1 of the output has a space too many between <code>a</code> and <code>b</code>.", "a b\nc d\n", "a  b\nc  d\n"), "Lines 1 and 2 each have a space too many.");
  // The second one is missing two, has another word, or a line is missing.
  assert.equal(headline(one, "3 ###\n1 # #\n", "3###\n1##\n"), "Line 1 is missing a space.");
  assert.equal(headline(one, "3 ###\n1 #\n", "3###\n2#\n"), "Line 1 is missing a space.");
  assert.equal(headline(one, "3 ###\n1 #\n5\n", "3###\n1#\n"), "Line 1 is missing a space.");
});

test("a conversation is named after what is certain", () => {
  for (const [said, name] of [
    ["Lines 1 to 3 are each missing a space.", "a missing space"],
    ["Line 2 is missing two spaces.", "missing spaces"],
    ["Lines 1 and 2 each have a space too many.", "a space too many"],
    ["Line 2 has two spaces too many at its beginning.", "spaces too many"],
    ["Line 1 should say <code>1</code>. Yours says <code>2</code>.", "a check that fails"],
  ] as const)
    assert.equal(matter(said), name);
});

const shown = (want: string, got: string) => differences(want, got)?.map((side) => side.map((p) => (p.differs ? `[${p.text}${"_".repeat(p.lacks)}]` : p.text)).join(""));

test("whole words and numbers differ, and what is expected has no cell that is not to be printed", () => {
  assert.deepEqual(shown("first half: 310 at 1", "first half: 31 at 31"), ["first half: [310] at [1]", "first half: [31] at [31]"]);
  assert.deepEqual(shown("| Closed |", "|Closed|"), ["|[ ]Closed[ ]|", "|[_]Closed[_]|"]);
  assert.deepEqual(shown("mean: 3.50", "mean: 0.00"), ["mean: [3.50]", "mean: [0.00]"]);
  assert.ok(differences("3 ###", "3   ###")![0].every((p) => p.lacks === 0));
  assert.equal(differences("Total: 9", "I do not know"), null);
});

test("a line that is missing knows its number", () => {
  assert.deepEqual(rows(["a", "b", "c"], ["a", "c"]), [{ want: "a", got: "a", line: 1 }, { want: "b", got: undefined, line: 2 }, { want: "c", got: "c", line: 3 }]);
  assert.deepEqual(rows(["a 1", "b"], ["a 2"]), [{ want: "a 1", got: "a 2", line: 1 }, { want: "b", got: undefined, line: 2 }]);
});
