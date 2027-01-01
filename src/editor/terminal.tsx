import "@xterm/xterm/css/xterm.css";
import { FitAddon } from "@xterm/addon-fit";
import { type ITheme, Terminal as Xterm } from "@xterm/xterm";
import { cn } from "cn";
import { useEffect, useRef } from "react";
import { app } from "../lib/app";
import { settled } from "../lib/settled";
import { codeColours, value } from "../theme/theme";
import type { Run } from "./run";

/** The sixteen colours that a program can ask for, from those of the page. */
function colours(): ITheme {
  const [text, back, quiet] = [value("foreground"), value("sunken"), value("muted-foreground")];
  const code = codeColours();
  const own = { red: value("destructive"), green: value("good"), yellow: value("warn"), blue: code.function, magenta: code.keyword, cyan: code.type };
  return {
    ...own,
    ...Object.fromEntries(Object.entries(own).map(([name, colour]) => [`bright${name[0]!.toUpperCase()}${name.slice(1)}`, colour])),
    black: value("well"),
    white: quiet,
    brightBlack: quiet,
    brightWhite: text,
    foreground: text,
    background: back,
    cursor: text,
    cursorAccent: back,
    selectionBackground: `${text}30`,
  };
}

/** Shows a run and takes its keys. It fills its place, or is as high as what was printed. */
export default function Terminal({ run, grows, onPlace, className }: { run: Run; grows?: boolean; onPlace?: (file: string, line: number, column: number) => void; className?: string }) {
  const place = useRef<HTMLDivElement>(null);
  const look = app.use((a) => a.look);
  const screen = useRef<Xterm | null>(null);
  const pick = useRef(onPlace);
  pick.current = onPlace;

  useEffect(() => {
    if (screen.current) screen.current.options.theme = colours();
  }, [look]);

  useEffect(() => {
    const node = place.current!;
    let gone = false;
    let clear = () => {};
    // The size of a letter is measured once, so the font has to be there before.
    void document.fonts.load('13px "JetBrains Mono Variable"').then(() => {
      if (gone) return;
      const term = (screen.current = new Xterm({
        fontFamily: '"JetBrains Mono Variable", monospace',
        fontSize: 13,
        lineHeight: 1.35,
        theme: colours(),
        scrollback: 5000,
        rows: grows ? 1 : 10,
        cursorStyle: "bar",
        cursorInactiveStyle: "none",
        screenReaderMode: true,
        // A program picks colours without knowing the ground, and the theme can change after it printed.
        minimumContrastRatio: 4.5,
      }));
      const fit = new FitAddon();
      term.loadAddon(fit);
      term.open(node);
      const size = () => {
        const room = fit.proposeDimensions();
        if (!room || !room.cols) return;
        const { baseY, cursorX, cursorY } = term.buffer.active;
        // The empty line after the last output is only of use while something can be typed there.
        const over = run.now.get().state === "ended" && cursorX === 0;
        const used = baseY + cursorY + 1;
        const rows = grows ? Math.min(16, Math.max(term.rows, used)) : room.rows;
        if (rows !== term.rows || room.cols !== term.cols) term.resize(Math.max(20, room.cols), Math.max(1, rows));
        run.resize(term.cols, term.rows);
        // It is covered, since a terminal always has the line that its cursor is on.
        const line = (node.querySelector(".xterm-screen")?.clientHeight ?? 0) / term.rows;
        node.dataset.used = String(Math.ceil((over && used > 1 ? used - 1 : used) * line) + 28);
        if (grows) node.style.marginBottom = over && used > 1 ? `-${line}px` : "";
        toBeginning();
      };
      // A long message is read from its beginning: the first error of the compiler, or the report behind what the program printed.
      // Somebody who scrolls stays where they are.
      let reading = false;
      const byHand = () => (reading = true);
      node.addEventListener("wheel", byHand, { passive: true });
      node.addEventListener("pointerdown", byHand);
      const toBeginning = () => {
        const { state, built, report } = run.now.get();
        if (reading || state !== "ended" || (built && !report.length)) return;
        const { buffer } = term;
        let at = 0;
        while (built && at < buffer.active.length && !/Sanitizer|runtime error: |Assertion|terminate called/.test(buffer.active.getLine(at)?.translateToString(true) ?? "")) at++;
        if (at < buffer.active.length) term.scrollToLine(built ? Math.max(0, at - 3) : at); // what was printed last is a clue too
      };
      size();
      // For a screen reader it measures every row again, which would hold up each move of a handle.
      const change = settled(size);
      const watch = new ResizeObserver(change);
      watch.observe(node);
      // "main.c:4:29:" at the beginning of a line leads to that place.
      const links = term.registerLinkProvider({
        provideLinks(y, show) {
          const text = term.buffer.active.getLine(y - 1)?.translateToString(true) ?? "";
          const found = pick.current && /^([\w./-]+):(\d+):(\d+)(?=:)/.exec(text);
          if (!found) return show(undefined);
          const [all, file, line, column] = found;
          show([{ text: all, range: { start: { x: 1, y }, end: { x: all.length, y } }, activate: () => pick.current?.(file!, Number(line), Number(column)) }]);
        },
      });
      let typedFor = false;
      const typed = term.onData((data) => {
        typedFor = true;
        run.send(data);
      });
      const hide = run.show({
        write: (data) => term.write(data, () => (grows ? size() : toBeginning())),
        clear: () => {
          reading = false;
          term.reset();
          if (grows) term.resize(term.cols, 1);
        },
      });
      const busy = () => ["building", "running"].includes(run.now.get().state);
      // Ctrl+Enter, Ctrl+Shift+Enter, Ctrl+K and F6 are the page's, wherever the cursor is, and Tab is once no program can get it.
      term.attachCustomKeyEventHandler((e) => !((["Enter", "k"].includes(e.key) && (e.ctrlKey || e.metaKey)) || e.key === "F6" || (e.key === "Tab" && !busy())));
      // What is typed for a program must reach nothing else: not a button, and not the code. So the terminal has the cursor from the
      // start and keeps it at the end. Only a run that nobody typed for gives it back to the text it was started from.
      let before: HTMLElement | null = null;
      let last = "";
      const follow = () => {
        const { waits, state } = run.now.get();
        term.options.disableStdin = !busy(); // a key would also take the page to the end of a long message
        if (state !== last) term.write(busy() ? "\x1b[?25h" : "\x1b[?25l"); // a cursor says that something can be typed
        if (busy() && !["building", "running"].includes(last)) {
          const from = document.activeElement;
          typedFor = false;
          before = from instanceof HTMLElement && from.closest(".monaco-editor, #message") ? from : null;
          term.focus();
        }
        if (waits) typedFor = true;
        if (state === "ended" && last !== "ended") {
          term.write("", size);
          if (!typedFor && before?.isConnected && term.element?.contains(document.activeElement)) before.focus({ preventScroll: true });
        }
        last = state;
      };
      const wait = run.now.on(follow);
      follow();
      clear = () => {
        wait();
        node.removeEventListener("wheel", byHand);
        node.removeEventListener("pointerdown", byHand);
        hide();
        typed.dispose();
        links.dispose();
        watch.disconnect();
        change.cancel();
        term.dispose();
        screen.current = null;
      };
    });
    return () => {
      gone = true;
      clear();
    };
  }, [run, grows]);

  return <div ref={place} role="group" aria-label="Terminal. F6 leaves it." className={cn("min-w-0 overflow-hidden bg-sunken", className)} />;
}
