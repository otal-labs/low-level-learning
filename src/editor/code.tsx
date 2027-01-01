import { cn } from "cn";
import { ChevronRight, Eraser, FlaskConical, Play, Square, X } from "lucide-react";
import { lazy, type ReactNode, Suspense, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Blocks } from "../lesson/blocks";
import { Hints } from "../lesson/hints";
import { Line } from "../lesson/quiz";
import type { Diagnostic, OpenLesson } from "../mygo";
import { arrows } from "../lib/arrows";
import { Hint } from "../shell/hint";
import { useVisible } from "../shell/layout";
import { Strip } from "../shell/strip";
import { Says } from "../chat/says";
import { useKept } from "../lib/kept";
import { HistoryButton } from "../history/history";
import { languageNames } from "../lib/app";
import { bringBack, checkWork, closeScratch, fileOrder, placeOf, reset, run, runWork, stopCheck, work } from "./work";
import { ctrl } from "../lib/keys";

const Editor = lazy(() => import("./monaco"));

/** The task and the code. */
export function Code() {
  const { open, files, scratch, file, below, report, ran, checked } = work.use((w) => w);
  const state = run.now.use((r) => r);
  const shown = scratch?.files ?? files;
  const name = scratch ? `example ${scratch.id}` : `${open?.lesson.id}.${open?.language}`;
  const marks = useMemo(
    (): Diagnostic[] => (below === "checks" ? (report?.diagnostics ?? []) : [...state.diagnostics, ...state.report]),
    [below, report, state.diagnostics, state.report],
  );
  const tabs = fileOrder(shown);
  const wrong = (f: string) => marks.some((d) => d.file === f && d.severity === "error") && <i role="img" aria-label="has an error" className="ml-1.5 inline-block size-1.5 rounded-full bg-destructive align-middle" />;
  const place = useRef<HTMLDivElement>(null);
  const [wide, setWide] = useState(false);
  const [height, setHeight] = useState(0);
  useLayoutEffect(() => {
    const node = place.current!;
    const watch = new ResizeObserver(() => {
      if (!node.clientWidth) return;
      setWide((was) => node.clientWidth >= (was ? 860 : 900));
      setHeight(node.clientHeight);
    });
    watch.observe(node);
    return () => watch.disconnect();
  }, []);
  // The lesson beside it ends with the task.
  const task = !useVisible("lesson") && !scratch && open;
  return (
    <div ref={place} className={cn("flex h-full", wide && task ? "flex-row" : "flex-col")}>
      {task && <Task key={placeOf(open)} open={open} beside={wide} height={height} />}
      <section aria-label="Code" data-part="code" className="flex min-h-0 min-w-0 flex-1 basis-0 flex-col">
        {scratch && (
          <div className="flex items-center gap-2 border-b py-1.5 pr-2 pl-5 text-[13px] text-muted-foreground">
            <span className="min-w-0 flex-1 truncate">An example from “{scratch.title}”, not saved</span>
            <Button size="pill-sm" variant="ghost" onClick={closeScratch}>
              <X data-icon="inline-start" /> {open ? "Back to your code" : "Close"}
            </Button>
          </div>
        )}
        {tabs.length > 1 && (
          <Strip name="files" chosen={file} all={tabs.map((f) => ({ id: f, label: <span className="font-mono text-[13px]">{f}{wrong(f)}</span> }))} onPick={(f) => work.set({ file: f })} onClosed={() => work.set({ goTo: { file: work.get().file, line: 0, column: 0 } })} className="h-9">
          <div role="tablist" onKeyDown={arrows} aria-label="Files" className="flex h-full gap-5 px-5">
            {tabs.map((f) => (
              <button
                key={f}
                type="button"
                role="tab"
                aria-selected={f === file}
                onClick={() => work.set({ file: f })}
                className={cn("h-full shrink-0 border-b-2 border-transparent pt-0.5 font-mono text-[13px] text-muted-foreground transition-colors duration-100 hover:text-foreground", f === file && "border-foreground/60 text-foreground")}
              >
                {f}
                {wrong(f)}
              </button>
            ))}
          </div>
          </Strip>
        )}
        <div className="min-h-0 flex-1">
          <Suspense>
            <Editor name={name} files={shown} file={tabs.includes(file) ? file : (tabs[0] ?? "")} messages={marks} about={below === "checks" ? checked : ran} />
          </Suspense>
        </div>
      </section>
    </div>
  );
}

/** What can be done with the code, at the end of its tabs. */
export function CodeTools() {
  const { open, scratch, checking, saving } = work.use((w) => w);
  const state = run.now.use((r) => r);
  const busy = state.state === "building" || state.state === "running";
  const word = "hidden @min-[380px]:inline";
  return (
    <>
      {saving === "failed" && <span className="shrink-0 px-2 text-[13px] text-destructive">Not saved</span>}
      {!scratch && open && <HistoryButton of={{ memoryId: "", lessonId: open.lesson.id, language: open.language }} name={`${open.lesson.title}, ${languageNames[open.language]}`} onBack={(v) => bringBack(v.id)} />}
      {!scratch && <Reset />}
      <Hint label={busy ? "Stop it" : "Run"} keys={busy ? undefined : `${ctrl} Enter`}>
        <Button size="pill-sm" variant={scratch ? "default" : "secondary"} className="h-7 @min-[380px]:w-[72px]" onClick={(e) => (busy ? run.stop() : (e.currentTarget.blur(), runWork()))}>
          {busy ? <Square data-icon="inline-start" className="fill-current" /> : <Play data-icon="inline-start" className="fill-current" />}
          <span className={word}>{busy ? "Stop" : "Run"}</span>
        </Button>
      </Hint>
      {!scratch && (
        <Hint label={checking ? "Stop checking" : "Check"} keys={checking ? undefined : `${ctrl} Shift Enter`}>
          <Button size="pill-sm" className="ml-0.5 h-7 @min-[380px]:w-[84px]" onClick={() => (checking ? stopCheck() : void checkWork())}>
            {checking ? <Square data-icon="inline-start" className="fill-current" /> : <FlaskConical data-icon="inline-start" />}
            <span className={word}>{checking ? "Stop" : "Check"}</span>
          </Button>
        </Hint>
      )}
    </>
  );
}

