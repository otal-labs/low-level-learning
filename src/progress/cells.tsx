import { cn } from "cn";
import type { LessonProgress } from "../mygo";

/** A lesson as a cell of memory: the upper half is C, the lower one C++, and a tick fills its half. */
export function Cell({ progress, className }: { progress: LessonProgress; className?: string }) {
  const { lesson, ticks } = progress;
  return (
    <span className={cn("flex h-4 w-2.5 shrink-0 flex-col gap-px overflow-hidden rounded-[calc(3px*var(--corner))]", className)}>
      {lesson.languages.map((l) => (
        <i key={l} className={cn("flex-1 transition-colors duration-300", ticks[l].done ? (l === "c" ? "bg-c dark:bg-[color-mix(in_srgb,var(--c)_72%,var(--background))]" : "bg-cpp dark:bg-[color-mix(in_srgb,var(--cpp)_72%,var(--background))]") : "bg-well")} />
      ))}
    </span>
  );
}

export function Cells({ lessons, tiny }: { lessons: LessonProgress[]; tiny?: boolean }) {
  return (
    <span aria-hidden className={cn("flex shrink-0", tiny ? "gap-0.5" : "gap-[3px]")}>
      {lessons.map((l) => (
        <Cell key={l.lesson.id} progress={l} className={tiny ? "h-3.5 w-(--mark) rounded-[calc(2px*var(--corner))]" : undefined} />
      ))}
    </span>
  );
}
