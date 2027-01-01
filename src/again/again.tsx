import { ArrowRight, X } from "lucide-react";
import { useEffect, useRef } from "react";
import { Button } from "@/components/ui/button";
import { goToLesson } from "../chat/threads";
import { goToSection, quiz } from "../lesson/place";
import { Line, Quiz } from "../lesson/quiz";
import { app, languageNames } from "../lib/app";
import { Keep } from "../lib/kept";
import type { AgainQuestion } from "../mygo";
import { Hint } from "../shell/hint";
import { answer, begin, look, notNow } from "./state";

/** On Home, when questions of finished lessons are due. */
export function LookAgain() {
  const { length } = look.use((l) => l.due);
  const on = app.use((a) => a.settings?.lookAgain);
  if (!on || !length) return null;
  const minutes = Math.ceil(length / 2);
  return (
    <section aria-label="Look again" className="mt-4 flex items-center justify-between gap-4">
      <button type="button" onClick={begin} className="group flex min-w-0 items-center gap-2 rounded-lg text-left text-[15px] leading-6">
        <span>
          Look again: {length === 1 ? "1 question" : `${length} questions`}, about {minutes === 1 ? "a minute" : `${minutes} minutes`}
        </span>
        <ArrowRight className="size-4 shrink-0 text-muted-foreground transition-transform duration-150 group-hover:translate-x-0.5" />
      </button>
      <Button size="pill-sm" variant="ghost" className="-mr-3.5 text-muted-foreground" onClick={notNow}>
        Not now
      </Button>
    </section>
  );
}

const home = () => app.set({ view: "home" });
const quietly = { preventScroll: true, focusVisible: false } as FocusOptions;

function openAt({ lessonId, language }: AgainQuestion) {
  void goToLesson(lessonId, language, "lesson");
  goToSection(lessonId, quiz, language);
}

/** Questions of finished lessons, one at a time, and then how they went. */
export function Again() {
  const { asked, at } = look.use((l) => l);
  const top = useRef<HTMLDivElement>(null);
  const next = useRef<HTMLButtonElement>(null);
  const now = asked[at];
  const answered = now?.right !== undefined;
  // What had the keys is gone or cannot be pressed any more.
  useEffect(() => (answered ? next : top).current?.focus(quietly), [at, answered]);
  return (
    <div ref={top} tabIndex={-1} role="region" aria-label="Look again" className="middle-700 px-6 pt-[clamp(60px,8vh,72px)] pb-12 outline-none">
      {now ? (
        <div key={at} className="arrive">
          <div className="mb-4 flex items-center justify-between gap-4 text-[13px] leading-5 text-muted-foreground">
            <p>
              {now.question.title} in {languageNames[now.question.language]}
            </p>
            <p className="-mr-1.5 flex shrink-0 items-center gap-2 tabular-nums">
              {asked.length > 1 && `${at + 1} of ${asked.length}`}
              <Hint label="Stop here. What you answered is kept">
                <Button variant="ghost" size="icon-pill" aria-label="Stop here" onClick={home}>
                  <X />
                </Button>
              </Hint>
            </p>
          </div>
          <Keep of={now}>
            <Quiz card={now.question.card} name="again" onAnswer={(right) => void answer(at, right)} />
          </Keep>
          {answered && (
            <div className="arrive mt-5 flex items-center justify-between gap-4">
              <Button size="pill" variant="ghost" className="-ml-5 text-muted-foreground" onClick={() => openAt(now.question)}>
                Open the lesson
              </Button>
              <Button ref={next} size="pill" onClick={() => look.set({ at: at + 1 })}>
                {at + 1 < asked.length ? "Next question" : "See how it went"} <ArrowRight data-icon="inline-end" />
              </Button>
            </div>
          )}
        </div>
      ) : (
        <End />
      )}
    </div>
  );
}

function End() {
  const { asked } = look.use((l) => l);
  return (
    <div className="arrive">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-[28px] font-[640] tracking-[-0.022em]">Done for today</h1>
        <Button size="pill" onClick={home}>
          Back to Home
        </Button>
      </div>
      {[true, false].map((right) => {
        const these = asked.filter((a) => a.right === right);
        return (
          these.length > 0 && (
            <section key={`${right}`} className="mt-8">
              <h2 className="border-b pb-2 text-[13px] leading-5 text-muted-foreground">{right ? "You knew" : "These come back first"}</h2>
              <ul>
                {these.map(({ question, days }) => (
                  <li key={question.lessonId + question.key} className="flex items-baseline justify-between gap-8 border-b py-3.5 last:border-0">
                    <div className="min-w-0">
                      <Line html={question.card.question} className="text-[15px] leading-relaxed select-text" />
                      <button type="button" onClick={() => openAt(question)} className="mt-0.5 block rounded-md text-left text-[13px] leading-5 text-muted-foreground underline decoration-ring/60 underline-offset-4 hover:text-foreground">
                        {question.title} in {languageNames[question.language]}
                      </button>
                    </div>
                    <span className="shrink-0 text-[13px] text-muted-foreground tabular-nums">{days === undefined ? "Not saved" : days === 1 ? "Again tomorrow" : `Again after ${days} days`}</span>
                  </li>
                ))}
              </ul>
            </section>
          )
        );
      })}
    </div>
  );
}
