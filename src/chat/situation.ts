import type { CheckReport, Diagnostic, Miss } from "../mygo";
import type { RunState } from "../editor/run";
import type { Situation } from "./lines";

/** Whether it waits for somebody to type now. One that did so before can be in a loop that never ends. */
export const waiting = (run: Pick<RunState, "waits" | "idle">) => run.waits && run.idle !== false;

/** What the page knows about the learner's work at a moment. */
export interface Moment {
  tab: "lesson" | "code";
  example: boolean;
  below: "" | "terminal" | "checks";
  checking: boolean;
  checkError: string;
  report: CheckReport | null;
  /** How often in a row the same check failed in the same way. */
  again: number;
  hintsLeft: boolean;
  run: Pick<RunState, "state" | "built" | "diagnostics" | "log" | "report" | "stopped" | "exitCode" | "waits" | "idle" | "printed" | "at">;
  /** Whether it has run for some seconds without waiting for anybody. */
  long: boolean;
  /** Since the lesson was open the last time. */
  days: number;
}

/** What kind of message the compiler, the linker or the build gives. */
function kindOf(list: Diagnostic[], log: string): Situation {
  const errors = list.filter((d) => d.severity === "error");
  const first = errors[0]?.message ?? "";
  if (/(^|\/)(Makefile|CMakeLists\.txt)$/.test(errors[0]?.file ?? "")) return "build";
  // In C a misspelled function is only a warning, and the linker is the one that stops.
  if (!first && list.some((d) => d.message.startsWith("implicit declaration"))) return "name";
  if (!first) return /undefined reference|multiple definition|cannot find -l|ld returned/.test(log) ? "linker" : /make: |CMake Error|^The (build|file app) /m.test(log) ? "build" : "compiler";
  if (/undeclared|not declared|not a member|no member named|implicit declaration|does not name a type|unknown type name|has not been declared/.test(first)) return "name";
  if (/^expected |missing terminating|stray |at end of input/.test(first)) return "marks";
  if (/conversion|incompatible|cannot convert|too (many|few) arguments|no match(ing)? |assignment to|initialization of|invalid operands|argument of type|no known conversion|return-statement/.test(first)) return "type";
  return errors.length > 1 ? "several" : "compiler";
}

/** What kind of crash it was, from the first message of its report and the one that explains it. */
function crashOf(report: Diagnostic[], at: Diagnostic | null): Situation {
  if (at?.severity === "warning") return "warned";
  return /^memory leak/.test(report[0]?.message ?? "") ? "leak" : "crashed";
}

/** A shell gives a program that a signal ended such an exit code. */
const killed = (code: number) => code > 128 && code < 160;

const misses: Record<Miss, Situation> = { endless: "endless", waiting: "waiting", crashed: "crashed", exited: "exited", silent: "silent", lines: "lines", spaces: "spaces", capitals: "capitals", value: "value", far: "far" };

/** What just happened. Null while something is on its way, and what was said before stays until then. */
export function situationOf(m: Moment): Situation | null {
  if (m.tab === "code" && m.below === "checks") {
    if (m.checking) return null;
    if (m.checkError) return "outside";
    if (m.report) {
      const { built, passed, diagnostics, log, results } = m.report;
      if (!built) return kindOf(diagnostics, log);
      if (passed) return "passed";
      if (m.again >= 3) return m.hintsLeft ? "stuck" : "stuckWithoutHints";
      const failed = results.find((r) => !r.passed);
      const miss = misses[failed?.miss ?? "far"] ?? "far";
      if (miss === "crashed") return crashOf(failed!.report ?? [], failed!.at);
      if (miss === "exited" && killed(failed!.outcome.exitCode)) return "crashed";
      if (miss === "endless" && /MB of memory/.test(failed!.plain)) return "much";
      const typed = failed?.check.stdin || failed?.check.args?.length;
      return ["value", "far", "lines"].includes(miss) && typed && results.some((r) => r.passed) ? "some" : miss;
    }
  }
  const { state, built, diagnostics, log, report, stopped, exitCode, waits, idle, printed } = m.run;
  if (m.tab === "code" && m.below === "terminal" && state !== "idle") {
    if (state === "failed") return "outside";
    if (state === "building") return null;
    if (state === "running") return waiting(m.run) ? "waits" : m.long ? "long" : null;
    if (!built) return kindOf(diagnostics, log);
    if (stopped === "You stopped it.") return idle && !waits ? "waiting" : "stopped";
    if (stopped) return /MB of memory|into a file/.test(stopped) ? "much" : "endless";
    if (report.length) return crashOf(report, m.run.at);
    if (exitCode) return killed(exitCode) ? "crashed" : "exited";
    if (diagnostics.some((d) => d.severity === "warning")) return "warning";
    return printed ? (m.example ? "example" : "ran") : "silent";
  }
  if (m.example) return "example";
  if (m.days >= 2) return "back";
  return m.tab === "code" ? "writing" : "reading";
}
