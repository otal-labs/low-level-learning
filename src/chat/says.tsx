import { cn } from "cn";
import { CornerDownRight } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { call, startCall } from "../call/call";
import { Line } from "../lesson/quiz";
import { showHint, useHints } from "../lesson/hints";
import { show, useVisible, visible } from "../shell/layout";
import { exercise, spot } from "../lesson/place";
import type { OpenLesson } from "../mygo";
import { Mark } from "../shell/sidebar";
import { checkWork, placeOf, run, work } from "../editor/work";
import { type Ask, type Reaction, reactions, type Situation } from "./lines";
import { situationOf, waiting } from "./situation";
import { send } from "./threads";

/** What is said now. It stays while nothing happens. */
let said = { place: "", about: "", situation: "reading" as Situation, line: "", at: 0 };
const quiet: Situation[] = ["reading", "writing", "example", "back"];
const turns = new Map<Situation, number>();

/** A situation goes through its lines one by one, and no two situations share one: the same line never comes twice in a row. */
function sayAbout(situation: Situation, place: string, what: string) {
  const about = `${place} ${what}`;
  if (said.about === about) return;
  const { lines } = reactions[situation] as Reaction;
  const turn = turns.get(situation) ?? 0;
  turns.set(situation, turn + 1);
  said = { place, about, situation, line: lines[turn % lines.length]!, at: Date.now() };
}

/** The first thing that a lesson wants to be remembered for, as HTML. */
function rememberedLine(open: OpenLesson | null) {
  const html = open?.text.find((b) => b.kind === "remember")?.html ?? "";
  return new DOMParser().parseFromString(html, "text/html").querySelector("li")?.innerHTML ?? "";
}
const words = (html: string) => new DOMParser().parseFromString(html, "text/html").body.textContent ?? "";

/** True once a program has run for some seconds without waiting for anybody. */
function useLong() {
  const now = run.now.use((r) => r);
  const { state, waits, turn } = now;
  const reads = waiting(now);
  const [long, setLong] = useState(0);
  useEffect(() => {
    if (state !== "running" || reads) return;
    // After it waited, the line that stands here says that it still does.
    const timer = setTimeout(() => setLong(turn), waits ? 1000 : 6000);
    return () => clearTimeout(timer);
  }, [state, reads, turn]);
  return long === turn && !reads;
}

/** What the tutor says about what just happened, and what can be asked about it. It is there at once, and costs nothing until a
 * question is pressed. */
