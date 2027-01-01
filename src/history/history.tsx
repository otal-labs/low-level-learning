import { cn } from "cn";
import { ArrowLeft, Check, Clock, UnfoldVertical } from "lucide-react";
import { type KeyboardEvent, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { flush } from "../editor/work";
import { complain } from "../lib/app";
import { words } from "../lib/store";
import { type Comparison as Compared, type DiffLine, type DiffPart, History, type HistoryOf, type How, type Version } from "../mygo";
import { Hint } from "../shell/hint";
import { hanging } from "../lesson/lines";
import { Line as Words } from "../lesson/quiz";
import { Segments } from "../theme/segments";
import { beside, fold } from "./compare";

const happened: Record<How, string> = { wrote: "Written", ran: "Ran", checked: "Checked", reset: "Started over", back: "Brought back", was: "At first", made: "Made", changed: "Changed", deleted: "Deleted" };
const nameOf = (v: Version) => v.name || (v.passed ? "Passed" : happened[v.how]);

/** When it was, as somebody would say it. Empty for what is not known. */
export function when(at: string) {
  const date = new Date(at);
  if (date.getFullYear() < 2000) return "";
  const day = new Date();
  const time = date.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
  if (date.toDateString() === day.toDateString()) return `Today, ${time}`;
  day.setDate(day.getDate() - 1);
  if (date.toDateString() === day.toDateString()) return `Yesterday, ${time}`;
  return `${date.toLocaleDateString("en-GB", { day: "numeric", month: "short", year: date.getFullYear() === day.getFullYear() ? undefined : "numeric" })}, ${time}`;
}

interface Props {
  of: HistoryOf;
  name: string;
  /** Brings a version back. The dialog closes when that worked. */
  onBack: (version: Version) => Promise<void>;
  className?: string;
}

/** The clock that stands for a history. */
export const HistoryClock = ({ name, className, onClick }: { name: string; className?: string; onClick: () => void }) => (
  <Hint label="History">
    <Button type="button" variant="ghost" size="icon-pill" aria-label={`History of ${name}`} className={cn("text-muted-foreground", className)} onClick={onClick}>
      <Clock className="size-[15px]" />
    </Button>
  </Hint>
);

/** Opens the history of code. That of a memory stands in the settings. */
export function HistoryButton({ className, ...props }: Props) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <HistoryClock name={props.name} className={className} onClick={() => setOpen(true)} />
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="top-[max(24px,calc(50vh-310px))] flex h-[min(620px,calc(100vh-48px))] w-[min(1180px,calc(100vw-48px))] max-w-none translate-y-0 flex-col gap-0 overflow-hidden rounded-3xl p-0 sm:max-w-none [&>[data-slot=dialog-close]]:top-[23px] [&>[data-slot=dialog-close]]:right-[14px]">
          <Versions {...props} onClose={() => setOpen(false)} />
        </DialogContent>
      </Dialog>
    </>
  );
}

const views = [
  { id: "changed", name: "What changed" },
  { id: "whole", name: "Whole file" },
] as const;

