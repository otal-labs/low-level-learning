import { Check, Download, LoaderCircle, RefreshCw, RotateCw } from "lucide-react";
import { useEffect, useId, useState } from "react";
import { Button } from "@/components/ui/button";
import { flush } from "../editor/work";
import { cn } from "cn";
import { complain } from "../lib/app";
import { store } from "../lib/store";
import { events, type Status, Updates as Updater } from "../mygo";
import { Hint } from "../shell/hint";

const updates = store<{ status: Status | null }>({ status: null });

const restart = () => flush().then(Updater.restart).catch(complain);

export function watchUpdates() {
  const show = (status: Status) => updates.set({ status });
  events.updateChanged.on(show);
  Updater.status().then(show, complain);
}

const around = 2 * Math.PI * 14;

function Icon({ state, percent }: { state: Status["state"]; percent: number }) {
  // A check can be over in no time, and the arrow still goes all the way round.
  const [turning, setTurning] = useState(false);
  const checking = state === "checking";
  useEffect(() => {
    if (checking) setTurning(true);
  }, [checking]);
  switch (state) {
    case "downloading":
      return (
        <>
          <svg viewBox="0 0 32 32" fill="none" strokeWidth="1.5" aria-hidden className={cn("absolute inset-0 size-full -rotate-90", percent >= 100 && "motion-safe:animate-spin")}>
            <circle cx="16" cy="16" r="14" className="stroke-current/20" />
            {/* While it is unpacked, which nobody counts, a part of the ring goes round. */}
            <circle cx="16" cy="16" r="14" stroke="currentColor" strokeLinecap="round" strokeDasharray={around} strokeDashoffset={around * (percent < 100 ? 1 - percent / 100 : 0.7)} className="transition-[stroke-dashoffset] duration-300 ease-out motion-reduce:transition-none" />
          </svg>
          <Download className="size-4" />
        </>
      );
    case "ready":
      return (
        <span className="relative grid size-4 place-items-center">
          <RotateCw className="size-4" />
          <span className="absolute -right-1 -bottom-1 grid size-2.5 place-items-center rounded-full bg-foreground text-background">
            <Check className="size-2" strokeWidth={3} />
          </span>
        </span>
      );
    case "by_hand":
      return (
        <span className="relative">
          <Download className="size-4" />
          <span className="absolute -top-0.5 -right-0.5 size-1.5 rounded-full bg-current" />
        </span>
      );
    default:
      return <RefreshCw className={cn("size-4", (checking || turning) && "motion-safe:animate-spin")} onAnimationIteration={() => setTurning(checking)} />;
  }
}

const hints: Partial<Record<Status["state"], (status: Status) => string>> = {
  checking: () => "Looking for an update",
  up_to_date: (s) => `Version ${s.current} is the newest. Click to check again`,
  downloading: (s) => (s.percent < 100 ? `Downloading version ${s.version}, ${s.percent}%` : `Unpacking version ${s.version}`),
  ready: (s) => `Version ${s.version} is ready. Click to restart`,
  by_hand: (s) => `Version ${s.version} is out. Click to download`,
  failed: (s) => `${s.reason} Click to try again`,
};

/** One icon beside the settings, which says what it means when it is pointed at. news has it only there when there is some. */
export function UpdateIcon({ news }: { news?: boolean }) {
  const status = updates.use((u) => u.status);
  const hint = status && hints[status.state]?.(status);
  if (!hint || (news && !["downloading", "ready", "by_hand"].includes(status.state))) return null;
  const { state, percent, page } = status;
  const look = cn("relative grid size-8 shrink-0 place-items-center rounded-lg transition-colors duration-100 hover:bg-accent hover:text-foreground", state === "ready" || state === "by_hand" ? "text-foreground" : "text-muted-foreground");
  const icon = <Icon state={state} percent={percent} />;
  const click = () => {
    if (state === "ready") void restart();
    else if (state === "up_to_date" || state === "failed") void Updater.check().catch(complain);
  };
  return (
    <Hint label={hint} side={news ? "bottom" : undefined}>
      {state === "by_hand" ? (
        <a href={page} aria-label={hint} className={look}>
          {icon}
        </a>
      ) : (
        <button type="button" aria-label={hint} onClick={click} className={look}>
          {icon}
        </button>
      )}
    </Hint>
  );
}

const says: Record<Status["state"], (status: Status) => string> = {
  checking: () => "Looking for an update…",
  up_to_date: () => "This is the newest one.",
  downloading: (s) => (s.percent < 100 ? `Version ${s.version} is being downloaded, ${s.percent}%.` : `Version ${s.version} is being unpacked.`),
  ready: (s) => `Update ${s.version} ready. It starts with the app the next time, or now.`,
  by_hand: (s) => `Version ${s.version} is out. This copy cannot update itself, so download the new one and install it as you did this one.`,
  failed: (s) => s.reason,
  off: () => "This copy does not update itself.",
};

export function Updates({ className }: { className: string }) {
  const status = updates.use((u) => u.status);
  const title = useId();
  if (!status) return null;
  const { state } = status;
  return (
    <section aria-labelledby={title} className={className}>
      <h3 id={title} className="mb-1 text-[15px] font-[600] tracking-[-0.006em]">
        Updates
      </h3>
      <div className="flex items-center justify-between gap-6">
        <p className="min-w-0 text-sm">
          Version {status.current}
          <span role="status" className="mt-0.5 block text-[13px] leading-snug text-muted-foreground tabular-nums select-text">
            {state === "checking" && <LoaderCircle aria-hidden className="mr-1.5 inline size-3.5 align-[-2px] motion-safe:animate-spin" />}
            {says[state](status)}
          </span>
        </p>
        {state === "ready" && (
          <Button size="pill-sm" onClick={() => void restart()}>
            Restart
          </Button>
        )}
        {state === "by_hand" && (
          <Button size="pill-sm" asChild>
            <a href={status.page}>Download</a>
          </Button>
        )}
        {(state === "up_to_date" || state === "failed") && (
          <Button size="pill-sm" variant="secondary" onClick={() => void Updater.check().catch(complain)}>
            {state === "failed" ? "Try again" : "Check now"}
          </Button>
        )}
      </div>
    </section>
  );
}
