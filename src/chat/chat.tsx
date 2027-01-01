import { cn } from "cn";
import { ArrowDown, ArrowRight, ArrowRightLeft, CornerDownRight, RotateCcw } from "lucide-react";
import { memo, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Again } from "../again/again";
import { call, inCall } from "../call/call";
import { Blocks, CopyButton, Waiting } from "../lesson/blocks";
import type { Message } from "../mygo";
import { Hint } from "../shell/hint";
import { Mark } from "../shell/sidebar";
import { work } from "../editor/work";
import { app } from "../lib/app";
import { Home } from "../progress/home";
import { Composer } from "./composer";
import { useEarlier } from "./earlier";
import { Says } from "./says";
import { Keep } from "../lib/kept";
import { chats, isArriving, nameOf, openThread, retry, send } from "./threads";
import { changesOf, sameTutor } from "./switching";
import { useTutor } from "./tutors";

const none: Message[] = [];

/** The home page, a conversation, or room for one, above the message box. */
export function Chat() {
  const view = app.use((a) => a.view);
  const empty = useEmpty();
  // Beside a lesson the box stays at the bottom, and the lesson is what one looks at.
  const beside = work.use((w) => !!w.lessonId || !!w.scratch);
  return (
    <main data-part="chat" className="flex h-full min-w-0 flex-col">
      {view !== "chat" ? (
        <div key={view} className="fade-end [--fade:40px] relative min-h-0 flex-1 overflow-y-auto overscroll-contain">
          {view === "home" ? <Home /> : <Again />}
        </div>
      ) : empty ? (
        <div className={cn("flex flex-1 flex-col", beside ? "min-h-0 overflow-y-auto [container-type:size]" : "justify-end")}>
          {beside ? <Says className="mt-auto middle-700 px-5 pt-3 pb-3 @min-[700px]:px-6 [@container_(max-height:172px)]:flex [@container_(max-height:172px)]:h-full [@container_(max-height:172px)]:flex-col [@container_(max-height:172px)]:flex-wrap [@container_(max-height:172px)]:gap-x-10 [@container_(max-height:172px)]:content-start [@container_(max-height:172px)]:justify-end [@container_(max-height:172px)]:overflow-hidden [@container_(max-height:172px)]:pt-0 [@container_(max-height:172px)]:before:w-full [@container_(max-height:172px)]:before:content-[''] [@container_(max-height:172px)]:*:w-full" /> : <Beginning />}
        </div>
      ) : (
        <Conversation />
      )}
      <Composer />
      {/* A little more room below than above, since the middle looks too low. */}
      {view === "chat" && empty && !beside && (
        <div className="flex-[1.35]">
          <Questions />
        </div>
      )}
    </main>
  );
}

