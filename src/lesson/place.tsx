import { ChevronDown } from "lucide-react";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { work } from "../editor/work";
import type { Language, OpenLesson } from "../mygo";
import { onCloseAutoFocus } from "../shell/focus";
import { store } from "../lib/store";
import { show, useVisible } from "../shell/layout";

/** The end of a lesson has headings of its own, after those of the text. */
export const exercise = "Exercise";
export const quiz = "A short quiz";

interface Spot {
  /** The section one reads in, from 0, and -1 above the first. */
  at: number;
  /** A section to go to, once its lesson is there. */
  go: { lessonId: string; section: string; language?: Language } | null;
}

export const spot = store<Spot>({ at: -1, go: null });

const known = new WeakMap<OpenLesson, string[]>();
/** The headings of a lesson, in order. */
export function sectionsOf(open: OpenLesson) {
  let all = known.get(open);
  if (!all) {
    const page = new DOMParser().parseFromString(open.text.map((b) => (b.kind === "text" ? b.html : b.kind === "remember" ? "<h2>Remember</h2>" : "")).join(""), "text/html");
    all = [...page.querySelectorAll("h2")].map((h) => h.textContent ?? "");
    known.set(open, (all = [...all, exercise, ...(open.quiz.length ? [quiz] : [])]));
  }
  return all;
}

export function goToSection(lessonId: string, section: string, language?: Language) {
  spot.set({ go: { lessonId, section, language } });
  work.set({ tab: "lesson" });
  show("lesson");
}

/** The lesson's name, how far one is in it, and the way to each of its sections. */
export function Place() {
  const { open } = work.use((w) => w);
  const reading = useVisible("lesson");
  const at = spot.use((s) => s.at);
  if (!open) return null;
  const sections = sectionsOf(open);
  return (
    <DropdownMenu>
      <DropdownMenuTrigger aria-label={`${open.lesson.title}, sections`} className="flex h-8 min-w-0 items-center gap-2 rounded-(--pill) px-3 text-sm transition-colors duration-100 hover:bg-accent data-open:chosen">
        <span className="truncate font-mono text-[13px] font-[620] tracking-[-0.02em]">{open.lesson.title}</span>
        {reading && at >= 0 && (
          <span className="shrink-0 text-[13px] text-muted-foreground tabular-nums">
            {at + 1} of {sections.length}
          </span>
        )}
        <ChevronDown className="size-3.5 shrink-0 text-muted-foreground" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="max-h-[70vh] w-[26rem] max-w-[90vw] overflow-y-auto" onCloseAutoFocus={onCloseAutoFocus}>
        <DropdownMenuItem onSelect={() => goToSection(open.lesson.id, "")} className="gap-3 py-2 text-muted-foreground">
          <span className="w-4 shrink-0" /> From the beginning
        </DropdownMenuItem>
        {sections.map((name, i) => (
          <DropdownMenuItem key={i} aria-current={reading && i === at ? "location" : undefined} onSelect={() => goToSection(open.lesson.id, name)} className="gap-3 py-2 aria-[current]:chosen aria-[current]:font-[560]">
            <span className="w-4 shrink-0 text-right text-[13px] font-normal text-muted-foreground tabular-nums">{i + 1}</span>
            <span className="truncate">{name}</span>
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
