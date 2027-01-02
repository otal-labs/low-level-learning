import { ArrowDownToLine, LoaderCircle, RotateCw } from "lucide-react";
import { useId } from "react";
import { Button } from "@/components/ui/button";
import { flush } from "../editor/work";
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

const around = 2 * Math.PI * 7;

/** How much of an update has come, as a ring that fills, and one that turns while it is unpacked. */
function Ring({ percent }: { percent: number }) {
  if (percent >= 100) return <LoaderCircle aria-hidden className="size-4 shrink-0 motion-safe:animate-spin" />;
  return (
    <svg viewBox="0 0 16 16" fill="none" strokeWidth="2" aria-hidden className="size-4 shrink-0 -rotate-90">
      <circle cx="8" cy="8" r="7" className="stroke-foreground/20" />
      <circle cx="8" cy="8" r="7" stroke="currentColor" strokeLinecap="round" strokeDasharray={around} strokeDashoffset={around * (1 - percent / 100)} className="transition-[stroke-dashoffset] duration-300 ease-out motion-reduce:transition-none" />
    </svg>
  );
}

/** At the foot of the sidebar, where it covers nothing, and short at the top of the window while the sidebar is hidden. */
export function UpdateReady({ short }: { short?: boolean }) {
  const status = updates.use((u) => u.status);
  if (status?.state === "by_hand")
    return short ? null : (
      <a href={status.page} className="flex h-9 w-full items-center gap-2.5 rounded-lg px-2.5 text-left text-sm font-medium transition-colors duration-100 hover:bg-accent">
        <ArrowDownToLine className="size-4" />
        <span className="min-w-0 flex-1 truncate">{status.version} is out</span>
        <span className="text-[13px] font-normal text-muted-foreground">Download</span>
      </a>
    );
  if (status?.state === "downloading") {
    const label = says.downloading(status);
    return short ? (
      <Hint side="bottom" label={label}>
        <span role="img" aria-label={label} tabIndex={0} className="grid size-8 place-items-center rounded-lg text-muted-foreground">
          <Ring percent={status.percent} />
        </span>
      </Hint>
    ) : (
      <div role="progressbar" aria-label={`Downloading version ${status.version}`} aria-valuemin={0} aria-valuemax={100} aria-valuenow={status.percent} className="flex h-9 items-center gap-2.5 px-2.5 text-sm text-muted-foreground">
        <Ring percent={status.percent} />
        <span className="min-w-0 flex-1 truncate">
          {status.percent < 100 ? "Updating to" : "Unpacking"} {status.version}
        </span>
        {status.percent < 100 && <span className="text-[13px] tabular-nums">{status.percent}%</span>}
      </div>
    );
  }
  if (status?.state !== "ready") return null;
  if (short)
    return (
      <Hint side="bottom" label={`Version ${status.version} is ready`}>
        <Button size="pill-sm" variant="secondary" onClick={() => void restart()}>
          <RotateCw data-icon="inline-start" /> Restart to update
        </Button>
      </Hint>
    );
  return (
    <button type="button" onClick={() => void restart()} className="flex h-9 w-full items-center gap-2.5 rounded-lg px-2.5 text-left text-sm font-medium transition-colors duration-100 hover:bg-accent">
      <RotateCw className="size-4" />
      <span className="min-w-0 flex-1 truncate">Update {status.version} ready</span>
      <span className="text-[13px] font-normal text-muted-foreground">Restart</span>
    </button>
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