export function Conversation() {
  const id = chats.use((c) => c.current);
  const thread = chats.use((c) => c.threads[id]);
  const error = chats.use((c) => c.errors[id] ?? "");
  const asked = chats.use((c) => c.asked);
  const answering = chats.use((c) => !!c.answering[id]);
  const now = call.use((c) => c.now);
  const messages = thread?.messages ?? none;
  const providers = app.use((a) => a.providers);
  const { by } = useTutor();
  const { changes, last: before } = useMemo(() => changesOf(messages), [messages]);
  const scroller = useRef<HTMLDivElement>(null);
  const bottom = useRef<HTMLDivElement>(null);
  const end = useRef(true);
  const [away, setAway] = useState(false);

  // The last question and its answer fill the page, so that a question that was just sent stands at the top and its answer
  // grows below it without moving anything.
  const from = messages.findLastIndex((m) => m.role === "learner");
  const earlier = useEarlier(id, thread ? from : 0);
  const last = from > 0 ? messages.slice(from) : messages;
  const talking = now.threadId === id && inCall(now.state);
  // The app was ended, or the tutor was stopped before its first word. What was said in a call needs no answer.
  const asking = messages.at(-1);
  const left = !!thread && !answering && !talking && !error && asking?.role === "learner" && !asking.spoken;

  /** How far the reader is from the end, which stays so while earlier messages come in above. */
  const below = useRef(0);
  useLayoutEffect(() => {
    const node = scroller.current!;
    node.scrollTop = node.scrollHeight - node.clientHeight - (end.current ? 0 : below.current);
  }, [earlier]);

  const toEnd = (behavior: ScrollBehavior = "instant") => scroller.current?.scrollTo({ top: scroller.current.scrollHeight, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : behavior });
  useLayoutEffect(() => {
    end.current = true;
    toEnd();
  }, [id, !!thread]);
  useLayoutEffect(() => {
    if (asked) {
      // The question goes to the top and stays there while its answer is read.
      end.current = false;
      toEnd("smooth");
    }
  }, [asked]);
  useLayoutEffect(() => {
    if (talking) {
      end.current = true;
      toEnd();
    }
  }, [talking, messages.length]);

  // Follows what arrives for somebody who went to the end by hand, and leaves everybody else where they read.
  useEffect(() => {
    const node = scroller.current!;
    const watch = new ResizeObserver(() => end.current && toEnd());
    watch.observe(node);
    watch.observe(node.firstElementChild!);
    let hand = 0;
    const byHand = () => (hand = performance.now());
    const scrolled = () => {
      below.current = node.scrollHeight - node.scrollTop - node.clientHeight;
      if (!bottom.current) return setAway(false);
      if (performance.now() - hand < 600) end.current = below.current < 40;
      // The room kept free below a short answer is nothing to scroll to.
      setAway(bottom.current.getBoundingClientRect().top > node.getBoundingClientRect().bottom);
    };
    for (const kind of ["wheel", "keydown", "pointerdown", "touchmove"]) node.addEventListener(kind, byHand, { passive: true });
    node.addEventListener("scroll", scrolled, { passive: true });
    return () => {
      watch.disconnect();
      node.removeEventListener("scroll", scrolled);
    };
  }, []);

  return (
    <div className="relative min-h-0 flex-1">
      <div ref={scroller} className="@container-size relative h-full overflow-y-auto overscroll-contain" role="log" aria-label="Conversation" tabIndex={0}>
        <div className="middle-692 px-5">
          {!thread && error && <Failed text={error} again={() => void openThread(id)} />}
          {messages.slice(Math.max(0, from - earlier), Math.max(0, from)).map((m) => (
            <Said key={nameOf(m)} message={m} thread={id} title={thread?.title ?? ""} {...changes[m.id]} />
          ))}
          {(last.length > 0 || talking) && (
            <div className={cn("pb-7 [@container_(max-height:200px)]:pb-1", from > 0 && "min-h-[calc(100cqh-8px)]")}>
              {last.map((m) => (
                <Said key={nameOf(m)} message={m} thread={id} title={thread?.title ?? ""} last={m === last.at(-1)} {...changes[m.id]} />
              ))}
              {left && (
                <section aria-label="The tutor" className="arrive mt-6">
                  <Mark className="mb-3 size-6" />
                  <p role="status" className="text-[15px] leading-relaxed">I did not get to answer this one.</p>
                  <Button size="pill-sm" variant="secondary" className="mt-3" onClick={() => retry(id)}>
                    <RotateCcw data-icon="inline-start" /> Ask it again
                  </Button>
                </section>
              )}
              {talking && <Spoken answering={answering} count={messages.length} />}
              {!answering && !talking && <Says since={last[0]?.at} className="pt-4" />}
              {before && by && !sameTutor(providers, before, by) && <Handover from={before} to={by} pending />}
              {error && messages.at(-1)?.error === "" && <Failed text={error} again={() => retry(id)} />}
              <div ref={bottom} />
            </div>
          )}
        </div>
      </div>
      <div className="pointer-events-none absolute inset-x-0 top-0 h-6 bg-linear-to-b from-background to-transparent" />
      <div className="pointer-events-none absolute inset-x-0 bottom-0 h-11 bg-linear-to-t from-background from-25% to-transparent" />
      <Button
        variant="outline"
        size="icon-pill"
        aria-label="To the end of the conversation"
        tabIndex={away ? 0 : -1}
        onClick={() => {
          end.current = true;
          toEnd("smooth");
        }}
        className={cn("absolute right-[max(24px,calc(50%-326px))] bottom-3 bg-background shadow-sm hover:bg-[color-mix(in_srgb,var(--popover),var(--foreground)_17%)] transition-opacity duration-150 dark:bg-popover", !away && "pointer-events-none opacity-0")}
      >
        <ArrowDown />
      </Button>
    </div>
  );
}

