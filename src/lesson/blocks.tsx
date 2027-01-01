import { cn } from "cn";
import { Check, Copy, Play, Square, SquareArrowOutUpRight } from "lucide-react";
import { lazy, memo, Suspense, useEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { waiting } from "../chat/situation";
import { createRun } from "../editor/run";
import { Ending, Messages, Reads } from "../editor/status";
import { openScratch } from "../editor/work";
import { useKept } from "../lib/kept";
import type { Block, Language } from "../mygo";
import { Hint } from "../shell/hint";
import { useScrollKeys } from "./keys";
import { hanging, linesOfHtml } from "./lines";
import { Memory } from "./memory";
import { Line, Quiz } from "./quiz";

const Terminal = lazy(() => import("../editor/terminal"));

const names: Record<string, string> = { c: "C", h: "C", cpp: "C++", hpp: "C++", cmake: "CMake", make: "Make", makefile: "Make", sh: "In a terminal", bash: "In a terminal", console: "In a terminal", asm: "Assembly", gas: "Assembly", nasm: "Assembly" };
// Said after a run: the text may ask what will happen.
const meant: Record<string, string> = { fails: "It is meant not to compile", crash: "It is meant to stop with an error" };

interface Piece {
  block: Block;
  input?: Block;
  output?: Block;
  message?: Block;
}

/** A program with what the text gives for it: its input, its output, or what the compiler says about it. */
function pieces(blocks: Block[]): Piece[] {
  const all: Piece[] = [];
  for (const block of blocks) {
    const last = all.at(-1);
    if (last?.block.expect && block.kind === "code" && (block.language === "input" || block.language === "output")) last[block.language] = block;
    else if (last && (last.block.expect === "fails" || last.block.expect === "crash") && !last.message && block.kind === "message") last.message = block;
    else all.push({ block });
  }
  return all;
}

/** A text from Go: a lesson, a task or an answer. While it arrives only its last blocks are new objects, so the others stay as they are. */
export function Blocks({ blocks, title, chat, task, arriving, className }: { blocks: Block[]; title: string; chat?: boolean; task?: boolean; arriving?: boolean; className?: string }) {
  const list = useMemo(() => pieces(blocks), [blocks]);
  // A card arrives as a piece of JSON, which nobody wants to watch.
  const last = list.at(-1)?.block;
  const coming = arriving && last && last.kind !== "text" && (last.language === "json" || !last.code.trim()) && !last.quiz && !last.memory;
  return (
    <div className={cn("space-y-6", className)}>
      {list.map((piece, i) =>
        coming && piece.block === last ? <Coming key={i} /> : <Part key={i} {...piece} name={`${task ? "task" : "text"} ${i}`} title={title} chat={chat} task={task} />,
      )}
      {arriving && !coming && (
        <p className="flex h-5 items-center">
          <Waiting />
        </p>
      )}
    </div>
  );
}

/** As wide as the card will be. */
function Coming() {
  return (
    <div className="flex h-28 items-center justify-center rounded-2xl bg-sunken">
      <Waiting />
    </div>
  );
}

/** Four cells of memory, one after the other. */
export function Waiting() {
  return (
    <span aria-hidden className="waiting flex gap-1">
      {[0, 1, 2, 3].map((i) => (
        <i key={i} className="h-3 w-[7px] rounded-[2.5px] bg-foreground/70" style={{ animationDelay: `${i * 130}ms` }} />
      ))}
    </span>
  );
}

const Part = memo(function Part({ task, ...piece }: Piece & { name: string; title: string; chat?: boolean; task?: boolean }) {
  const { block } = piece;
  if (block.kind === "quiz" && block.quiz) return <Quiz card={block.quiz} name={piece.name} />;
  if (block.kind === "memory" && block.memory) return <Memory card={block.memory} />;
  if (block.kind === "code") return <Code {...piece} />;
  if (block.kind === "message") return <Message block={block} className="rounded-2xl" />;
  if (block.kind === "drawing") return <Drawing block={block} filled={task} />;
  if (block.kind === "remember") return <Remember html={block.html} />;
  return <div className="prose" dangerouslySetInnerHTML={{ __html: block.html }} />;
});

/** What a compiler or a sanitizer says. It is one long line at times, and wraps. */
function Message({ block, className }: { block: Block; className?: string }) {
  const { code } = block;
  const label = /Sanitizer|Assertion|runtime error|terminate called|^\s*#\d/m.test(code) ? "It stops with" : /\bld: |undefined reference|collect2/.test(code) ? "The linker says" : "The compiler says";
  const mild = label === "The compiler says" && !/\berror: /.test(code) && /\bwarning: /.test(code);
  return (
    <div className={cn("px-5 py-3.5", mild ? "bg-warn/10" : "bg-destructive/7", className)}>
      <p className="mb-1.5 text-[13px] text-muted-foreground">{label}</p>
      {/* A line that wraps goes on a little further in. */}
      <div className="code">
        {block.html.trimEnd().split("\n").map((line, i) => (
          <div key={i} className="min-h-[1lh] pl-[4ch] -indent-[4ch] break-words whitespace-pre-wrap" dangerouslySetInnerHTML={{ __html: line }} />
        ))}
      </div>
    </div>
  );
}

/** A picture made of letters, as wide as it is, in an outline like the drawings of memory. In a task it is what a program has to print. */
function Drawing({ block, filled }: { block: Block; filled?: boolean }) {
  const scroller = useScrollKeys();
  return (
    <div className={cn("w-fit max-w-full min-w-[min(15rem,100%)] rounded-lg bg-sunken")}>
      <div ref={scroller} role="group" aria-label={filled ? "Example" : "Drawing"} className="fade-x overflow-x-auto px-5 py-4">
        <pre className="code w-max" dangerouslySetInnerHTML={{ __html: block.html }} />
      </div>
    </div>
  );
}

/** The lines to come back for. */
function Remember({ html }: { html: string }) {
  return (
    <section aria-label="Remember" className="remember mt-12! border-t border-foreground pt-4">
      <h2 className="mb-1 text-[19px] font-[620] tracking-[-0.012em]">Remember</h2>
      <div className="prose" dangerouslySetInnerHTML={{ __html: html }} />
    </section>
  );
}

function Code({ block, input, output, message, name, title, chat }: Piece & { name: string; title: string; chat?: boolean }) {
  const { language, expect, code } = block;
  const [run] = useKept(`${name} run`, createRun);
  const state = run.now.use((r) => r);
  const [shown, setShown] = useKept(`${name} output`, () => false);
  useEffect(() => run.watch(), [run]);
  const programs = language === "c" || language === "cpp";
  // A lesson says what can be run. A tutor may forget to, and a whole program is easy to tell.
  const runs = programs && (["run", "fails", "crash"].includes(expect) || (!!chat && /\bmain\s*\(/.test(code)));
  const files = { [language === "cpp" ? "main.cpp" : "main.c"]: code };
  const busy = state.state === "building" || state.state === "running";
  const lines = [...state.diagnostics.filter((d) => d.severity === "error"), ...state.report].filter((d) => d.line > 0);
  const bare = !names[language];

  return (
    <figure className="group/code overflow-hidden rounded-2xl bg-sunken">
      {!bare && (
        <figcaption className="flex h-11 items-center gap-1 pr-2 pl-5 text-[13px] text-muted-foreground">
          <span>{names[language]}</span>
          <span className="flex-1" />
          <CopyButton text={code} />
          {runs && (
            <Hint label="Open in the editor">
              <Button variant="ghost" size="icon-pill" aria-label="Open in the editor" className="text-muted-foreground" onClick={() => openScratch({ title, language: language as Language, files })}>
                <SquareArrowOutUpRight className="size-[15px]" />
              </Button>
            </Hint>
          )}
          {runs && (
            <Button
              size="pill-sm"
              variant="outline"
              className="ml-1 w-[76px]"
              onClick={(e) => (busy ? run.stop() : (e.currentTarget.blur(), void run.start({ lessonId: "", language: language as Language, files, build: "", sanitizer: "" })))}
            >
              {busy ? <Square data-icon="inline-start" className="fill-current" /> : <Play data-icon="inline-start" className="fill-current" />}
              {busy ? "Stop" : "Run"}
            </Button>
          )}
        </figcaption>
      )}
      {bare ? (
        <Plain code={code} />
      ) : (
        <pre role="group" aria-label={names[language]} className="code chroma pt-1 pb-4 !leading-[21px]">
          <code>
            {linesOfHtml(block.html).map((line, i) => (
              <span key={i} className={cn("block min-h-[21px] pr-3 pl-5", lines.some((d) => (d.markLine || d.line) === i + 1) && "line-error")}>
                <span className="block wrap-anywhere whitespace-pre-wrap" style={hanging(line)} dangerouslySetInnerHTML={{ __html: line || "\n" }} />
              </span>
            ))}
          </code>
        </pre>
      )}
      {state.state === "running" && (input ? state.idle !== false : waiting(state)) && <Reads stdin={input?.code} className="border-t px-5 py-2.5" />}
      {state.state !== "idle" && (
        <div className="border-t">
          <Suspense>{(state.printed || busy) && <Terminal run={run} grows />}</Suspense>
          {state.report.length > 0 && <Messages className="px-5 py-3" list={state.report} />}
          {!state.built && state.plain && (
            <p className="relative px-5 pb-2 text-[15px] leading-relaxed select-text">
              <Line html={state.plain} />
            </p>
          )}
          <Ending run={state} className="relative px-5 pt-1 pb-3 first:pt-3" />
          {meant[expect] && state.state === "ended" && <p className="-mt-2 px-5 pb-3 text-[13px] text-muted-foreground">{meant[expect]}</p>}
        </div>
      )}
      {output && state.state === "idle" && (
        <div className="flex min-h-11 items-start border-t px-5 py-2.5 text-[13px]">
          {shown ? (
            <>
              <span className="w-14 shrink-0 leading-[21px] text-muted-foreground">Prints</span>
              <pre className="code min-w-0 flex-1 overflow-x-auto">{output.code}</pre>
            </>
          ) : (
            <button type="button" onClick={() => setShown(true)} className="rounded-md leading-[21px] text-muted-foreground underline decoration-ring/60 underline-offset-4 transition-colors duration-100 hover:text-foreground">
              Show what it prints
            </button>
          )}
        </div>
      )}
      {message && state.state === "idle" && <Message block={message} className="border-t" />}
    </figure>
  );
}

/** A table, or the output of something: its columns count, so it may scroll and does not wrap. */
function Plain({ code }: { code: string }) {
  const scroller = useScrollKeys();
  return (
    <div ref={scroller} role="group" aria-label="Text" className="fade-x overflow-x-auto py-4">
      <pre className="code w-max min-w-full pr-3 pl-5 !leading-[21px]">{code}</pre>
    </div>
  );
}

export function CopyButton({ text, label = "Copy" }: { text: string; label?: string }) {
  const [copied, setCopied] = useState(false);
  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 1500);
    return () => clearTimeout(timer);
  }, [copied]);
  return (
    <Hint label={copied ? "Copied" : label}>
      <Button variant="ghost" size="icon-pill" aria-label={copied ? "Copied" : label} className="text-muted-foreground" onClick={() => void navigator.clipboard.writeText(text).then(() => setCopied(true), () => {})}>
        {copied ? <Check className="size-[15px] text-good" /> : <Copy className="size-[15px]" />}
      </Button>
    </Hint>
  );
}
