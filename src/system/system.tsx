import { LoaderCircle, SquareTerminal } from "lucide-react";
import { useId } from "react";
import { Button } from "@/components/ui/button";
import { flush } from "../editor/work";
import { complain } from "../lib/app";
import { store } from "../lib/store";
import { type DistroStatus, events, System } from "../mygo";

/** What the learner's programs run in. On Linux it is this computer, and always ready. */
const system = store<{ status: DistroStatus | null }>({ status: null });

export function watchSystem() {
  const look = () => void System.status().then((status) => system.set({ status }), complain);
  events.systemChanged.on(look);
  look();
}

/** True while programs cannot run, which Programs tells more about. */
export const useNoPrograms = () => system.use((s) => !!s.status && s.status.state !== "ready");

const install = () => void System.install().catch(complain);
const restart = () => void flush().then(System.restart).catch(complain);

const title = { no_wsl: "Your programs need one more part", no_linux: "Your programs need one more part", restart: "The computer has to restart once", working: "Getting your programs ready", never: "Programs cannot run on this computer" };

const text = {
  no_wsl: (
    <>
      The lessons and the tutor work already. To run programs, this app uses a small Linux system of its own. Windows has to install a part for it first. When you press the button, Windows asks for your permission for “Windows Subsystem for Linux”. After that
      the computer has to restart once, and the app goes on by itself. It takes about ten minutes and 2 GB of the disk. The Linux is Ubuntu, which is free and made by others.
    </>
  ),
  no_linux: <>The lessons and the tutor work already. To run programs, this app uses a small Linux system of its own. It is downloaded and set up in a few minutes, and takes 2 GB of the disk. It is Ubuntu, which is free and made by others.</>,
  restart: <>Windows has installed its part, and it works after a restart. Save what you have open in other programs first. The app opens again by itself and goes on.</>,
  working: <>You can go on reading and writing meanwhile. Keep the app open.</>,
  never: <>The lessons and the tutor work all the same.</>,
};

/** Says what is missing before programs can run, and gets it. Nothing where they can. */
export function Programs({ className }: { className?: string }) {
  const status = system.use((s) => s.status);
  const id = useId();
  if (!status || status.state === "ready") return null;
  const { state, step, done, error } = status;
  return (
    <section aria-labelledby={id} className={className}>
      <h2 id={id} className="text-[15px] font-[600] tracking-[-0.006em]">
        {title[state]}
      </h2>
      <p className="mt-1 max-w-[62ch] text-[13px] leading-relaxed text-muted-foreground">{text[state]}</p>
      {error && (
        <p role="alert" className="mt-2 max-w-[62ch] text-[13px] leading-relaxed text-destructive select-text">
          {error}
        </p>
      )}
      {state === "working" && (
        <div className="mt-3 max-w-[62ch]">
          <p role="status" className="text-[13px]">
            {step}
            {done < 0 && "…"}
          </p>
          <div role="progressbar" aria-label={step} aria-valuemin={0} aria-valuemax={100} aria-valuenow={done < 0 ? undefined : Math.floor(done * 100)} className="mt-2 h-1.5 overflow-hidden rounded-full bg-well">
            <div className={done < 0 ? "h-full w-full animate-pulse bg-foreground/40" : "h-full origin-left bg-foreground transition-transform duration-500 ease-linear"} style={done < 0 ? undefined : { transform: `scaleX(${done})` }} />
          </div>
        </div>
      )}
      {(state === "no_wsl" || state === "no_linux") && (
        <Button size="pill-sm" className="mt-3" onClick={install}>
          {error ? "Try again" : state === "no_wsl" ? "Install it" : "Set it up"}
        </Button>
      )}
      {state === "restart" && (
        <Button size="pill-sm" className="mt-3" onClick={restart}>
          Restart the computer
        </Button>
      )}
    </section>
  );
}

/** At the foot of the sidebar while it goes on, since after the restart the app opens where the learner was. */
export function ProgramsSoon({ onClick }: { onClick: () => void }) {
  const status = system.use((s) => s.status);
  if (status?.state !== "working") return null;
  return (
    <button type="button" onClick={onClick} className="flex h-9 w-full items-center gap-2.5 rounded-lg px-2.5 text-left text-sm font-medium transition-colors duration-100 hover:bg-accent">
      <LoaderCircle className="size-4 animate-spin" />
      <span className="min-w-0 flex-1 truncate">Setting up Linux</span>
      {status.done >= 0 && <span className="text-[13px] font-normal text-muted-foreground tabular-nums">{Math.floor(status.done * 100)}%</span>}
    </button>
  );
}

const openTerminal = () => void System.terminal().catch(complain);

/** In a lesson that has the learner type in a terminal, where that is one of the app's own. */
export function LessonTerminal({ text }: { text: string[] }) {
  const there = system.use((s) => s.status?.terminal);
  if (!there || !text.some((html) => html.includes("sudo apt install"))) return null;
  return (
    <p className="mt-4 flex items-center gap-3 text-[13px] text-muted-foreground">
      <Button size="pill-sm" variant="secondary" onClick={openTerminal}>
        <SquareTerminal data-icon="inline-start" /> Open the terminal
      </Button>
      What this lesson says for Ubuntu works there.
    </p>
  );
}

/** Where the learner has no terminal of their own that has the tools of the lessons. */
export function OwnTerminal({ className, heading }: { className: string; heading: string }) {
  const there = system.use((s) => s.status?.terminal);
  const id = useId();
  if (!there) return null;
  return (
    <section aria-labelledby={id} className={className}>
      <div className="flex items-center justify-between gap-6">
        <div>
          <h3 id={id} className={heading}>
            Terminal
          </h3>
          <p className="max-w-[54ch] text-[13px] leading-snug text-muted-foreground">Some lessons ask you to type in a terminal. This one is in the Linux system that your programs run in. What the lessons say for Ubuntu works there.</p>
        </div>
        <Button size="pill-sm" variant="secondary" onClick={openTerminal}>
          <SquareTerminal data-icon="inline-start" /> Open
        </Button>
      </div>
    </section>
  );
}
