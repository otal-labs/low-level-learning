import { cn } from "cn";
import { ArrowLeft, ArrowRight, Check, Code } from "lucide-react";
import { type RefObject, useEffect, useLayoutEffect, useRef } from "react";
import { Button } from "@/components/ui/button";
import { goToLesson } from "../chat/threads";
import { chosen, placeOf, work } from "../editor/work";
import { app, findLesson, languageNames, minutes, setDone } from "../lib/app";
import { allLessons } from "../lib/next";
import { remember, remembered } from "../lib/store";
import { show } from "../shell/layout";
import { LessonTerminal } from "../system/system";
import type { LessonProgress, OpenLesson } from "../mygo";
import { Blocks } from "./blocks";
import { Hints } from "./hints";
import { exercise, quiz, sectionsOf, spot } from "./place";
import { Line, Quiz } from "./quiz";
import { Title } from "./title";

export function Lesson({ open }: { open: OpenLesson }) {
  const { lesson, language } = open;
  const stages = app.use((a) => a.stages);
  const progress = findLesson(stages, lesson.id);
  // Back and on in the order of the course. What to do next after a check is another question, which whatNext answers.
  const all = allLessons(stages);
  const here = all.findIndex((l) => l.lesson.id === lesson.id);
  const top = useRef<HTMLDivElement>(null);
  const version = placeOf(open);
  usePlace(top, open);
  useSections(top, open);
  // A button that led here is gone, and with it the place the keys go to.
  useEffect(() => {
    if (document.activeElement === document.body) top.current?.focus(quietly);
  }, [version]);

  return (
    <div data-part="lesson" className="h-full">
    <div ref={top} role="region" aria-label={lesson.title} tabIndex={0} className="fade-y relative h-full overflow-y-auto overscroll-contain -outline-offset-2!">
      <article key={version} className="@container middle-692 px-5 pt-7 pb-20">
        <p className="mb-3 text-[13px] text-muted-foreground tabular-nums">
          {stages?.find((s) => s.id === lesson.stage)?.title} · {progress && minutes(progress)}
        </p>
        {progress && lesson.languages.length === 1 && language !== chosen() && <p className="mb-4 rounded-2xl bg-sunken px-4 py-3 text-sm leading-relaxed">This lesson is only in {languageNames[language]}. The ones after it are in {languageNames[chosen()]} again.</p>}
        <Title text={lesson.title} language={language} />
        <LessonTerminal text={open.text?.map((b) => b.html) ?? []} />
        <Blocks blocks={open.text} title={lesson.title} className="lesson-text mt-6" />

        <section aria-label="Exercise" className="mt-14 rounded-3xl bg-sunken">
          <div className="px-5 pt-5 pb-6 [--sunken:var(--background)]">
            <p className="text-[13px] text-muted-foreground">{exercise}</p>
            <h2 className="mt-1 mb-4 text-[24px] font-[640] tracking-[-0.02em]">
              <Line html={open.title} />
            </h2>
            <Blocks blocks={open.task} title={lesson.title} task />
            <Button size="pill" className="mt-6" onClick={() => (show("code"), work.set({ tab: "code", goTo: { file: work.get().file, line: 0, column: 0 } }))}>
              <Code data-icon="inline-start" /> Write it
            </Button>
          </div>
          <Hints open={open} className="border-t px-5 py-4" />
        </section>

        {open.quiz.length > 0 && (
          <section id="quiz" aria-label="Quiz" className="mt-14">
            <h2 className="mb-5 text-[24px] font-[640] tracking-[-0.02em]">{quiz}</h2>
            <div className="space-y-4">
              {open.quiz.map((q, i) => (
                <Quiz key={i} card={q} number={`${i + 1}`} name={`quiz ${i}`} />
              ))}
            </div>
          </section>
        )}

        {progress && (
          <p className="mt-10 flex items-center gap-3 text-[13px] text-muted-foreground">
            {progress.ticks[language].done ? <><Check aria-hidden className="size-4 text-good" /> {languageNames[language]} is done.</> : "Passing the checks of the exercise marks it as done."}
            <button type="button" onClick={() => void setDone(lesson.id, language, !progress.ticks[language].done)} className="rounded-md underline decoration-ring/60 underline-offset-4 hover:text-foreground">
              {progress.ticks[language].done ? "Take it back" : `Mark ${languageNames[language]} as done`}
            </button>
          </p>
        )}

        <footer className="mt-5 flex items-start justify-between gap-6 border-t pt-5">
          <Way to={all[here - 1]} back />
          <Way to={here < 0 ? undefined : all[here + 1]} />
        </footer>
      </article>
    </div>
    </div>
  );
}

/** The page brings the keys here by itself, and a ring is for who came with them. */
const quietly = { preventScroll: true, focusVisible: false } as FocusOptions;

