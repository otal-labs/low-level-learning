import { Channel, Source } from "mygo-runtime";
import { type Diagnostic, type Program, type RunEvent, Runner, type Terminal } from "../mygo";
import { store, words } from "../lib/store";
import { codeColours } from "../theme/theme";

export interface RunState {
  /** Counts the programs started, to tell one from the next. */
  turn: number;
  state: "idle" | "building" | "running" | "ended" | "failed";
  /** Built is false after a program that did not compile. */
  built: boolean;
  diagnostics: Diagnostic[];
  log: string;
  /** Plain says what went wrong in one sentence. */
  plain: string;
  /** The message that plain is about. */
  at: Diagnostic | null;
  exitCode: number;
  report: Diagnostic[];
  stopped: string;
  error: string;
  /** Waits is true once it was seen waiting for somebody to type. */
  waits: boolean;
  /** Whether it did next to nothing in the last second, and null before that is known. */
  idle: boolean | null;
  /** Printed is true once there is something for a terminal to show. */
  printed: boolean;
}

const idle: RunState = { turn: 0, state: "idle", built: true, diagnostics: [], log: "", plain: "", at: null, exitCode: 0, report: [], stopped: "", error: "", waits: false, idle: null, printed: false };

/** What is kept of the output for a terminal that is opened later, and for the tutor. */
const kept = 512 * 1024;

const bytes = (base64: string) => Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));

const escapes = /\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07|\r/g;

/** A program that is compiled and run in a terminal. It goes on while no terminal shows it. */
export function createRun() {
  const now = store<RunState>(idle);
  const screens = new Set<{ write(data: Uint8Array): void; clear(): void }>();
  let output: Uint8Array[] = [];
  let size = { cols: 80, rows: 24 };
  let source: Source<Terminal> | null = null;
  let stopping: AbortController | null = null;
  let watchers = 0;

  const send = (data: string) => {
    source?.send({ data, ...size }).catch(() => {
      // The program ended while the key was on its way.
    });
  };

  return {
    now,
    async start(program: Omit<Program, "colours">) {
      stopping?.abort();
      const mine = (stopping = new AbortController());
      const input = (source = new Source<Terminal>());
      output = [];
      for (const screen of screens) screen.clear();
      now.set(({ turn }) => ({ ...idle, turn: turn + 1, state: "building" }));
      const events = new Channel<RunEvent>((e) => {
        if (stopping !== mine) return;
        if (e.kind === "built") {
          now.set({ state: e.ok ? "running" : "ended", built: e.ok, diagnostics: e.diagnostics ?? [], log: e.log, plain: e.plain, at: e.at });
          if (e.ok) send("");
        } else if (e.kind === "waits") {
          now.set({ waits: true });
        } else if (e.kind === "idle") {
          now.set({ idle: e.ok });
        } else if (e.kind === "output") {
          const data = bytes(e.data);
          output.push(data);
          while (output.length > 1 && output.reduce((n, b) => n + b.length, 0) > kept) output.shift();
          if (!now.get().printed) now.set({ printed: true });
          for (const screen of screens) screen.write(data);
        } else {
          now.set({ state: "ended", exitCode: e.exitCode, report: e.report ?? [], stopped: e.stopped, plain: e.plain, at: e.at });
        }
      });
      try {
        await Runner.run.with({ signal: mine.signal })({ ...program, colours: codeColours() }, input, events);
        if (stopping === mine && now.get().state !== "ended") now.set({ state: "ended" });
      } catch (err) {
        if (stopping !== mine) return;
        now.set(mine.signal.aborted ? { state: "ended", stopped: "You stopped it." } : { state: "failed", error: words(err) });
      } finally {
        input.close();
      }
    },
    stop: () => stopping?.abort(),
    /** For what shows the run: it ends when nothing does any more. A page that is only laid out anew shows it again at once. */
    watch() {
      watchers++;
      return () => {
        watchers--;
        setTimeout(() => watchers || stopping?.abort());
      };
    },
    /** Stops it and forgets it, for a place that goes on to another program. */
    clear() {
      stopping?.abort();
      stopping = null;
      output = [];
      now.set(({ turn }) => ({ ...idle, turn }));
    },
    send,
    resize(cols: number, rows: number) {
      if (cols === size.cols && rows === size.rows) return;
      size = { cols, rows };
      if (now.get().state === "running") send("");
    },
    /** Shows the output on a screen, first what came before it was there. */
    show(screen: { write(data: Uint8Array): void; clear(): void }) {
      for (const data of output) screen.write(data);
      screens.add(screen);
      return () => void screens.delete(screen);
    },
    /** The end of what was printed, as text. */
    text() {
      const decoder = new TextDecoder();
      return output.map((data) => decoder.decode(data, { stream: true })).join("").replace(escapes, "").slice(-6000);
    },
  };
}

export type Run = ReturnType<typeof createRun>;