/** Where a conversation went on with another tutor, or will. */
function Handover({ from, to, pending }: { from: string; to: string; pending?: boolean }) {
  return (
    <p className={cn("flex items-center gap-3 pt-8 text-[13px] text-muted-foreground before:h-px before:flex-1 before:bg-border after:h-px after:flex-1 after:bg-border", pending && "arrive")} role={pending ? "status" : undefined}>
      <span className="sr-only">{pending ? `Your next question goes from ${from} to ${to}` : `Handed over from ${from} to ${to}`}</span>
      <span aria-hidden className="flex max-w-[85%] flex-wrap items-center justify-center gap-x-2 gap-y-0.5">
        <ArrowRightLeft className="size-3.5" />
        {pending ? "With your next question" : "Handed over"}
        <span className="flex items-center gap-1.5 font-medium text-foreground">
          {from}
          <ArrowRight className="size-3.5 text-muted-foreground" />
          {to}
        </span>
      </span>
    </p>
  );
}

/** From and to belong to a question that went to somebody else than the one before. */
const Said = memo(function Said({ message, thread, title, last, from, to }: { message: Message; thread: string; title: string; last?: boolean; from?: string; to?: string }) {
  const { role, blocks, text, spoken, error, provider } = message;
  const busy = chats.use((c) => !!c.answering[thread]);
  const { by } = useTutor();
  const handed = app.use((a) => !!from && !!to && !sameTutor(a.providers, from, to));
  // The local tutor can take a minute before it thinks, and dots alone look as if it hangs.
  const loads = app.use((a) => (isArriving(message) ? a.providers.find((p) => p.state === "starting" && p.models?.some((m) => m.by === provider))?.detail : ""));
  if (role === "learner")
    return (
      <>
      {handed && <Handover from={from!} to={to!} />}
      <div className="group flex flex-col items-end pt-8 pb-1">
        <div className="max-w-[82%] rounded-3xl rounded-br-lg border bg-sunken px-4 py-2.5 [&_figure]:mb-1 [&_figure]:rounded-xl [&_figure]:[--sunken:var(--background)]">
          {blocks?.length ? <Keep of={nameOf(message)}><Blocks blocks={blocks} title={title} chat /></Keep> : <p className="prose whitespace-pre-wrap">{text}</p>}
        </div>
        {(spoken || (from && !handed)) && <span className="pt-1 pr-2 text-[12px] text-muted-foreground">{[spoken && "Said in a call", from && !handed && `${from} → ${to}`].filter(Boolean).join(" · ")}</span>}
      </div>
      </>
    );
  const waits = isArriving(message);
  // Another one gets the whole conversation for it.
  const again = by && provider && by !== provider ? `Answer again with ${by}` : "Answer again";
  return (
    <div className="group pt-5" aria-busy={waits}>
      {blocks?.length ? (
        <Keep of={nameOf(message)}>
          <Blocks blocks={blocks} title={title} chat arriving={waits} />
        </Keep>
      ) : (
        waits && (
          <Thinking loads={loads} />
        )
      )}
      {error && <Failed text={error} />}
      {!waits && (
        <div className={cn("-ml-2 flex h-9 items-center gap-0.5 pt-1 transition-opacity duration-100", !last && "opacity-0 group-focus-within:opacity-100 group-hover:opacity-100")}>
          <CopyButton text={text} label="Copy the answer" />
          {last && (
            <Hint label={again}>
              <Button variant="ghost" size="icon-pill" aria-label={again} disabled={busy} className="text-muted-foreground" onClick={() => retry(thread)}>
                <RotateCcw className="size-[15px]" />
              </Button>
            </Hint>
          )}
          {provider && <span className="pl-1.5 text-[12px] text-muted-foreground">{provider}</span>}
        </div>
      )}
    </div>
  );
});

