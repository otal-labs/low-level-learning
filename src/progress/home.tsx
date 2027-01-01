import { cn } from "cn";
import { ArrowRight, Check, ChevronRight } from "lucide-react";
import { type CSSProperties, useState } from "react";
import { Button } from "@/components/ui/button";
import { LookAgain } from "../again/again";
import { goToLesson } from "../chat/threads";
import { app, findLesson, languageNames, minutes } from "../lib/app";
import { allLessons, type Next, whatNext } from "../lib/next";
import { remembered } from "../lib/store";
import type { Language, LessonProgress, StageProgress } from "../mygo";
import { chosen } from "../editor/work";
import { TitleBytes } from "../lesson/title";
import { StatsButton } from "../stats/stats";
import { Programs } from "../system/system";
import { Cells } from "./cells";
import { Byte } from "./tick";

export function Home() {
  const stages = app.use((a) => a.stages);
  const error = app.use((a) => a.stagesError);
  if (error)
    return (
      <div className="middle-700 px-6 pt-24">
        <h1 className="text-[28px] font-[640] tracking-[-0.022em]">Your progress could not be read</h1>
        <p className="mt-3 max-w-[52ch] text-[15px] leading-relaxed text-muted-foreground select-text">{error}</p>
      </div>
    );
  return stages && <Stages stages={stages} />;
}

/** What was finished and what came next when the page was opened. A tick changes neither before the next visit, so that nothing
 * moves away under the pointer. */
interface Visit {
  next?: Next;
  finished: Set<string>;
  first: boolean;
}

function visit(stages: StageProgress[]): Visit {
  const last = findLesson(stages, remembered("lesson"));
  const all = allLessons(stages);
  const was = (remembered("lesson language") || chosen()) as Language;
  return {
    next: last && last.lesson.languages.includes(was) && !last.ticks[was].done ? { progress: last, language: was } : whatNext(stages, last && last.lesson.languages.length > 1 ? was : chosen(), last?.lesson.id),
    finished: new Set(all.filter((l) => l.done).map((l) => l.lesson.id)),
    first: !last && !all.some((l) => l.ticks.c.done || l.ticks.cpp.done),
  };
}

function Stages({ stages }: { stages: StageProgress[] }) {
  const [now] = useState(() => visit(stages));
  const next = now.next && findLesson(stages, now.next.progress.lesson.id);
  let number = 0;
  return (
    <div className="middle-700 px-6 select-none pt-[clamp(60px,8vh,72px)] pb-12 [@media(max-height:820px)]:pt-9">
      {next ? <GoOn next={next} language={now.next!.language} stages={stages} first={now.first} /> : <h1 className="text-[30px] font-[640] tracking-[-0.024em]">You finished every stage</h1>}
      <Programs className="mt-5 rounded-3xl bg-sunken px-5 py-4" />
      <LookAgain />
      <Course stages={stages} />
      <section aria-label="Stages" className="mt-5">
        {stages
          .filter((s) => !s.highlighted)
          .map((stage) => (
            <Stage key={stage.id} stage={stage} number={++number} now={now} />
          ))}
      </section>
      {stages
        .filter((s) => s.highlighted)
        .map((stage) => (
          <section key={stage.id} aria-label={stage.title} className="-mx-5 mt-10 rounded-3xl bg-sunken px-5 py-2">
            <Stage stage={stage} now={now} />
          </section>
        ))}
    </div>
  );
}

/** The languages of a lesson that are not ticked yet. */
const left = ({ lesson, ticks }: LessonProgress) => lesson.languages.filter((l) => !ticks[l].done);
const open = (progress: LessonProgress, language?: Language) => {
  const languages = left(progress);
  void goToLesson(progress.lesson.id, language ?? (languages.length === 1 ? languages[0] : undefined));
};

