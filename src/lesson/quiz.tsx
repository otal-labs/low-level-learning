import { cn } from "cn";
import { Check, X } from "lucide-react";
import { useKept } from "../lib/kept";
import type { QuizCard } from "../mygo";
import { Memory } from "./memory";

/** A question to answer. A wrong pick can be followed by another one, and the reason comes with the right one. Where the first pick
 * counts, onAnswer is told how it went, and the right one is shown at once. */
export function Quiz({ card, number, name, onAnswer }: { card: QuizCard; number?: string; name: string; onAnswer?: (right: boolean) => void }) {
  const [picked, setPicked] = useKept<number[]>(name, () => []);
  const solved = picked.includes(card.answer) || (!!onAnswer && picked.length > 0);
  return (
    <div className="rounded-2xl bg-sunken px-5 py-4">
      <p className="flex gap-3 text-[15px] leading-relaxed font-[560] select-text">
        {number && <span className="w-5 shrink-0 text-center font-normal text-muted-foreground tabular-nums">{number}</span>}
        <Line html={card.question} className="min-w-0" />
      </p>
      {card.memory && (
        <div className="mt-3">
          <Memory card={card.memory} bare />
        </div>
      )}
      <div role="group" aria-label="Answers" className="-mx-2 mt-2.5 space-y-0.5">
        {card.options.map((option, i) => {
          const tried = picked.includes(i);
          const right = (tried || solved) && i === card.answer;
          return (
            <button
              key={i}
              type="button"
              disabled={solved || tried}
              onClick={() => {
                setPicked([...picked, i]);
                onAnswer?.(i === card.answer);
              }}
              className={cn(
                "flex w-full items-start gap-3 rounded-xl px-2 py-2 text-left text-[15px] leading-relaxed transition-colors duration-100 enabled:hover:bg-accent",
                (solved || tried) && !right && "text-muted-foreground",
              )}
            >
              <span
                className={cn(
                  "mt-[2px] grid size-5 shrink-0 place-items-center rounded-full border border-field text-[11px]",
                  right && "border-good bg-good text-white dark:text-background",
                  tried && !right && "border-destructive text-destructive",
                )}
              >
                {right ? <Check className="size-3" strokeWidth={3} /> : tried ? <X className="size-3" strokeWidth={3} /> : null}
              </span>
              <span>
                <Line html={option} />
                {(tried || right) && <span className="sr-only">: {right ? "right" : "wrong"}</span>}
              </span>
            </button>
          );
        })}
      </div>
      <p aria-live="polite" className={cn("text-[15px] leading-relaxed text-muted-foreground select-text", picked.length > 0 && "mt-2")}>
        {solved ? <span className="arrive block">{!picked.includes(card.answer) && "Not that one. "}<Line html={card.why} /></span> : picked.length > 0 ? "Not that one. Try another." : ""}
      </p>
    </div>
  );
}

/** A line of text that Go made ready: code is in its own letters there, and nothing in it can run. */
export function Line({ html, className }: { html: string; className?: string }) {
  return <span className={cn("line", className)} dangerouslySetInnerHTML={{ __html: html }} />;
}