/** Stands where the answer will be. With a high effort it can stand there for minutes, which looks like a fault to somebody who does not know that. */
function Thinking({ loads }: { loads?: string }) {
  const [long, setLong] = useState(false);
  const { choice } = useTutor();
  useEffect(() => {
    const timer = setTimeout(() => setLong(true), 10_000);
    return () => clearTimeout(timer);
  }, []);
  return (
    <p role="status" className="flex min-h-7 items-center gap-3">
      <span className="sr-only">The tutor is thinking</span>
      <Waiting />
      {loads && <span className="text-[13px] leading-snug text-muted-foreground">{loads}</span>}
      {long && !loads && <span className="arrive text-[13px] leading-snug text-muted-foreground">Still thinking.{["high", "xhigh", "max"].includes(choice?.effort ?? "") && " With a high effort this can take minutes."}</span>}
    </p>
  );
}

/** What is being said in a call and is no message yet. An answer to a typed message arrives as one. */
function Spoken({ answering, count }: { answering: boolean; count: number }) {
  const now = call.use((c) => c.now);
  const hearing = useUntilKept(now.hearing, count);
  const saying = useUntilKept(now.saying, count);
  const writing = useUntilKept(now.writing?.length ? now.writing : null, count);
  return (
    <>
      {hearing && (
        <div className="flex justify-end pt-8">
          <p className="prose max-w-[82%] rounded-3xl rounded-br-lg border border-dashed border-input px-4 py-2.5 text-muted-foreground">{hearing}…</p>
        </div>
      )}
      {!answering && (saying || writing) && (
        <div className="space-y-5 pt-5">
          {saying && <p className="prose">{saying}</p>}
          {writing && (
            <Keep of={`call ${now.threadId} ${count}`}>
              <Blocks blocks={writing} title="the call" chat arriving={now.state !== "listening"} />
            </Keep>
          )}
        </div>
      )}
    </>
  );
}

/** Keeps showing words that a call let go of until they are a message, so that they do not flicker on the way. */
function useUntilKept<T>(now: T, count: number): T | null {
  const [held, setHeld] = useState<{ value: T; count: number } | null>(null);
  useEffect(() => {
    if (now) return setHeld({ value: now, count });
    // What never becomes a message, such as a cough, goes by itself.
    const timer = setTimeout(() => setHeld(null), 800);
    return () => clearTimeout(timer);
  }, [now]);
  return now || (held?.count === count ? held.value : null);
}

function Failed({ text, again }: { text: string; again?: () => void }) {
  return (
    <div role="alert" className="mt-5 flex flex-wrap items-center gap-x-4 gap-y-2 rounded-2xl bg-destructive/8 px-4 py-3 text-sm">
      <span className="min-w-0 flex-1 basis-60 leading-relaxed select-text">{text}</span>
      {again && (
        <Button size="pill-sm" variant="outline" onClick={again}>
          Try again
        </Button>
      )}
    </div>
  );
}

/** True while nothing was asked or said yet. */
export function useEmpty() {
  const thread = chats.use((c) => c.threads[c.current]);
  const current = chats.use((c) => c.current);
  const now = call.use((c) => c.now);
  return (!current || thread?.messages.length === 0) && !(now.threadId === current && inCall(now.state));
}

/** What an empty conversation about nothing in particular says above its message box, which stands in the middle until something is
 * asked. */
export function Beginning() {
  return (
    <div className="middle-700 px-6 pb-7 text-center">
      <Mark className="mx-auto mb-4 size-11" />
      <h1 className="text-[26px] leading-[1.2] font-[640] tracking-[-0.024em]">What would you like to understand?</h1>
    </div>
  );
}

/** What could be asked first. */
export function Questions() {
  const questions = ["Where should I start if I have never programmed?", "What is the difference between C and C++?", "Draw me what a computer's memory looks like."];
  return (
    <ul className="middle-692 px-2 pb-3">
      {questions.map((q) => (
        <li key={q}>
          <button type="button" onClick={() => void send(q)} className="flex w-full items-start gap-2.5 rounded-xl py-1.5 pr-3 pl-[11px] text-left text-sm leading-relaxed text-muted-foreground transition-colors duration-100 hover:bg-accent hover:text-foreground">
            <CornerDownRight className="mt-1 size-4 shrink-0 opacity-60" /> {q.replace(/\.$/, "")}
          </button>
        </li>
      ))}
    </ul>
  );
}
