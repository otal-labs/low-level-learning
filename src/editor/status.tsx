import { cn } from "cn";
import type { Diagnostic } from "../mygo";
import type { RunState } from "./run";

/** How a run ended, in words for somebody who sees exit codes for the first time. */
export function ending(run: RunState): { text: string; tone: "" | "good" | "bad" } {
  if (run.state === "building") return { text: "Compiling…", tone: "" };
  if (run.state === "running") return { text: "Running", tone: "good" };
  if (run.state === "failed") return { text: run.error, tone: "bad" };
  if (!run.built) return { text: "There is no program yet, so nothing ran", tone: "bad" };
  if (run.stopped === "You stopped it." && run.idle !== null) return { text: run.idle ? "You stopped it while it waited" : "You stopped it while it was busy", tone: "" };
  if (run.stopped) return { text: run.stopped, tone: run.stopped === "You stopped it." ? "" : "bad" };
  if (run.report.length) return { text: /^the assertion/.test(run.report[0]!.message) ? "A failed assertion stopped it" : /^nothing caught/.test(run.report[0]!.message) ? "An exception that nothing caught stopped it" : "It was stopped while it ran", tone: "bad" };
  if (run.exitCode) return { text: `Ended with exit code ${run.exitCode}`, tone: "bad" };
  return { text: run.state === "ended" ? (run.printed ? "Finished" : "Finished, and printed nothing") : "", tone: "" };
}

export function Ending({ run, className }: { run: RunState; className?: string }) {
  const { text, tone } = ending(run);
  return (
    <p role="status" className={cn("text-[13px] select-text", tone === "bad" ? "text-destructive" : "text-muted-foreground", className)}>
      {run.state === "running" && <i className="mr-2 inline-block size-1.5 -translate-y-px animate-pulse rounded-full bg-good" />}
      {text}
    </p>
  );
}

/** For somebody who sees a program that prints nothing and seems stuck. */
export function Reads({ stdin, className }: { stdin?: string; className?: string }) {
  const lines = stdin?.trim().split("\n") ?? [];
  return (
    <p role="status" className={cn("text-[13px] text-muted-foreground", className)}>
      It reads what you type.
      {lines[0] && " Try "}
      {lines[0] && lines.slice(0, 3).map((line, i) => (
        <span key={i}>
          {i > 0 && ", then "}
          <code className="code text-foreground">{line}</code>
        </span>
      ))}
    </p>
  );
}

const severities: Record<string, { name: string; look: string }> = {
  error: { name: "error", look: "text-destructive" },
  warning: { name: "warning", look: "text-warn" },
  note: { name: "note", look: "text-muted-foreground" },
};

/** The messages of the compiler or a sanitizer. With onPick each one leads to its line. */
export function Messages({ list, log, onPick, className }: { list: Diagnostic[]; log?: string; onPick?: (d: Diagnostic) => void; className?: string }) {
  return (
    <div className={cn("code", className)}>
      <ul className="space-y-1">
        {list.map((d, i) => {
          const { name, look } = severities[d.severity] ?? severities.error!;
          const text = (
            <>
              {d.line > 0 && (
                <span className="text-muted-foreground">
                  {d.file}:{d.line}:{d.column}:{" "}
                </span>
              )}
              <span className={look}>{name}: </span>
              {d.message}
            </>
          );
          return (
            <li key={i} className="break-words whitespace-pre-wrap">
              {onPick && d.line > 0 ? (
                <button type="button" onClick={() => onPick(d)} className="-mx-1.5 rounded-md px-1.5 text-left hover:bg-accent">
                  {text}
                </button>
              ) : (
                text
              )}
            </li>
          );
        })}
      </ul>
      {log && <pre className="mt-2 font-[inherit] whitespace-pre-wrap text-muted-foreground">{log}</pre>}
    </div>
  );
}