/** The way to the lesson before or after this one. */
function Way({ to, back }: { to?: LessonProgress; back?: boolean }) {
  if (!to) return <span />;
  const Arrow = back ? ArrowLeft : ArrowRight;
  return (
    <button type="button" onClick={() => void goToLesson(to.lesson.id)} className={cn("group flex min-w-0 items-center gap-2.5 rounded-lg text-sm", back ? "text-left" : "flex-row-reverse text-right")}>
      <Arrow className={cn("size-4 shrink-0 text-muted-foreground transition-transform duration-150", back ? "group-hover:-translate-x-0.5" : "group-hover:translate-x-0.5")} />
      <span className="min-w-0">
        <span className="block text-[13px] leading-5 text-muted-foreground">{back ? "Back" : "Next"}</span>
        <span className="block truncate leading-5">{to.lesson.title}</span>
      </span>
    </button>
  );
}

const headingsIn = (node: HTMLElement) => [...node.querySelectorAll<HTMLElement>("h2")];

/** Says which section is read. */
function useSections(scroller: RefObject<HTMLDivElement | null>, open: OpenLesson) {
  useEffect(() => {
    const node = scroller.current!;
    const look = () => {
      const top = node.getBoundingClientRect().top;
      const all = headingsIn(node);
      if (!node.clientHeight) return; // behind another tab
      const end = node.scrollTop > 1 && node.scrollTop + node.clientHeight >= node.scrollHeight - 2;
      // A section begins for the reader a little before its heading reaches the top.
      const at = end ? all.length - 1 : all.findLastIndex((h) => h.getBoundingClientRect().top < top + 140);
      if (spot.get().at !== at) spot.set({ at });
    };
    look();
    const watch = new ResizeObserver(look);
    watch.observe(node);
    node.addEventListener("scroll", look, { passive: true });
    return () => (watch.disconnect(), node.removeEventListener("scroll", look));
  }, [open]);
}


/** Keeps a lesson where it was read: when it comes back, after a restart too, and when its text gets wider, narrower or longer. The place is
 * a piece of the text and how far past its beginning, since pixels mean another one in another width. It is also the only one that scrolls to a
 * section that was asked for, which can be while the lesson is still behind another tab. */
function usePlace(scroller: RefObject<HTMLDivElement | null>, open: OpenLesson) {
  const version = placeOf(open);
  const asked = spot.use((s) => s.go);
  const look = useRef(() => {});
  useLayoutEffect(() => {
    const node = scroller.current!;
    const article = node.firstElementChild!;
    const parts = () => [...article.querySelectorAll<HTMLElement>(":scope > .lesson-text > *, :scope > section, :scope > footer")];
    const key = `place ${version}`;
    const from = remembered(key);
    let [part = -1, past = 0] = from.split(" ").filter(Boolean).map(Number);
    const go = () => {
      if (!node.clientHeight) return;
      const { go: to } = spot.get();
      if (to?.lessonId === open.lesson.id && (!to.language || to.language === open.language)) {
        const heading = headingsIn(node)[sectionsOf(open).indexOf(to.section)];
        const all = parts();
        part = heading ? all.findIndex((p) => p.contains(heading)) : -1;
        past = part < 0 ? 0 : heading!.getBoundingClientRect().top - all[part]!.getBoundingClientRect().top - 28;
        save();
        node.focus(quietly);
        spot.set({ go: null });
      }
      const at = parts()[part];
      node.scrollTop = at ? node.scrollTop + at.getBoundingClientRect().top - node.getBoundingClientRect().top + Math.min(past, at.offsetHeight) : past;
      own = node.scrollTop;
    };
    // Where the page scrolled to by itself. The text grows for a moment after it is there, so that can be short of the place.
    let own = -1;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const save = () => {
      clearTimeout(timer);
      remember(key, `${part} ${Math.round(past)}`);
    };
    const scrolled = () => {
      if (!node.clientHeight || Math.abs(node.scrollTop - own) < 1) return;
      own = -1;
      const top = node.getBoundingClientRect().top + 1;
      const all = parts();
      part = all.findLastIndex((p) => p.getBoundingClientRect().top <= top);
      past = part < 0 ? node.scrollTop : top - 1 - all[part]!.getBoundingClientRect().top;
      clearTimeout(timer);
      timer = setTimeout(save, 150);
    };
    look.current = go;
    go();
    const watch = new ResizeObserver(go);
    watch.observe(article);
    watch.observe(node);
    node.addEventListener("scroll", scrolled, { passive: true });
    return () => {
      if (timer) save();
      watch.disconnect();
      node.removeEventListener("scroll", scrolled);
    };
  }, [version]);
  useEffect(() => look.current(), [asked]);
}