/** The task stands above the code and folds away, or beside it where there is room. */
function Task({ open, beside, height }: { open: OpenLesson; beside: boolean; height: number }) {
  const [terminal, checks] = [useVisible("terminal"), useVisible("checks")];
  const below = terminal || checks;
  // The tutor speaks in the chat, or here when that is out of sight.
  const says = !useVisible("chat");
  const [wanted, setShown] = useKept("task", () => !below);
  // In a low panel the task is there instead of the code, and only when somebody asks for it.
  const low = height > 0 && height < 300;
  const [byHand, setByHand] = useState(false);
  const shown = wanted && (!low || byHand);
  const room = Math.min(height * 0.42, height - 190);
  // Kept too: behind the lesson it is not there to see that a result came.
  const [had, setHad] = useKept("task had a result", () => below);
  // The output needs the room, and the task is one click away.
  useEffect(() => {
    if (below && !had) setShown(false);
    if (below !== had) setHad(below);
  }, [below]);
  const text = (
    <div className="max-w-[644px]">
      <Blocks task blocks={open.task} title={open.lesson.title} className="[&_.prose]:text-sm" />
      <Hints open={open} className="mt-5" />
    </div>
  );
  if (beside)
    return (
      <section aria-label="Task" className={cn("fade-y flex w-[36%] shrink-0 flex-col overflow-y-auto overscroll-contain border-r px-5", !says && "pb-6")}>
        <h2 className="flex min-h-11 items-center text-sm font-[560]">
          <Line html={open.title} />
        </h2>
        {text}
        {says && (
          <div className="mt-auto pt-6 pb-5">
            <Says quiet className="border-t pt-3" />
          </div>
        )}
      </section>
    );
  return (
    <section aria-label="Task" className={cn("flex flex-col border-b", low && shown ? "min-h-0 flex-1" : "shrink-0")}>
      <button type="button" aria-expanded={shown} onClick={() => (setShown(!shown), setByHand(!shown))} className="flex h-11 w-full shrink-0 items-center gap-2 pr-4 pl-5 text-left text-sm decoration-ring/60 underline-offset-4 hover:underline">
        <span className="font-[560]"><Line html={open.title} /></span>
        <ChevronRight className={cn("size-3.5 text-muted-foreground transition-transform duration-150", shown && "rotate-90")} />
      </button>
      {shown && <Cut room={low ? Infinity : room}>{text}</Cut>}
    </section>
  );
}

/** The beginning of the task, as much as there is room for. It fades where it goes on, and it does not end inside of an output. */
function Cut({ room, children }: { room: number; children: ReactNode }) {
  const place = useRef<HTMLDivElement>(null);
  const [look, setLook] = useState({ height: 0, more: false });
  useLayoutEffect(() => {
    const node = place.current!;
    const fit = () => {
      const top = node.getBoundingClientRect().top - node.scrollTop;
      let height = Math.min(room, node.scrollHeight);
      for (const block of node.querySelectorAll("[role=group], pre")) {
        const box = block.getBoundingClientRect();
        const [from, to] = [box.top - top, box.bottom - top];
        if (from < height && to > height) height = to < height * 1.3 ? to + 20 : from > 80 ? from - 8 : height;
      }
      setLook({ height: Math.round(height), more: node.scrollTop + height < node.scrollHeight - 24 });
    };
    fit();
    const watch = new ResizeObserver(fit);
    watch.observe(node.firstElementChild!);
    node.addEventListener("scroll", fit, { passive: true });
    return () => {
      watch.disconnect();
      node.removeEventListener("scroll", fit);
    };
  }, [room]);
  return (
    <div ref={place} className={cn("min-h-0 overflow-y-auto overscroll-contain px-5", look.more && "fade-end [--fade:40px]")} style={{ maxHeight: room === Infinity ? undefined : look.height || room }}>
      <div className="pb-5">{children}</div>
    </div>
  );
}

function Reset() {
  return (
    <AlertDialog>
      <Hint label="Start over">
        <AlertDialogTrigger asChild>
          <Button variant="ghost" size="icon-pill" aria-label="Start over" className="mr-1 text-muted-foreground">
            <Eraser className="size-[15px]" />
          </Button>
        </AlertDialogTrigger>
      </Hint>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Start this exercise over?</AlertDialogTitle>
          <AlertDialogDescription>The code the exercise began with comes back. What you wrote stays in the history.</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep my code</AlertDialogCancel>
          <AlertDialogAction onClick={() => void reset()}>
            Start over
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
