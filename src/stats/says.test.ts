import assert from "node:assert/strict";
import { test } from "node:test";
import type { Day, Overview } from "../mygo";
import { says, totals } from "./says";

/** Days that end on 31 January 2027, a Sunday. Each is what was finished in C on it, or null when nothing happened. */
const days = (all: (Partial<Day> | null)[]): Day[] =>
  all.map((d, i) => ({ date: new Date(Date.UTC(2027, 0, 31 - (all.length - 1 - i))).toISOString().slice(0, 10), seconds: d ? 600 : 0, checks: 0, questions: 0, again: 0, c: 0, cpp: 0, ...d }));
const lesson = (title: string, checks: number, more = {}) => ({ lessonId: title, title, language: "c" as const, seconds: 300, checks, passed: true, ...more });
const over = (d: (Partial<Day> | null)[], lessons: Overview["lessons"] = []): Overview => ({ days: days(d), learned: d.filter(Boolean).length, finished: 0, lessons });
const none = (n: number) => Array<null>(n).fill(null);
const first = (o: Overview) => [says(o)?.text, says(o)?.chart];

test("nothing to say", () => {
  assert.equal(says(over([])), null);
  assert.equal(says(over([{ seconds: 20 }])), null);
  assert.equal(says(over([{}, ...none(9)], [lesson("Loops", 2, { passed: false })])), null);
});

test("the first day and the first week", () => {
  assert.deepEqual(first(over([{ seconds: 1500 }])), ["Your first day: about 25 minutes.", "days"]);
  assert.deepEqual(first(over([{ checks: 3 }])), ["Your first day: three checks of your own code.", "days"]);
  assert.deepEqual(first(over([{ c: 1, checks: 3 }])), ["Your first day: one lesson in C finished.", "days"]);
  assert.deepEqual(first(over([{ c: 1 }, null, { cpp: 2 }, {}])), ["You learned on three days of your first week and finished one lesson in C and two in C++.", "days"]);
});

test("a break of a month is no reproach", () => {
  assert.deepEqual(first(over([{ c: 9 }, { cpp: 5 }, ...none(31), {}])), ["Back after 32 days. What you finished is all still here: nine lessons in C and five in C++.", "weeks"]);
  assert.deepEqual(first(over([{}, ...none(31), {}, {}])), ["Back after 32 days. Everything is where you left it.", "days"]);
  // Opened before anything was learned again.
  assert.deepEqual(first(over([{ c: 9 }, ...none(31)])), ["What you finished is all still here: nine lessons in C.", "weeks"]);
  // Some days later it is an ordinary day again.
  assert.equal(says(over([{ c: 1 }, ...none(31), {}, {}, {}, {}]))?.text, "One lesson in C finished so far.");
});

test("a year, in its week only", () => {
  assert.deepEqual(first(over([{ c: 40 }, ...none(360), { cpp: 1 }, {}, {}, {}, {}])), ["You began a year ago. Since then you finished 40 lessons in C and one in C++.", "weeks"]);
});

test("the best week, a contrast, the longest and the sum", () => {
  const weeks = [{ c: 1 }, ...none(7), { c: 1 }, ...none(7)];
  assert.deepEqual(first(over([...weeks, { c: 2, cpp: 1 }])), ["This is your best week so far: two lessons in C and one in C++ finished.", "weeks"]);
  const lessons = [lesson("Text", 2, { seconds: 7300 }), lesson("Loops", 7), lesson("Variables", 1)];
  assert.deepEqual(first(over([...weeks, {}], lessons)), ["Loops in C took you seven checks. You passed Variables in C on the first try.", "checks"]);
  assert.equal(says(over([...weeks, {}], [lesson("Loops", 7), lesson("Loops", 1, { language: "cpp" })]))?.text, "You passed Loops in C at the seventh check.");
  assert.equal(says(over([...weeks, {}], [lesson("Loops", 7, { passed: false }), lesson("Variables", 1)]))?.text, "Two lessons in C finished so far.");
  assert.deepEqual(first(over([...weeks, {}], [lessons[0]!, lessons[2]!])), ["You gave Text in C the most time: about 2 h.", "lessons"]);
  assert.deepEqual(first(over([...weeks, {}])), ["Two lessons in C finished so far.", "weeks"]);
});

test("the sum leaves out what there is none of, has three facts at most, and is not there on the first day", () => {
  assert.deepEqual(totals(over([{ c: 1, seconds: 5400 }, { questions: 1, seconds: 0 }])), ["1 h 30 min in lessons on 2 days", "1 question to the tutor", "1 in C finished"]);
  assert.deepEqual(totals(over([{ c: 1, questions: 2 }, { again: 3, seconds: 0 }])), ["10 min in lessons on 2 days", "2 questions to the tutor", "3 quiz questions repeated"]);
  assert.deepEqual(totals(over([{ c: 1 }])), []);
});
