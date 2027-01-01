import { cn } from "cn";
import { ArrowUp, AudioLines, Square } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { CallBar } from "../call/bar";
import { call, inCall, startCall } from "../call/call";
import { useShown, work } from "../editor/work";
import { app, complain, saveSettings } from "../lib/app";
import { type ProviderStatus, Tutor } from "../mygo";
import { Hint } from "../shell/hint";
import { useEmpty } from "./chat";
import { TutorPicker } from "./picker";
import { chats, draftKey, readDraft, send, stop, writeDraft } from "./threads";
import { takesAlong, whyNot } from "./switching";
import { choose, picker, useElsewhere, useMissing, useTutor } from "./tutors";

export function Composer() {
  const id = chats.use((c) => c.current);
  const answering = chats.use((c) => !!c.answering[id]);
  const lessonId = work.use((w) => w.lessonId);
  const lesson = work.use((w) => w.open?.lesson.title);
  const view = app.use((a) => a.view);
  const { now, blocker } = call.use((c) => c);
  const { tutor, id: to } = useTutor();
  const missing = useMissing();
  const off = !!tutor && !!whyNot(tutor, missing);
  // By itself the app gets only the tutor of new conversations ready. A local model waits for the first question.
  useEffect(() => {
    if (to && tutor?.state === "off" && tutor.leaves && !off) Tutor.start(to).catch(complain);
  }, [to, tutor?.id]);
  // Whether Claude Code is here has to be known before it is offered in place of a local model that cannot run.
  useEffect(() => {
    if (tutor?.unfit) Tutor.look().catch(complain);
  }, [tutor?.unfit]);
  const key = id || `new ${lessonId}`;
  const [text, setText] = useState(() => readDraft(key));
  const [sending, setSending] = useState(false);
  /** Enter was pressed while the answer before is still on its way. */
  const [early, setEarly] = useState(false);
  useEffect(() => setEarly(false), [answering, id]);
  const box = useRef<HTMLTextAreaElement>(null);
  const place = useGlide();

  useLayoutEffect(() => setText(readDraft(key)), [key]);
  // One row until the text needs a second one. It stays wide then, since a narrower box would wrap the same text again.
  const [wide, setWide] = useState(false);
  useLayoutEffect(() => {
    const node = box.current!;
    const fit = () => {
      // Without a text it has the height of its row. A hint that wraps in a page that is still being laid out would make it higher.
      node.style.height = text ? "0" : "";
      if (!text) return setWide(false);
      const height = node.scrollHeight;
      node.style.height = `${Math.min(height, 220)}px`;
      if (height > 44) setWide(true);
    };
    fit();
    // The column of the tutor gets wider when it is spoken to.
    let width = node.clientWidth;
    const watch = new ResizeObserver(() => {
      if (node.clientWidth === width) return;
      width = node.clientWidth;
      fit();
    });
    watch.observe(node);
    return () => watch.disconnect();
  }, [text, wide]);
  useEffect(() => box.current?.focus({ preventScroll: true }), [id]);

  const write = (value: string) => {
    setText(value);
    writeDraft(draftKey(), value); // a new conversation may have got its name since
  };
  const submit = async () => {
    const question = text.trim();
    if (question && answering) return setEarly(true);
    // Until the conversation is there nobody knows who would get it.
    if (!question || sending || (to && !chats.get().threads[to])) return;
    setSending(true);
    write("");
    writeDraft(key, "");
    if (!(await send(question)) && !box.current?.value) write(question);
    setSending(false);
  };

  return (
    <div ref={place} className="@container middle-700 shrink-0 px-2 pb-2.5">
      <CallBar />
      <div
        // Its whole ground belongs to the text.
        onMouseDown={(e) => {
          if (e.target !== e.currentTarget) return;
          e.preventDefault();
          box.current?.focus();
        }}
        className={cn("relative z-10 flex cursor-text items-end rounded-3xl border border-input/80 bg-sunken p-[7px] transition-[border-color,box-shadow] duration-150 focus-within:border-ring/50 focus-within:shadow-[0_2px_16px_-6px_rgb(0_0_0/0.14)]", wide && "flex-wrap")}>
        <textarea
          ref={box}
          id="message"
          rows={1}
          value={text}
          aria-label="Message to the tutor"
          placeholder={view === "again" || (lesson && view === "chat") ? "Ask the tutor" : "Ask anything about C or C++"}
          onChange={(e) => write(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey && !e.ctrlKey && !e.metaKey && !e.nativeEvent.isComposing) {
              e.preventDefault();
              void submit();
            }
          }}
          className={cn("block min-h-9 min-w-0 resize-none bg-transparent px-2 py-[7px] @max-[683px]:px-1 text-[15px] leading-[22px] outline-none placeholder:truncate placeholder:text-muted-foreground", wide ? "w-full" : "flex-1")}
        />
        <div className="ml-auto flex h-9 items-center gap-1.5">
          <TutorPicker />
          {/* In a call its bar has the one stop. */}
          {answering && !(inCall(now.state) && now.threadId === id) ? (
            <Hint label="Stop the answer" keys="Esc">
              <Button size="icon-pill" className="size-9" aria-label="Stop the answer" onClick={() => stop(id)}>
                <Square className="size-3 fill-current" />
              </Button>
            </Hint>
          ) : text.trim() || sending ? (
            <Button size="icon-pill" className="size-9" aria-label="Send" disabled={sending} onClick={() => void submit()}>
              <ArrowUp className="size-[18px]" strokeWidth={2.25} />
            </Button>
          ) : (
            !inCall(now.state) && (
              <Hint label={off ? "A call needs a tutor that is ready" : blocker || "Talk to the tutor"}>
                <Button size="icon-pill" variant={off || blocker ? "secondary" : "default"} className="size-9" aria-label="Start a call" onClick={() => (off ? picker.set({ open: true }) : blocker ? app.set({ settingsPart: "voice" }) : void startCall())}>
                  <AudioLines className="size-[18px]" />
                </Button>
              </Hint>
            )
          )}
        </div>
      </div>
      {early ? <p role="status" className="flex min-h-9 items-center pt-1 pl-4 text-[13px] @max-[683px]:pl-3">The tutor still answers. Send it after that, or press Esc to stop the answer.</p> : <Sees />}
    </div>
  );
}

