import { lazy, Suspense } from "react";
import { waiting } from "../chat/situation";
import { Programs, useNoPrograms } from "../system/system";
import { Messages, Reads } from "./status";
import { about, NoProgram, Verdict } from "./verdict";
import { run, work } from "./work";

const Terminal = lazy(() => import("./terminal"));

/** What a program prints, and what the compiler or a sanitizer says about it. */
export function Output() {
  const { open, scratch } = work.use((w) => w);
  const state = run.now.use((r) => r);
  const none = useNoPrograms();
  const go = (d: { file: string; line: number; column: number }) => work.set({ file: d.file, goTo: { file: d.file, line: d.line, column: d.column } });
  const first = (state.plain && state.at?.line ? state.at : undefined) ?? state.report[0];
  return (
    <section aria-label="Terminal" data-part="terminal" className="flex h-full flex-col bg-sunken [container-type:size]">
      {none && (state.state === "idle" || state.state === "failed") ? (
        <Programs className="fade-y h-full overflow-y-auto px-5 py-3" />
      ) : state.state === "idle" ? (
        <p className="px-5 py-3 text-[13px] text-muted-foreground">Run your program and it prints here.</p>
      ) : state.state === "ended" && !state.built ? (
        <div data-result className="fade-y h-full overflow-y-auto overscroll-contain">
          <NoProgram plain={state.plain} at={state.at} list={state.diagnostics} log={state.log} then="There is no program yet, so nothing ran." onPick={go} />
        </div>
      ) : (
        <div data-result className="flex h-full flex-col">
          {(state.report.length > 0 || (state.exitCode !== 0 && state.plain)) && (
            <div role="status" className="fade-y max-h-[55%] shrink-0 overflow-y-auto border-b px-5 pt-3 pb-3">
              <Verdict html={state.plain || "It was stopped while it ran."} at={first} topic="a program that was stopped" question={about("My program was stopped while it ran", first, `exit code ${state.exitCode}`)} onPick={go}>
                {state.report.length > 0 && <Messages list={state.report} onPick={go} />}
              </Verdict>
            </div>
          )}
          {state.state === "running" && waiting(state) && <Reads stdin={scratch ? undefined : open?.exercise.checks.find((c) => c.stdin)?.stdin} className="shrink-0 px-5 pt-2" />}
          <Suspense>
            <Terminal run={run} onPlace={(file, line, column) => go({ file, line, column })} className="min-h-0 flex-1" />
          </Suspense>
        </div>
      )}
    </section>
  );
}