/** All versions and what changed in each. Inside of the settings it has a way back to them. */
export function Versions({ of, name, onBack, onClose, inside }: Props & { onClose: () => void; inside?: boolean }) {
  const [Name, About] = inside ? (["h2", "p"] as const) : ([DialogTitle, DialogDescription] as const);
  const [list, setList] = useState<Version[] | null>(null);
  const [error, setError] = useState("");
  const [id, setId] = useState(0);
  const [parts, setParts] = useState<({ id: number } & Compared) | null>(null);
  const [whole, setWhole] = useState(false);
  const [busy, setBusy] = useState(false);
  const { memoryId, lessonId, language } = of;

  useEffect(() => {
    // What was typed a moment ago belongs to what there is now.
    (memoryId ? Promise.resolve() : flush()).then(() => History.list({ memoryId, lessonId, language })).then(
      (all) => {
        setList(all ?? []);
        setId(all?.[0]?.id ?? 0);
      },
      (err) => setError(words(err)),
    );
  }, [memoryId, lessonId, language]);
  const picked = list?.find((v) => v.id === id);
  useEffect(() => {
    if (!picked) return;
    let gone = false;
    History.compare({ memoryId, lessonId, language }, picked.id).then(
      (all) => !gone && setParts({ id: picked.id, ...all }),
      (err) => !gone && setError(words(err)),
    );
    return () => void (gone = true);
  }, [picked, memoryId, lessonId, language]);

  const right = list?.find((v) => v.passed);
  const back = async (version: Version) => {
    setBusy(true);
    try {
      await onBack(version);
      onClose();
    } catch (err) {
      complain(err);
    }
    setBusy(false);
  };
  // A memory that is deleted is not in use, so its last version can come back too.
  const inUse = picked?.now && picked.how !== "deleted";
  return (
    <>
      <header className="flex shrink-0 flex-wrap items-center gap-x-6 gap-y-2 border-b py-4 pr-16 pl-6">
        {inside && (
          <Hint label="Back to the memories">
            <Button variant="ghost" size="icon-pill" aria-label="Back to the memories" className="-mr-3 -ml-2 text-muted-foreground" onClick={onClose}>
              <ArrowLeft />
            </Button>
          </Hint>
        )}
        <div className="min-w-0 flex-1">
          <Name className="text-[17px] leading-6 font-[620] tracking-[-0.01em]">History</Name>
          <About className="truncate text-[13px] text-muted-foreground">{name}</About>
        </div>
        {!!list?.length && (
          <Segments label="What to show" all={memoryId ? [views[0], { id: "whole", name: "Whole memory" }] : views} value={whole ? "whole" : "changed"} onChange={(v) => setWhole(v === "whole")} />
        )}
      </header>
      {error && <p role="alert" className="p-6 text-sm text-destructive select-text">{error}</p>}
      {!list && !error && <Comparing />}
      {list && !list.length && !error && (
        <p className="m-auto max-w-[46ch] p-6 text-center text-sm leading-relaxed text-muted-foreground">
          {memoryId ? "This memory was never changed. Once it is, you find here what it was before." : "Nothing yet. What you write is kept here when you run or check it, when you start over, and when you leave it alone for a while."}
        </p>
      )}
      {picked && list && (
        <>
          <div className="flex min-h-0 flex-1">
            <div className="fade-y min-w-0 flex-1 overflow-y-auto overscroll-contain" tabIndex={0} role="region" aria-label={`${nameOf(picked)}, ${when(picked.at)}`}>
              {parts?.id === picked.id ? (
                <Comparison key={picked.id} says={parts.says} parts={parts.parts ?? []} whole={whole || picked.how === "was"} code={!memoryId} first={picked === list.at(-1)} />
              ) : (
                !error && <Comparing key={picked.id} />
              )}
            </div>
            <List list={list} id={id} code={!memoryId} onPick={setId} />
          </div>
          <footer className="flex min-h-14 shrink-0 items-center gap-4 border-t px-6 py-2.5">
            <p className="min-w-0 flex-1 text-[13px] text-muted-foreground">{inUse ? "This is what you have now." : list[0]?.how === "deleted" ? "It is deleted, and can come back." : "What you have now stays in the history too."}</p>
            {right && right !== picked && (
              <Button size="pill-sm" variant="ghost" onClick={() => setId(right.id)}>
                <Check data-icon="inline-start" className="text-good" /> Show what passed
              </Button>
            )}
            {!inUse && (
              <Button size="pill-sm" disabled={busy} onClick={() => void back(picked)}>
                Bring this back
              </Button>
            )}
          </footer>
        </>
      )}
    </>
  );
}

/** Stands where the comparison will be, and is seen only when that takes longer than a moment. */
function Comparing() {
  return <p role="status" className="animate-in px-6 py-5 text-sm text-muted-foreground delay-300 duration-150 fill-mode-both fade-in-0">Comparing the versions…</p>;
}

