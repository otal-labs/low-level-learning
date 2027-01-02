import { SquareTerminal } from "lucide-react";
import { useId } from "react";
import { Button } from "@/components/ui/button";
import { complain } from "../lib/app";
import { store } from "../lib/store";
import { System } from "../mygo";

/** True where the app has a terminal of its own, as on Windows, whose own has none of the lessons' tools. */
const system = store({ terminal: false });

export const watchSystem = () => void System.hasTerminal().then((terminal) => system.set({ terminal }), complain);

const openTerminal = () => void System.terminal().catch(complain);

/** In a lesson that has the learner type in a terminal, where that is one of the app's own. */
export function LessonTerminal({ text }: { text: string[] }) {
  const there = system.use((s) => s.terminal);
  if (!there || !text.some((html) => /\bterminal\b/i.test(html))) return null;
  return (
    <p className="mt-4 flex items-center gap-3 text-[13px] text-muted-foreground">
      <Button size="pill-sm" variant="secondary" onClick={openTerminal}>
        <SquareTerminal data-icon="inline-start" /> Open the terminal
      </Button>
      It has the tools of this lesson.
    </p>
  );
}

/** Where the learner has no terminal of their own that has the tools of the lessons. */
export function OwnTerminal({ className, heading }: { className: string; heading: string }) {
  const there = system.use((s) => s.terminal);
  const id = useId();
  if (!there) return null;
  return (
    <section aria-labelledby={id} className={className}>
      <div className="flex items-center justify-between gap-6">
        <div>
          <h3 id={id} className={heading}>
            Terminal
          </h3>
          <p className="max-w-[54ch] text-[13px] leading-snug text-muted-foreground">Some lessons ask you to type in a terminal. This one has the compiler and the other tools.</p>
        </div>
        <Button size="pill-sm" variant="secondary" onClick={openTerminal}>
          <SquareTerminal data-icon="inline-start" /> Open
        </Button>
      </div>
    </section>
  );
}