function GoOn({ next, language, stages, first }: { next: LessonProgress; language: Language; stages: StageProgress[]; first: boolean }) {
  const { lesson } = next;
  const { done } = next.ticks[language];
  const names = left(next).map((l) => languageNames[l]);
  const after = done ? whatNext(stages, lesson.languages.length > 1 ? language : chosen(), lesson.id) : undefined;
  return (
    <section className={cn("lesson-block -mx-4 overflow-hidden rounded-3xl", language === "c" ? "[--tone:var(--c)]" : "[--tone:var(--cpp)]")}>
      <div className="flex gap-6 p-6 [@media(max-height:820px)]:p-4">
      <Byte progress={next} next={left(next).find((l) => l === language) ?? left(next)[0]} large />
      <div className="min-w-0 flex-1">
      <p className="text-[13px] text-muted-foreground">
        {first ? "Start with" : "Go on with"} {stages.find((s) => s.id === lesson.stage)?.title}
      </p>
      <h1 className="mt-1 font-mono text-[29px] leading-[1.2] font-[680] tracking-[-0.03em] text-balance">{lesson.title}</h1>
      <p className="mt-2 max-w-[54ch] text-[15px] leading-relaxed text-muted-foreground">{lesson.summary}</p>
      <div className="mt-5 flex items-center gap-4 [@media(max-height:820px)]:mt-3">
        {/* In the colour of the language, as everything in this block. */}
        <Button size="pill" className={language === "c" ? "filled bg-c text-background hover:bg-c-hover" : "filled bg-cpp text-background hover:bg-cpp-hover"} onClick={() => (after ? open(after.progress, after.language) : open(next, language))}>
          {after?.progress.lesson.id === lesson.id ? `Do it in ${languageNames[after.language]}` : after ? `Next: ${after.progress.lesson.title}${after.language !== language ? ` in ${languageNames[after.language]}` : ""}` : "Open the lesson"}
          <ArrowRight data-icon="inline-end" />
        </Button>
        <span className="text-[13px] text-muted-foreground tabular-nums">
          {next.done ? "This one is finished" : done ? `This one is finished in ${languageNames[language]}` : names.length < lesson.languages.length ? `${minutes(next)} · ${languageNames[lesson.languages.find((l) => next.ticks[l].done)!]} is done, ${names[0]} to go` : `${minutes(next)} · ${names.join(" and ")}`}
        </span>
      </div>
      {first && <p className="mt-6 max-w-[58ch] text-[13px] leading-5 text-muted-foreground">Every lesson has two halves, one in C and one in C++. Press the half you want to begin with. It fills up once the checks of its exercise pass.</p>}
      </div>
      </div>
      <TitleBytes text={lesson.title} language={language} />
    </section>
  );
}

/** The whole course in one line: a byte for every lesson. */
const what = "A mark for every lesson, stage by stage, C above C++. One in a single piece is in one language only.";

function Course({ stages }: { stages: StageProgress[] }) {
  const all = allLessons(stages);
  const done = all.filter((l) => l.done).length;
  // Two pixels between the marks of a stage.
  const inside = 2 * (all.length - stages.length);
  return (
    <section aria-label="The whole course" className="mt-10 [@media(max-height:820px)]:mt-5">
      <div className="flex items-center justify-between gap-4">
      <p className="text-[13px] leading-5 text-muted-foreground tabular-nums">
        {done > 0 ? `${done} of ${all.length} lessons finished` : `${all.length} lessons, from a first program to a small web server`}
      </p>
      <StatsButton />
      </div>
      {/* Every mark has the same whole pixels, and what is left over goes into the gaps between the stages. */}
      <span className="mt-2 flex [container-type:inline-size]" style={{ "--mark": `round(down, (100cqi - ${inside + 5 * (stages.length - 1)}px) / ${all.length}, 1px)`, "--left": `(100cqi - ${inside}px - var(--mark) * ${all.length})` } as CSSProperties}>
        {stages.map((s, i) => (
          <span key={s.id} className="flex shrink-0 flex-col gap-1" style={{ marginLeft: i ? `calc(round(down, var(--left) * ${i / (stages.length - 1)}, 1px) - round(down, var(--left) * ${(i - 1) / (stages.length - 1)}, 1px))` : undefined }}>
            <span aria-hidden className="h-4 text-[12px] leading-4 text-muted-foreground tabular-nums">{s.highlighted ? "Bridge" : stages.filter((o) => !o.highlighted).indexOf(s) + 1}</span>
            <Cells lessons={s.lessons} tiny />
          </span>
        ))}
      </span>
      <p className="mt-2 text-[13px] leading-5 text-muted-foreground">{what}</p>
    </section>
  );
}