function List({ list, id, code, onPick }: { list: Version[]; id: number; code: boolean; onPick: (id: number) => void }) {
  const place = useRef<HTMLUListElement>(null);
  // The arrows work from the start.
  useEffect(() => void place.current?.querySelector<HTMLElement>("button")?.focus({ preventScroll: true }), []);
  const move = (e: KeyboardEvent) => {
    const at = list.findIndex((v) => v.id === id);
    const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: list.length - 1 }[e.key];
    if (to === undefined || !list[to]) return;
    e.preventDefault();
    onPick(list[to].id);
    place.current?.querySelectorAll<HTMLElement>("button")[to]?.focus();
  };
  return (
    <nav aria-label="Versions" className="w-[232px] shrink-0 border-l bg-frame dark:bg-[color-mix(in_srgb,var(--popover),#000_14%)]">
      <div className="fade-y h-full overflow-y-auto overscroll-contain p-2">
      <ul ref={place} onKeyDown={move}>
        {list.map((v) => (
          <li key={v.id}>
            <button
              type="button"
              aria-current={v.id === id}
              tabIndex={v.id === id ? 0 : -1}
              onClick={() => onPick(v.id)}
              className={cn("block w-full rounded-lg px-3 py-2 text-left transition-colors duration-100 hover:bg-accent", v.id === id && "chosen")}
            >
              <span className="flex items-baseline gap-2 text-sm">
                <span className={cn("min-w-0 flex-1", v.passed && "font-[560] text-good")}>
                  {v.passed && <Check aria-hidden className="mr-1 inline size-3.5 align-[-2px]" strokeWidth={2.6} />}
                  {nameOf(v)}
                </span>
                {code && <span className="shrink-0 font-mono text-[12px] tabular-nums">
                  {v.added > 0 && v.how !== "was" && <span aria-label={`${v.added} added`} className="text-good">+{v.added}</span>} {v.removed > 0 && <span aria-label={`${v.removed} removed`} className="text-destructive">−{v.removed}</span>}
                </span>}
              </span>
              <span className="block text-[13px] leading-5 text-muted-foreground tabular-nums">{[v.now && v.how !== "deleted" && "Now", v.how === "was" ? "Before the first change" : when(v.at)].filter(Boolean).join(" · ")}</span>
            </button>
          </li>
        ))}
      </ul>
      {code && <p className="mx-3 mt-2 border-t pt-3 text-[13px] leading-5 text-muted-foreground">Before that, the code the exercise began with.</p>}
      </div>
    </nav>
  );
}

function Comparison({ says, parts, whole, code, first }: { says: string; parts: DiffPart[]; whole: boolean; code: boolean; first: boolean }) {
  const place = useRef<HTMLDivElement>(null);
  const [wide, setWide] = useState(false);
  useLayoutEffect(() => {
    const node = place.current!;
    const watch = new ResizeObserver(() => setWide(node.clientWidth >= 820));
    watch.observe(node);
    return () => watch.disconnect();
  }, []);
  const changed = (p: DiffPart) => p.lines.some((l) => l.sign);
  // Of a memory only its text is compared. The sentence says the rest.
  const shown = whole ? parts.filter((p) => !p.lines.length || p.lines.some((l) => l.sign !== "-")) : parts.filter((p) => changed(p) && (code || p.name === "Text"));
  const rest = whole || !code ? [] : parts.filter((p) => !changed(p));
  return (
    <div ref={place} className="@container space-y-6 px-6 py-5 select-text">
      {!whole && (
        <p className="text-[17px] leading-snug font-[560] tracking-[-0.008em] text-balance">
          <Words html={says} />
          {first && code && <span className="mt-1 block text-[13px] font-normal tracking-normal text-muted-foreground">Compared with the code the exercise began with.</span>}
        </p>
      )}
      {shown.map((p) => (
        <section key={p.name} aria-label={p.name}>
          {(code || whole) && <h3 className={cn("mb-1.5 text-[13px] text-muted-foreground", code && "font-mono")}>{p.name}</h3>}
          <Lines lines={whole ? p.lines.filter((l) => l.sign !== "-") : p.lines} plain={whole} wide={wide && p.lines.some((l) => l.sign === "-") && p.lines.some((l) => l.sign !== "-")} code={code} />
        </section>
      ))}
      {/* One that was only switched on or off, or moved: what it says. */}
      {!shown.length && !whole && !code && parts.filter((p) => p.name === "Text" && p.lines.length > 0).map((p) => <Lines key={p.name} lines={p.lines} plain wide={false} code={false} />)}
      {!shown.length && whole && <p className="text-sm text-muted-foreground">It was deleted here.</p>}
      {shown.length > 0 && rest.length > 0 && <p className="text-[13px] text-muted-foreground">Not changed: {rest.map((p) => p.name).join(", ")}</p>}
    </div>
  );
}