export function Says({ className, since, quiet: still }: { className?: string; since?: string; /** One line without a face, where the chat is closed and the hints are near. */ quiet?: boolean }) {
  const { open, scratch, tab, below, checking, checkError, report, again, days, checks } = work.use((w) => w);
  const now = run.now.use((r) => r);
  const { blocker } = call.use((c) => c);
  const shown = useHints(open);
  const long = useLong();
  const seen = useVisible("checks");
  const happened = situationOf({ tab, example: !!scratch, below, checking: !!checking, checkError, report, again, hintsLeft: shown < (open?.hints.length ?? 0), run: now, long, days });
  const place = scratch ? `example ${scratch.id}` : open ? placeOf(open) : "";
  // While something is on its way the last line stays, unless it was about another lesson.
  const about = happened ?? (said.place === place ? null : scratch ? "example" : "writing");
  if (place && about) sayAbout(about, place, `${checks} ${now.turn} ${about}`);
  const { situation, line } = said;
  // In a conversation it only speaks up about what happened after the last question, and not about reading and writing.
  const silent = !line || said.place !== place || (since !== undefined && (quiet.includes(situation) || said.at < Date.parse(since)));
  const whole = useRef<HTMLElement>(null);
  // A new line that is cut by the edge comes into view. One that is out of sight leaves the reader where they are.
  useLayoutEffect(() => {
    const view = whole.current?.closest("[role=log]")?.getBoundingClientRect();
    const mine = whole.current?.getBoundingClientRect();
    if (view && mine && mine.top < view.bottom && mine.bottom > view.bottom) whole.current!.scrollIntoView({ block: "nearest" });
  }, [line, silent]);
  // A screen reader says what changes in a place that it knew before, and nothing about one that is new.
  if (silent) return <section className="sr-only"><p role="status" /></section>;

  const check = below === "checks" ? words(report?.results.find((r) => !r.passed)?.check.name ?? "") : "";
  // A program that was only run failed no check.
  const fill = (text: string) => text.replace(/^The check “{check}” fails\. /, check && "$&").replace("{title}", open?.lesson.title ?? "this").replace("{days}", `${days}`).replace("{check}", check);
  const keep = rememberedLine(open);
  const asks = (reactions[situation] as Reaction).asks.filter((ask) => typeof ask === "string" || !("do" in ask) || ask.do !== "talk" || !blocker);
  // What is spoken of has to be seen first.
  const unseen = !scratch && below === "checks" && !checking && !!report && tab === "code" && !seen;
  if (unseen) asks.splice(0, asks.length, { label: "Open the checks", do: "checks" }, ...asks.slice(0, 1));
  const press = (ask: Ask) => {
    if (typeof ask === "string" || "ask" in ask) return void send(fill(typeof ask === "string" ? ask : ask.ask));
    if (ask.do === "stop") run.stop();
    else if (ask.do === "check") void checkWork();
    else if (ask.do === "checks") show("checks");
    else if (ask.do === "talk") void startCall().then(() => show("chat"));
    else {
      showHint(open!);
      // The hints stand with the exercise, at the end of the lesson.
      if (visible("lesson")) spot.set({ go: { lessonId: open!.lesson.id, section: exercise } });
    }
  };
  const name = (ask: Ask) => (typeof ask === "string" ? ask : "do" in ask && ask.do === "hint" && !shown ? "Show me a hint" : ask.label).replace(/\.$/, "");
  const sentence = line.includes("{remember}") ? keep ? <Line html={line.replace("{remember}", keep)} /> : "That is right, and it was your own work." : fill(line);
  if (still) {
    const ask = asks.find((a) => typeof a === "string" || !("do" in a) || a.do !== "hint");
    return (
      <section aria-label="The tutor" className={cn("text-[13px] leading-5 text-muted-foreground", className)}>
        <span role="status">{sentence}</span>{" "}
        {ask && (
          <button type="button" onClick={() => (show("chat"), press(ask))} className="rounded-md underline decoration-ring/60 underline-offset-4 hover:text-foreground">
            {name(ask)}
          </button>
        )}
      </section>
    );
  }
  return (
    <section ref={whole} aria-label="The tutor" className={className}>
      <p role="status" className={"text-[15px] leading-relaxed select-text"}>
        <span key={line} className="arrive block">
          {/* Where it is low the face stands in the line. */}
          <Mark className={cn("mb-3", since === undefined ? "size-8 [@container_(max-height:200px)]:mr-2 [@container_(max-height:200px)]:mb-0 [@container_(max-height:200px)]:inline-block [@container_(max-height:200px)]:size-5 [@container_(max-height:200px)]:align-[-4px]" : "size-6")} />
          {sentence}
        </span>
      </p>
      {/* A low panel has room for the sentence, and then for one thing to ask. Each is there as a whole or not at all: src/chat/chat.tsx. */}
      <ul key={line} className={cn("arrive mt-2 -ml-3", since === undefined && "[@container_(max-height:172px)]:mt-0")}>
        {asks.map((ask, i) => {
          const label = name(ask);
          return (
            <li key={label} className={cn(i > 0 && since === undefined && "[@container_(max-height:172px)]:hidden")}>
              <button type="button" onClick={() => press(ask)} className="flex w-full items-start gap-2.5 rounded-xl py-1.5 pr-3 pl-[11px] text-left text-sm leading-relaxed text-muted-foreground transition-colors duration-100 hover:bg-accent hover:text-foreground">
                <CornerDownRight className="mt-1 size-4 shrink-0 opacity-60" /> <span>{label}</span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