function Stage({ stage, number, now }: { stage: StageProgress; number?: number; now: Visit }) {
  const [shown, setShown] = useState(stage.lessons.some((l) => l.lesson.id === now.next?.progress.lesson.id));
  const [all, setAll] = useState(false);
  const empty = stage.lessons.length === 0;
  const count = (l: Language) => stage[l].total > 0 && ` ${languageNames[l]}: ${stage[l].done} of ${stage[l].total}.`;
  const finished = stage.lessons.filter((l) => now.finished.has(l.lesson.id));
  const complete = !empty && finished.length === stage.lessons.length;
  // A stage that is complete has nothing to fold away.
  const folded = complete || all ? [] : finished;
  return (
    <div className="border-b last:border-0">
      <h2>
        <button type="button" aria-expanded={shown} disabled={empty} onClick={() => setShown(!shown)} className="group flex w-full items-start gap-3 rounded-lg py-4 text-left disabled:cursor-default">
          <span className={cn("w-4 shrink-0 text-[15px] text-muted-foreground tabular-nums", !number && "hidden")}>{number}</span>
          <span className="min-w-0 flex-1">
            <span className="flex items-center gap-4">
              <span className="flex-1 text-[15px] font-[560] tracking-[-0.006em] decoration-ring/60 underline-offset-4 group-enabled:group-hover:underline">{stage.title}</span>
              {empty ? (
                <span className="text-[13px] text-muted-foreground">No lessons yet</span>
              ) : (
                <span className="sr-only">
                  {count("c")}
                  {count("cpp")}
                </span>
              )}
              {complete && <Check aria-hidden className="size-4 text-good" strokeWidth={2.4} />}
              {!empty && <Arrow open={shown} className="-ml-2" />}
            </span>
            <span className="mt-1 block text-[13px] leading-5 text-muted-foreground">{stage.summary}</span>
          </span>
        </button>
      </h2>
      {shown && (
        <div className={cn("arrive pb-6", number && "pl-7")}>
          {!complete && finished.length > 0 && (
            <button type="button" aria-expanded={all} onClick={() => setAll(!all)} className="mb-3 flex w-full items-center gap-3 rounded-md text-left text-[13px] text-muted-foreground transition-colors duration-100 hover:text-foreground">
              <Cells lessons={finished} />
              <span className="flex-1">
                Finished already
              </span>
              <Arrow open={all} />
            </button>
          )}
          <ul className="space-y-2">
            {stage.lessons
              // The one to do now stands at the top of the page.
              .filter((l) => !folded.includes(l) && l.lesson.id !== now.next?.progress.lesson.id)
              .map((l) => (
                <Lesson key={l.lesson.id} progress={l} />
              ))}
          </ul>
        </div>
      )}
    </div>
  );
}

/** Its picture has room around it, which would end before the edge of the column. */
const Arrow = ({ open, className }: { open: boolean; className?: string }) => (
  <ChevronRight className={cn("size-4 shrink-0 text-muted-foreground transition-transform duration-150", "-mr-[3px]", open && "rotate-90", className)} />
);

/** Its height is the same with and without ticks. */
function Lesson({ progress }: { progress: LessonProgress }) {
  const { lesson, done } = progress;
  return (
    <li className="flex items-center gap-4">
      <Byte progress={progress} />
      <button type="button" onClick={() => open(progress)} className="group flex min-w-0 flex-1 items-center gap-4 rounded-lg text-left">
        <span className="min-w-0 flex-1">
          <span className={cn("block truncate font-mono text-[14px] leading-[22px] tracking-[-0.02em] decoration-ring/60 underline-offset-4 group-hover:underline", done ? "text-muted-foreground" : "font-[620]")}>{lesson.title}</span>
          <span className="block truncate text-[13px] leading-5 text-muted-foreground">{lesson.summary}</span>
        </span>
        {!done && <span className="shrink-0 text-[13px] text-muted-foreground tabular-nums">{minutes(progress)}</span>}
      </button>
    </li>
  );
}
