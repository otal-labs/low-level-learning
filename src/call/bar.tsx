import { cn } from "cn";
import { MessageCircle, Mic, MicOff, Phone, Settings, Square, X } from "lucide-react";
import { type ComponentProps, useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { chats, openThread, stop } from "../chat/threads";
import { app } from "../lib/app";
import { events } from "../mygo";
import { Hint } from "../shell/hint";
import { Mark } from "../shell/sidebar";
import { call, endCall, hush, mute } from "./call";

const states = { off: "", starting: "Connecting", listening: "Listening", thinking: "Thinking", speaking: "Speaking", failed: "" };

/** A call, docked on top of the message box. Writing goes on below it. */
export function CallBar() {
  const now = call.use((c) => c.now);
  const current = chats.use((c) => c.current);
  const answering = chats.use((c) => !!c.answering[now.threadId]);
  if (now.state === "off") return null;
  if (now.state === "failed")
    return (
      <Dock className="bg-destructive/8">
        <p role="alert" className="min-w-0 flex-1 py-1 text-[13px] leading-snug select-text">
          {now.error}
        </p>
        <Round label="Voice settings" onClick={() => app.set({ settingsPart: "voice" })}>
          <Settings />
        </Round>
        <Round label="Close" onClick={endCall}>
          <X />
        </Round>
      </Dock>
    );
  const speaking = now.state === "speaking";
  return (
    <Dock className="bg-sunken">
      <Mark className="size-7" blink={now.state === "thinking" || now.state === "starting"} />
      <Bars speaking={speaking} still={!speaking && (now.muted || now.state !== "listening")} />
      <Time since={now.startedAt} />
      {/* The wave and the face say it to the eye, except that nobody hears somebody who is muted. */}
      <span role="status" className={cn("flex-1 shrink-0 pl-1 text-[13px] text-muted-foreground @max-[500px]:sr-only", !(now.muted && !speaking) && now.state !== "starting" && "sr-only")}>
        {now.muted && !speaking ? "You are muted" : states[now.state]}
      </span>
      <span className="flex-1" />
      {(speaking || answering) && (
        <Round label="Stop the tutor" keys="Esc" onClick={() => (speaking ? hush() : stop(now.threadId))}>
          <Square className="size-3 fill-current" />
        </Round>
      )}
      <Round label="Voice settings" onClick={() => app.set({ settingsPart: "voice" })}>
        <Settings />
      </Round>
      <Round
        label={current === now.threadId ? "Write something" : "Go to the conversation of this call"}
        onClick={() => (current === now.threadId ? document.getElementById("message")?.focus() : void openThread(now.threadId))}
      >
        <MessageCircle />
      </Round>
      <Round label={now.muted ? "Turn the microphone on" : "Mute"} aria-pressed={now.muted} onClick={() => mute(!now.muted)} className={cn(now.muted && "bg-foreground text-background hover:bg-foreground/85 hover:text-background")}>
        {now.muted ? <MicOff /> : <Mic />}
      </Round>
      <Round label="Hang up" onClick={endCall} className="bg-[#c5303a] text-white hover:bg-[#ad2630] hover:text-white dark:hover:bg-[#ad2630]">
        <Phone className="rotate-[135deg]" />
      </Round>
    </Dock>
  );
}

function Dock({ className, ...props }: ComponentProps<"section">) {
  // It reaches a little under the message box, which lies on it.
  return <section aria-label="Call" className={cn("arrive mx-2.5 -mb-5 flex min-h-[72px] items-center gap-2 rounded-t-[calc(22px*var(--corner))] border border-b-0 pt-2 pr-[9px] pb-7 pl-[9px]", className)} {...props} />;
}

function Round({ label, keys, className, ...props }: { label: string; keys?: string } & ComponentProps<typeof Button>) {
  return (
    <Hint label={label} keys={keys}>
      <Button variant="secondary" size="icon-pill" aria-label={label} className={className} {...props} />
    </Hint>
  );
}

/** The last second and a half of the learner's voice, or a calm wave while the tutor speaks. */
function Bars({ speaking, still }: { speaking: boolean; still: boolean }) {
  const place = useRef<HTMLDivElement>(null);
  const [count, setCount] = useState(0);
  // Only whole bars, as many as there is room for: 3 px each and 3 px between them.
  useEffect(() => {
    const watch = new ResizeObserver(([entry]) => setCount(Math.min(24, Math.floor((entry!.contentRect.width + 3) / 6))));
    watch.observe(place.current!);
    return () => watch.disconnect();
  }, []);
  useEffect(() => {
    const bars = [...place.current!.children] as HTMLElement[];
    const show = (levels: number[]) => bars.forEach((bar, i) => (bar.style.transform = `scaleY(${Math.max(0.12, Math.min(1, levels[i] ?? 0))})`));
    if (still) return show([]);
    if (speaking) {
      const quiet = matchMedia("(prefers-reduced-motion: reduce)").matches;
      if (quiet) return show(bars.map(() => 0.4));
      const timer = setInterval(() => {
        const t = performance.now() / 260;
        show(bars.map((_, i) => 0.42 + 0.3 * Math.sin(t + i * 0.55) * Math.sin(t * 0.37 + i * 0.21)));
      }, 66);
      return () => clearInterval(timer);
    }
    const levels: number[] = Array(count).fill(0);
    show(levels);
    return events.callLevel.on((level) => {
      levels.shift();
      // Loudness is felt in steps that double, so a quiet voice still moves the bars.
      levels.push(Math.sqrt(level));
      show(levels);
    });
  }, [speaking, still, count]);
  return (
    <div ref={place} aria-hidden className="mx-1 flex h-7 max-w-[141px] min-w-0 flex-1 items-center gap-[3px]">
      {Array.from({ length: count }, (_, i) => (
        <i key={i} className={cn("h-full w-[3px] shrink-0 origin-center rounded-full transition-[transform,background-color] duration-75", still ? "bg-ring/40" : "bg-good/55")} />
      ))}
    </div>
  );
}

function Time({ since }: { since: number }) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  const seconds = since ? Math.max(0, Math.floor((now - since) / 1000)) : 0;
  const two = (n: number) => String(n).padStart(2, "0");
  const hours = Math.floor(seconds / 3600);
  return (
    <span className="shrink-0 rounded-full bg-good/20 px-2.5 py-1 text-sm font-medium text-foreground tabular-nums">
      {hours > 0 && `${hours}:`}
      {two(Math.floor(seconds / 60) % 60)}:{two(seconds % 60)}
    </span>
  );
}