/** The box goes from the middle to the end of the page when the first question is asked. It does not jump there. */
function useGlide() {
  const ref = useRef<HTMLDivElement>(null);
  const last = useRef(0);
  const empty = useEmpty();
  useLayoutEffect(() => {
    const node = ref.current!;
    const top = node.getBoundingClientRect().top;
    if (!empty && last.current && !matchMedia("(prefers-reduced-motion: reduce)").matches)
      node.animate([{ transform: `translateY(${last.current - top}px)` }, { transform: "none" }], { duration: 260, easing: "cubic-bezier(0.2, 0.8, 0.2, 1)" });
    last.current = 0;
    if (empty) return () => void (last.current = node.getBoundingClientRect().top);
  }, [empty]);
  return ref;
}

/** What goes along with a question, and to whom. That something leaves the computer always stands here. */
function Sees() {
  const shown = useShown();
  const showWork = app.use((a) => a.settings?.showWork);
  const providers = app.use((a) => a.providers);
  const { tutor, id, thread } = useTutor();
  const missing = useMissing();
  const host = useElsewhere();
  const row = "flex min-h-9 items-center pl-4 text-[13px] @max-[683px]:pl-3";
  // It is said also when the tutor seems not to be ready, since that can have changed.
  const along = takesAlong(thread?.messages ?? [], tutor, providers) && (
    <p role="status" className="pt-2 pl-4 text-[13px] leading-snug @max-[683px]:pl-3">
      This conversation goes to Anthropic with your next question.
    </p>
  );
  const none = providers.every((p) => whyNot(p, missing));
  const fetch = tutor?.id === "local" && !tutor.unfit && missing;
  // Somebody new may have nothing that can answer, and would otherwise be sent from one tutor to the next.
  if (tutor && none && !fetch)
    return (
      <p role="status" className="pt-2 pl-4 text-[13px] leading-snug text-muted-foreground @max-[683px]:pl-3">
        There is no tutor yet, and the lessons work without one.{" "}
        <button type="button" onClick={() => app.set({ settingsPart: "tutor" })} className={way}>
          Set one up
        </button>
      </p>
    );
  if (tutor && whyNot(tutor, missing))
    return (
      <>
        {along}
        <p role="status" className={cn(row, "gap-x-3 pt-1 whitespace-nowrap")}>
          <span className={cn(tutor.unfit && "text-muted-foreground")}>
            {shortName(tutor)} {fetch || (tutor.unfit ? "cannot run here" : tutor.leaves ? "is not ready" : "is not running")}
          </span>
          {tutor.unfit && (
            <button type="button" onClick={() => void choose({ provider: "claude", model: app.get().settings!.claudeModel })} className={way}>
              Use Claude Code
            </button>
          )}
          {fetch && (
            <button type="button" onClick={() => app.set({ settingsPart: "tutor" })} className={way}>
              {app.get().downloads.find((d) => d.id === "local")?.busy ? "Show" : "Set it up"}
            </button>
          )}
          {tutor.state === "failed" && !tutor.unfit && !fetch && (
            <button type="button" onClick={() => void Tutor.start(thread?.provider ? id : "").catch(complain)} className={way}>
              Try again
            </button>
          )}
          {!tutor.unfit && (
            <button type="button" aria-label="Choose another tutor" onClick={() => picker.set({ open: true })} className={way}>
              Change
            </button>
          )}
        </p>
      </>
    );
  if (along && !shown.length) return <div className="min-h-9">{along}</div>;
  const to = tutor?.leaves ? "Anthropic" : host;
  const text = !tutor
    ? ""
    : !shown.length
      ? to
        ? `Your messages go to ${to}`
        : "Nothing leaves this computer"
      : `${to || "The tutor"} sees ${showWork ? list(shown) : "only your messages"}`;
  return (
    <>
      {along}
      <label className={cn(row, "gap-2.5 text-muted-foreground", !along && "pt-1", shown.length > 0 && "cursor-pointer")}>
        {shown.length > 0 && <Switch checked={showWork ?? false} onCheckedChange={(on) => void saveSettings({ showWork: on })} />}
        {/* Where something leaves the computer is never cut. */}
        <span className="py-1 leading-snug">
          {text}
          {text && ". The tutor can be wrong, so check what matters."}
        </span>
      </label>
    </>
  );
}

const way = "rounded-md underline decoration-ring/60 underline-offset-4 hover:decoration-foreground";
/** The name of a tutor where there is little room. */
const shortName = (p: ProviderStatus) => p.name.replace(/ (Code|on this|with an).*/, "");

const list = (parts: string[]) => (parts.length < 2 ? (parts[0] ?? "") : `${parts.slice(0, -1).join(", ")}${parts.length > 2 ? "," : " and"} ${parts.at(-1)}`);

export const stateWords = (p: ProviderStatus) =>
  ({ off: p.detail || "Not started", starting: p.detail || "Getting ready", ready: "Ready", failed: p.detail || "Not available" })[p.state];

export function Light({ state }: { state: ProviderStatus["state"] }) {
  return (
    <i
      aria-hidden
      className={cn("size-1.5 shrink-0 rounded-full", { ready: "bg-good", starting: "animate-pulse bg-warn", failed: "bg-destructive", off: "bg-ring/60" }[state])}
    />
  );
}