function Lines({ lines, plain, wide, code }: { lines: DiffLine[]; plain: boolean; wide: boolean; code: boolean }) {
  const [opened, setOpened] = useState<Set<number>>(new Set());
  const pieces = plain ? [{ lines }] : fold(lines);
  const split = wide && !plain;
  return (
    <div className={cn("overflow-hidden rounded-xl border bg-background", edges, code && "chroma font-mono text-[13px] [font-variant-ligatures:none]")}>
      {pieces.map((piece, i) => {
        if ("folded" in piece && !opened.has(i))
          return (
            <button key={i} type="button" onClick={() => setOpened(new Set([...opened, i]))} className="my-1 flex h-7 w-full items-center gap-2 bg-foreground/6 first:mt-0 last:mb-0 px-3.5 font-sans text-[13px] text-muted-foreground transition-colors duration-100 hover:bg-accent hover:text-foreground">
              <UnfoldVertical aria-hidden className="size-3.5" /> {piece.folded.length} lines that did not change
            </button>
          );
        const own = "folded" in piece ? piece.folded : piece.lines;
        // Narrow, only the new one is counted: two rows of numbers in one would say nothing.
        if (!split) return own.map((l, k) => <Line key={`${i} ${k}`} line={l} number={l.new || undefined} plain={plain} code={code} />);
        return beside(own).map(([old, now], k) => (
          <div key={`${i} ${k}`} className="grid grid-cols-2">
            <Line line={old} number={old?.old} code={code} />
            {/* A line that stayed is there twice, and read once. */}
            <div aria-hidden={old === now} className="min-w-0 border-l">
              <Line line={now} number={now?.new} code={code} />
            </div>
          </div>
        ));
      })}
    </div>
  );
}

/** The room above the first line and below the last one belongs to them, and has their tint. They are in the box or in a row of it. */
const edges = "[&>:first-child[data-line]]:pt-1.5 [&>:first-child_[data-line]]:pt-1.5 [&>:last-child[data-line]]:pb-1.5 [&>:last-child_[data-line]]:pb-1.5";

const looks: Record<string, string> = { "+": "bg-good/10 [&_mark]:bg-good/30", "-": "bg-destructive/7 [&_mark]:bg-destructive/25" };

function Line({ line, number, plain, code }: { line: DiffLine | null; number?: number; plain?: boolean; code: boolean }) {
  if (!line) return <div aria-hidden className="h-full bg-foreground/6" />;
  const sign = plain ? "" : line.sign;
  return (
    <div data-line className={cn("flex h-full min-h-[21px] pr-3 leading-[21px]", !plain && line.moved ? "bg-foreground/10" : looks[sign], "[&_mark]:rounded-[2px] [&_mark]:text-inherit [&_mark_*]:text-foreground!")}>
      {code && <span aria-hidden className="w-10 shrink-0 pr-2 text-right text-[12px] text-muted-foreground tabular-nums select-none">{number}</span>}
      {!plain && (
        <span aria-hidden className={cn("w-5 shrink-0 text-center font-mono font-semibold select-none", line.moved ? "text-muted-foreground" : sign === "+" ? "text-good" : "text-destructive")}>
          {line.moved ? (sign ? "↕" : "") : sign === "-" ? "−" : sign}
        </span>
      )}
      {/* A line that wraps goes on a little further in, as in the editor. */}
      <span className={cn("min-w-0 flex-1 wrap-anywhere whitespace-pre-wrap", !code && plain && "pl-3.5")} style={code ? hanging(line.html) : undefined}>
        {sign && <span className="sr-only">{sign === "+" ? "Added: " : "Removed: "}</span>}
        <span dangerouslySetInnerHTML={{ __html: line.html }} />
      </span>
      {sign && line.moved > 0 && <span className="shrink-0 pl-3 font-sans text-[12px] text-muted-foreground">{sign === "+" ? `moved from line ${line.moved}` : `now line ${line.moved}`}</span>}
    </div>
  );
}
