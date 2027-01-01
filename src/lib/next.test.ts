import assert from "node:assert/strict";
import { test } from "node:test";
import type { Language, LessonProgress, StageProgress } from "../mygo";
import { whatNext } from "./next";

let hours = 0;
/** A stage of lessons, written as "name offered done". Of two that are done the later one was finished later. */
const stage = (highlighted: boolean, ...lessons: string[]) =>
  ({
    highlighted,
    lessons: lessons.map((text): LessonProgress => {
      const [id = "", offered = "", ticked = ""] = text.split(" ");
      hours += 2;
      const tick = (l: Language) => ({ done: ticked.split(",").includes(l), completedAt: ticked.split(",").includes(l) ? new Date(3_600_000 * (hours + ticked.split(",").indexOf(l))).toISOString() : null });
      const languages = offered.split(",") as Language[];
      const ticks = { c: tick("c"), cpp: tick("cpp") };
      return { lesson: { id, stage: "", title: id, summary: "", minutes: 10, languages } as LessonProgress["lesson"], ticks, done: languages.every((l) => ticks[l].done) };
    }),
  }) as StageProgress;
const next = (language: Language, after: string, ...stages: StageProgress[]) => {
  const found = whatNext(stages, language, after);
  return found ? `${found.progress.lesson.id} ${found.language}` : "nothing";
};

test("what comes next", () => {
  const both = "c,cpp";
  const cases: [string, string, string][] = [
    ["the first lesson of all", next("c", "", stage(false, `a ${both}`, `b ${both}`)), "a c"],
    ["whoever does only C goes on in C, over the end of a stage", next("c", "p", stage(false, `a ${both} ${both}`, `b ${both} c`, `p ${both} c`), stage(false, `q ${both}`)), "q c"],
    ["whoever does both does the other half first", next("c", "b", stage(false, `a ${both} ${both}`, `b ${both} c`, `p ${both}`)), "b cpp"],
    ["in the order they did the last one in", next("c", "b", stage(false, `a ${both} cpp,c`, `b ${both} cpp,c`, `p ${both}`)), "p cpp"],
    ["and passes no stage that has only one language", next("cpp", "b", stage(false, `a ${both} ${both}`, `b ${both} ${both}`, "s c", `p ${both}`)), "s c"],
    ["only C goes past what is only in C++", next("c", "a", stage(false, `a ${both} c`, "m cpp", "z c")), "z c"],
    ["what was left out comes at the end", next("c", "b", stage(false, `a ${both}`, `b ${both} c`)), "a c"],
    ["then the other language, from its beginning", next("c", "b", stage(false, `a ${both} c`, `b ${both} c`)), "a cpp"],
    ["the bridge goes on in itself", next("c", "m", stage(false, `a ${both}`), stage(true, `m ${both} c`, `n ${both}`)), "n c"],
    ["and then with the course", next("c", "m", stage(false, `a ${both}`), stage(true, `m ${both} c`)), "a c"],
    ["the bridge is left after the course", next("c", "a", stage(false, "a c c"), stage(true, "m c")), "m c"],
    ["a lesson that is not done is not after itself", next("c", "a", stage(false, `a ${both}`)), "nothing"],
    ["whoever does only C++ is back in C++ after a lesson that is only in C", next("cpp", "m", stage(false, `a ${both} cpp`, `b ${both}`), stage(true, "m c c", `n ${both} cpp`)), "b cpp"],
    ["everything is done", next("c", "a", stage(false, "a c c")), "nothing"],
  ];
  for (const [what, got, want] of cases) assert.equal(got, want, what);
});
