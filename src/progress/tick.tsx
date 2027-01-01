import { cn } from "cn";
import { Check } from "lucide-react";
import { goToLesson } from "../chat/threads";
import { languageNames } from "../lib/app";
import type { Language, LessonProgress } from "../mygo";
import { choose } from "../editor/work";

/** A lesson's byte, large enough to press: C above C++, and pressing a half opens the lesson in it. Next is the half to fill now. */
export function Byte({ progress, next, large }: { progress: LessonProgress; next?: Language; large?: boolean }) {
  const { languages } = progress.lesson;
  const single = languages.length === 1;
  return (
    <span className={cn("group/byte flex shrink-0 flex-col gap-0.5", large ? "mt-0.5 w-[104px]" : "w-14")}>
      {languages.map((l, i) => (
        <Half
          key={l}
          progress={progress}
          language={l}
          next={next === l}
          className={cn(
            large ? (single ? "h-[146px] rounded-3xl text-[17px] [@media(max-height:820px)]:h-[122px]" : "h-[72px] [@media(max-height:820px)]:h-[60px] rounded-[calc(5px*var(--corner))] text-[17px]") : single ? "h-[50px] rounded-lg" : "h-6 rounded-[3px]",
            !single && (i ? (large ? "rounded-b-3xl" : "rounded-b-lg") : large ? "rounded-t-3xl" : "rounded-t-lg"),
          )}
        />
      ))}
    </span>
  );
}

/** A lesson in one language. It fills when the checks of its exercise pass. */
function Half({ progress, language, next, className }: { progress: LessonProgress; language: Language; next?: boolean; className?: string }) {
  const { lesson, ticks } = progress;
  const { done } = ticks[language];
  const c = language === "c";
  return (
    <button
      type="button"
      aria-label={`Open ${lesson.title} in ${languageNames[language]}${done ? ", done" : ""}`}
      onClick={() => {
        if (lesson.languages.length > 1) choose(language);
        void goToLesson(lesson.id, language);
      }}
      className={cn(
        "flex items-center justify-center gap-1 text-[12px] font-semibold transition-colors duration-200",
        done
          ? cn("filled text-white dark:text-background", c ? "bg-c hover:bg-c-hover" : "bg-cpp hover:bg-cpp-hover")
          : cn("font-normal text-muted-foreground hover:text-foreground", c ? "border border-c/35 bg-c/5 hover:bg-c/28" : "border border-cpp/35 bg-cpp/5 hover:bg-cpp/28"),
        next && cn("border-0 font-semibold text-foreground inset-ring-2", c ? "bg-c/10 inset-ring-c" : "bg-cpp/10 inset-ring-cpp"),
        className,
      )}
    >
      {done && <Check className="size-[1em]" strokeWidth={3.2} />}
      {languageNames[language]}
    </button>
  );
}
