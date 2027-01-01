import { Line } from "./quiz";
import { placeOf } from "../editor/work";
import type { OpenLesson } from "../mygo";
import { store } from "../lib/store";

/** How many hints of a version were asked for. The lesson, the task beside the code and the tutor share it. */
const shown = store<Record<string, number>>({});

export const useHints = (open: OpenLesson | null) => shown.use((s) => (open ? (s[placeOf(open)] ?? 0) : 0));
export const showHint = (open: OpenLesson) => shown.set((s) => ({ [placeOf(open)]: Math.min(open.hints.length, (s[placeOf(open)] ?? 0) + 1) }));

/** One hint at a time, since the next one gives more away. */
export function Hints({ open, className }: { open: OpenLesson; className?: string }) {
  const { hints } = open;
  const count = useHints(open);
  if (!hints.length) return null;
  return (
    <div className={className}>
      <div className="flex items-baseline gap-2">
        <h3 className="text-sm font-[560]">Hints</h3>
        <span className="text-[13px] text-muted-foreground tabular-nums">
          {count} of {hints.length}
        </span>
      </div>
      <ol>
        {hints.slice(0, count).map((hint, i) => (
          <li key={i} className="arrive mt-2.5 flex gap-3 text-[15px] leading-relaxed select-text">
            <span className="text-muted-foreground tabular-nums">{i + 1}</span>
            <Line html={hint} />
          </li>
        ))}
      </ol>
      {count < hints.length && (
        <button type="button" onClick={() => showHint(open)} className="mt-2 rounded-md text-sm text-muted-foreground underline decoration-ring/60 underline-offset-4 transition-colors duration-100 hover:text-foreground">
          {count ? "Show another one" : "Show a hint"}
        </button>
      )}
    </div>
  );
}
