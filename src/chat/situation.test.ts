import assert from "node:assert/strict";
import { test } from "node:test";
import type { CheckReport, CheckResult, Diagnostic, Miss } from "../mygo";
import { type Ask, type Reaction, reactions, type Situation } from "./lines";
import { type Moment, situationOf } from "./situation";

const idle: Moment["run"] = { state: "idle", built: true, diagnostics: [], log: "", report: [], stopped: "", exitCode: 0, waits: false, idle: null, printed: false, at: null };
const quiet: Moment = { tab: "code", example: false, below: "", checking: false, checkError: "", report: null, again: 1, hintsLeft: true, run: idle, long: false, days: 0 };
const error = (message: string, severity = "error") => [{ message, severity } as Diagnostic];
const report = (change: Partial<CheckReport>) => ({ ...quiet, below: "checks" as const, report: { built: true, passed: false, diagnostics: [], log: "", plain: "", at: null, results: [], ...change } as CheckReport });
const result = (change: Partial<CheckResult>) => ({ passed: false, plain: "", report: [], at: { severity: "" }, check: { stdin: "4\n" }, outcome: { exitCode: 1 }, ...change }) as CheckResult;
const failed = (miss: Miss, ...others: boolean[]) => report({ results: [result({ miss }), ...others.map((passed) => ({ passed, miss: "" }))] as CheckResult[] });
const ran = (change: Partial<Moment["run"]>) => ({ ...quiet, below: "terminal" as const, run: { ...idle, state: "ended" as const, ...change } });
const compiler = (message: string) => ran({ built: false, diagnostics: error(message) });

const cases: [Moment, Situation | null][] = [
  [{ ...quiet, tab: "lesson" }, "reading"],
  [quiet, "writing"],
  [{ ...quiet, example: true }, "example"],
  [{ ...quiet, tab: "lesson", days: 5 }, "back"],
  [ran({ state: "building" }), null],
  [ran({ state: "running" }), null],
  [ran({ state: "running", waits: true, idle: true }), "waits"],
  // It got what it waited for, and hangs in a loop now.
  [{ ...ran({ state: "running", waits: true, idle: false }), long: true }, "long"],
  [ran({ stopped: "You stopped it.", idle: true }), "waiting"],
  [ran({ stopped: "You stopped it.", idle: false }), "stopped"],
  [{ ...ran({ state: "running" }), long: true }, "long"],
  [ran({ printed: true }), "ran"],
  [ran({}), "silent"],
  [ran({ stopped: "You stopped it." }), "stopped"],
  // It waited for the keys, and for nobody else.
  [ran({ stopped: "You stopped it.", idle: true, waits: true }), "stopped"],
  [ran({ stopped: "It printed too much." }), "endless"],
  [ran({ stopped: "It used more than 1024 MB of memory." }), "much"],
  [ran({ report: error("heap-buffer-overflow"), exitCode: 1 }), "crashed"],
  [ran({ report: error("SEGV: this pointer is null"), at: error("format", "warning")[0]!, exitCode: 1 }), "warned"],
  [ran({ report: error("memory leak: these 4 bytes were never freed"), exitCode: 1 }), "leak"],
  [ran({ exitCode: 3 }), "exited"],
  // A signal ended it, and it reported nothing.
  [ran({ exitCode: 139 }), "crashed"],
  [ran({ state: "failed" }), "outside"],
  [ran({ printed: true, diagnostics: error("unused variable ‘x’", "warning") }), "warning"],
  [compiler("expected ‘;’ before ‘return’"), "marks"],
  [compiler("missing terminating \" character"), "marks"],
  [compiler("‘coumt’ undeclared (first use in this function); did you mean ‘count’?"), "name"],
  [compiler("‘cout’ was not declared in this scope; did you mean ‘std::cout’?"), "name"],
  [compiler("stdoi.h: No such file or directory"), "compiler"],
  [compiler("invalid conversion from ‘const char*’ to ‘int’ [-fpermissive]"), "type"],
  [compiler("too few arguments to function ‘add’"), "type"],
  [compiler("assignment of read-only variable ‘c’"), "compiler"],
  [compiler("something new"), "compiler"],
  [ran({ built: false, diagnostics: [...error("something new"), ...error("something else")] }), "several"],
  [ran({ built: false, diagnostics: [{ ...error("missing separator")[0]!, file: "Makefile" }] }), "build"],
  [ran({ built: false, log: "make: *** No rule to make target 'a.o', needed by 'app'.  Stop." }), "build"],
  [ran({ built: false, log: "undefined reference to `add'" }), "linker"],
  [ran({ built: false, diagnostics: error("implicit declaration of function ‘prinft’; did you mean ‘printf’?", "warning"), log: "undefined reference to `prinft'" }), "name"],
  [{ ...quiet, below: "checks", checking: true }, null],
  [{ ...quiet, below: "checks", checkError: "install the compilers first" }, "outside"],
  [report({ built: false, diagnostics: error("expected ‘;’ before ‘}’ token") }), "marks"],
  [report({ passed: true }), "passed"],
  ...(["endless", "waiting", "crashed", "exited", "silent", "lines", "spaces", "capitals", "value", "far"] as const).map((miss): [Moment, Situation] => [failed(miss), miss]),
  [failed("value", true), "some"],
  [report({ results: [result({ miss: "value", check: { stdin: "", args: [] as string[] } as CheckResult["check"] }), result({ passed: true })] }), "value"],
  [report({ results: [result({ miss: "crashed", report: error("memory leak: this byte was never freed") })] }), "leak"],
  [report({ results: [result({ miss: "crashed", at: error("format", "warning")[0]! })] }), "warned"],
  [failed("spaces", true), "spaces"],
  [{ ...failed("spaces"), again: 3 }, "stuck"],
  [{ ...failed("spaces"), again: 3, hintsLeft: false }, "stuckWithoutHints"],
  // Whoever goes back to the text is reading, whatever the last check said.
  [{ ...failed("spaces"), tab: "lesson" }, "reading"],
];

test("what the tutor answers to", () => {
  for (const [moment, want] of cases) assert.equal(situationOf(moment), want);
  const reached = new Set(cases.map(([, want]) => want));
  for (const name of Object.keys(reactions)) assert.ok(reached.has(name as Situation), `nothing leads to ${name}`);
});

test("how the tutor says it", () => {
  const all = Object.entries(reactions as Record<string, Reaction>);
  const lines = all.flatMap(([, r]) => r.lines);
  assert.equal(new Set(lines).size, lines.length, "two situations share a line");
  for (const [name, { lines, asks }] of all) {
    assert.ok(lines.length >= 2 && asks.length <= 2, name);
    for (const text of [...lines, ...asks.map((a: Ask) => (typeof a === "string" ? a : a.label))]) {
      assert.ok(text.length <= 110 && /[.?}a-z]$/.test(text) && !text.includes("!"), `${name}: ${text}`);
    }
  }
});
