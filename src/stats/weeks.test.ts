import assert from "node:assert/strict";
import { test } from "node:test";
import type { Day } from "../mygo";
import { lasted, monthsOf, weeksOf } from "./weeks";

const day = (date: string, c = 0): Day => ({ date, seconds: 0, checks: 0, questions: 0, again: 0, c, cpp: 0 });

test("weeks begin on Monday, and the first and the last may be short", () => {
  // 1 January 2027 is a Friday.
  const weeks = weeksOf(["01", "02", "03", "04", "05"].map((d) => day(`2027-01-${d}`, 1)));
  assert.deepEqual(weeks.map((w) => [w.start, w.c, w.days.map((d) => (d ? "x" : ".")).join("")]), [
    ["2026-12-28", 3, "....xxx"],
    ["2027-01-04", 2, "xx....."],
  ]);
});

test("a time in words", () => {
  assert.deepEqual([0, 15, 300, 3600, 5400].map(lasted), ["0 min", "< 1 min", "5 min", "1 h", "1 h 30 min"]);
});

test("months begin with their first day that is there", () => {
  assert.deepEqual(monthsOf([day("2026-12-31", 1), day("2027-01-01", 2), day("2027-01-02", 1), day("2027-02-01")]), [
    { start: "2026-12-31", c: 1, cpp: 0 },
    { start: "2027-01-01", c: 3, cpp: 0 },
    { start: "2027-02-01", c: 0, cpp: 0 },
  ]);
});
