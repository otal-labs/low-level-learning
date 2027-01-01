import { cn } from "cn";
import { ChartNoAxesColumn, Check, ChevronRight } from "lucide-react";
import { Fragment, type ReactNode, useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { languageNames } from "../lib/app";
import { words } from "../lib/store";
import { type Day, type Language, type Overview, Stats } from "../mygo";
import { Hint } from "../shell/hint";
import { type Chart, type Lesson, plural, says, totals } from "./says";
import { dayName, lasted, monthName, monthsOf, type Week, weeksOf } from "./weeks";

const fills: Record<Language, string> = { c: "bg-c", cpp: "bg-cpp" };

/** Opens how the learning went over time. */
export function StatsButton() {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button size="pill-sm" variant="ghost" className="-mr-3.5 text-muted-foreground">
          <ChartNoAxesColumn data-icon="inline-start" /> Your progress over time
        </Button>
      </DialogTrigger>
      <DialogContent className="flex max-h-[calc(100vh-48px)] w-[min(760px,calc(100vw-48px))] max-w-none flex-col gap-0 overflow-hidden rounded-3xl p-0 sm:max-w-none [&>[data-slot=dialog-close]]:top-[17px] [&>[data-slot=dialog-close]]:right-[14px]">
        <DialogTitle className="shrink-0 px-7 pt-5 pb-3 text-[17px] leading-6 font-[620] tracking-[-0.01em]">Your progress over time</DialogTitle>
        <DialogDescription className="sr-only">Days, lessons and questions so far.</DialogDescription>
        <Everything />
      </DialogContent>
    </Dialog>
  );
}

function Everything() {
  const [all, setAll] = useState<Overview | null>(null);
  const [error, setError] = useState("");
  const [open, setOpen] = useState(false);
  const others = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const view = others.current?.parentElement;
    // scrollIntoView would move the dialog too.
    if (open && view) view.scrollTop += others.current!.getBoundingClientRect().top - view.getBoundingClientRect().top;
  }, [open]);
  useEffect(() => void Stats.overview().then(setAll, (err) => setError(words(err))), []);
  if (error) return <p role="alert" className="px-7 pb-8 text-sm text-destructive select-text">{error}</p>;
  if (!all) return null;
  if (!all.days?.length)
    return <p className="mx-auto max-w-[44ch] px-7 pt-16 pb-24 text-center text-sm leading-relaxed text-balance text-muted-foreground">Nothing yet. Open a lesson, and from today on you find here when you learned, what you finished and what took longest.</p>;
  const weeks = weeksOf(all.days);
  const first = says(all);
  const sum = totals(all);
  const charts: Record<Chart, ReactNode> = {
    days: <Days weeks={weeks} />,
    weeks: weeks.length > 1 && weeks.some((w) => w.c + w.cpp) && <Finished weeks={weeks} />,
    checks: all.lessons?.some((l) => l.checks) && <Checks lessons={all.lessons} first={first?.chart === "checks" ? first.lessons : undefined} />,
    lessons: all.lessons?.some((l) => l.seconds) && <Lessons lessons={all.lessons.filter((l) => l.seconds)} />,
  };
  const [next, ...rest] = (["days", "weeks", "checks", "lessons"] as const).filter((c) => c !== first?.chart && charts[c]);
  return (
    <>
      <div className="fade-y min-h-0 flex-1 overflow-y-auto overscroll-contain px-7 pb-8" tabIndex={0} role="region" aria-label="Your progress over time">
        {first && (
          <section aria-label="First">
            <p className="max-w-[32ch] pt-2 pb-1 text-[28px] leading-[1.22] font-[620] tracking-[-0.022em] text-balance">{first.text}</p>
            {charts[first.chart]}
          </section>
        )}
        {sum.length > 0 && <p className={cn("text-[13px] leading-5 text-muted-foreground", first ? "mt-7 border-t pt-3.5" : "pt-1")}>So far: {sum.join(" · ")}</p>}
        {/* One more that is open, and the rest for whoever wants to know. */}
        {next && charts[next]}
        {open && <div ref={others}>{rest.map((c) => <Fragment key={c}>{charts[c]}</Fragment>)}</div>}
        <p className="mt-9 max-w-[62ch] text-[13px] leading-5 text-muted-foreground">Time counts while a lesson is open, the window is in front and you do something in it.</p>
      </div>
      {rest.length > 0 && (
        <div className="shrink-0 border-t px-7 py-3">
          <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="flex w-fit items-center gap-1.5 rounded-md py-1 text-[13px] text-muted-foreground hover:text-foreground">
            {open ? "Fewer charts" : "More charts"} <ChevronRight className={cn("size-3.5 transition-transform duration-150", open && "-rotate-90")} />
          </button>
        </div>
      )}
    </>
  );
}

const Part = ({ title, children }: { title: string; children: ReactNode }) => (
  <section className="mt-9">
    <h3 className="mb-3 text-sm font-[560]">{title}</h3>
    {children}
  </section>
);

const More = ({ children, onClick }: { children: ReactNode; onClick: () => void }) => (
  <button type="button" onClick={onClick} className="mt-2.5 rounded-md text-[13px] leading-5 underline decoration-ring/60 underline-offset-4 hover:decoration-foreground">
    {children}
  </button>
);

/** One hue, stronger with the time. */
const depth = (seconds: number) => (seconds < 15 * 60 ? 10 : seconds < 45 * 60 ? 17 : seconds < 90 * 60 ? 24 : 32);

/** What stands in a day: its time, or what else happened. */
const said = (d: Day) => (d.seconds >= 30 ? lasted(d.seconds) : d.c + d.cpp ? `${d.c + d.cpp} finished` : d.checks ? plural(d.checks, "check") : d.questions ? `${d.questions} asked` : d.again ? `${d.again} again` : d.seconds ? "a moment" : "");

const told = (d: Day) =>
  [d.seconds > 0 && lasted(d.seconds), d.c > 0 && `${d.c} in C finished`, d.cpp > 0 && `${d.cpp} in C++ finished`, d.checks > 0 && plural(d.checks, "check"), d.questions > 0 && plural(d.questions, "question"), d.again > 0 && `${d.again} looked at again`].filter(Boolean).join(", ");

function Days({ weeks }: { weeks: Week[] }) {
  const [all, setAll] = useState(false);
  const shown: (Week | { start: string; empty: number })[] = [];
  let used = 0;
  // Weeks without a lesson are one thin row, however many there are.
  for (const w of weeks.toReversed()) {
    const last = shown.at(-1);
    if (w.days.some((d) => d && said(d))) {
      if (!all && used++ === 5) break;
      shown.push(w);
    } else if (last && "empty" in last) last.empty++;
    else shown.push({ start: w.start, empty: 1 });
  }
  if ("empty" in (shown.at(-1) ?? {}) && !all) shown.pop();
  return (
    <Part title="Days">
      <table className="-mx-1 w-[calc(100%+8px)] table-fixed border-separate border-spacing-1 text-[13px]">
        <thead>
          <tr className="text-left text-muted-foreground">
            <th scope="col" className="w-[74px] font-normal"><span className="sr-only">Week from</span></th>
            {["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"].map((d) => (
              <th key={d} scope="col" className="pl-2 font-normal">{d}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {shown.map((w) => "empty" in w ? (
            <tr key={w.start}>
              <td />
              <td colSpan={7} className="h-6 rounded-md bg-cell/25 dark:bg-cell/40 px-2 text-muted-foreground">{w.empty === 1 ? "A week" : `${w.empty} weeks`} without a lesson</td>
            </tr>
          ) : (
            <tr key={w.start}>
              <th scope="row" className="text-left font-normal text-muted-foreground tabular-nums">{dayName(w.start)}</th>
              {w.days.map((d, i) => {
                const text = d && said(d);
                if (!d || !text) return <td key={i} className={cn("h-9 rounded-md", d && "bg-cell/45 dark:bg-cell/75")} />;
                return (
                  <Hint key={i} label={`${dayName(d.date, true)}: ${told(d)}`}>
                    <td className="h-9 truncate rounded-md px-2 tabular-nums" style={{ background: `color-mix(in srgb, var(--primary) ${depth(d.seconds)}%, transparent)` }}><span aria-hidden>{text}</span><span className="sr-only">{told(d)}</span></td>
                  </Hint>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
      {!all && weeks.length > shown.reduce((n, w) => n + ("empty" in w ? w.empty : 1), 0) && <More onClick={() => setAll(true)}>Show all {weeks.length} weeks</More>}
    </Part>
  );
}

const Key = ({ language }: { language: Language }) => (
  <span className="inline-flex items-center gap-1.5">
    <i aria-hidden className={cn("size-2.5 rounded-[calc(3px*var(--corner))]", fills[language])} /> {languageNames[language]}
  </span>
);

/** What was finished in each week, or in each month of a longer time, C below C++. */
function Finished({ weeks }: { weeks: Week[] }) {
  const long = weeks.length > 20;
  const shown = long ? monthsOf(weeks.flatMap((w) => w.days.filter((d) => d !== null))).slice(-18) : weeks;
  const name = (at: { start: string }) => (long ? monthName(at.start) : dayName(at.start));
  const most = Math.max(...shown.map((w) => w.c + w.cpp));
  const [high, wide] = [Math.min(96, most * 24), 640 / Math.max(shown.length, 8)];
  const bar = Math.min(24, wide * 0.6);
  return (
    <Part title={long ? "Finished in each month" : "Finished in each week"}>
      <p aria-hidden className="mb-2 flex gap-4 text-[13px] text-muted-foreground">
        <Key language="c" /> <Key language="cpp" />
      </p>
      <svg aria-hidden viewBox={`0 0 640 ${high + 40}`} className="w-full overflow-visible">
        {shown.map((w, i) => {
          const middle = (i + 0.5) * wide;
          const at = middle - bar / 2;
          const [c, cpp] = [(w.c / most) * high, (w.cpp / most) * high];
          const top = high + 18 - c - cpp;
          // Every second date where they would touch.
          const dated = (shown.length - 1 - i) % Math.ceil((long ? 32 : 48) / wide) === 0;
          return (
            <Hint key={w.start} label={`${long ? name(w) : `Week from ${name(w)}`}: ${w.c} in C, ${w.cpp} in C++`}>
              <g>
                <rect x={i * wide} y={0} width={wide} height={high + 18} fill="transparent" />
                {w.c > 0 && <rect x={at} y={high + 18 - c} width={bar} height={c} rx={3} className="fill-c" />}
                {w.cpp > 0 && <rect x={at} y={top} width={bar} height={Math.max(cpp - (w.c ? 2 : 0), 1)} rx={3} className="fill-cpp" />}
                {w.c + w.cpp > 0 && <text x={middle} y={top - 6} textAnchor="middle" className="fill-foreground text-[12px] tabular-nums">{w.c + w.cpp}</text>}
                {dated && <text x={middle} y={high + 36} textAnchor="middle" className="fill-muted-foreground text-[12px]">{name(w)}</text>}
              </g>
            </Hint>
          );
        })}
        <line x1={0} x2={shown.length * wide} y1={high + 18.5} y2={high + 18.5} className="stroke-border" />
      </svg>
      <table className="sr-only">
        <caption>Lessons finished in each {long ? "month" : "week"}</caption>
        <thead><tr><th scope="col">{long ? "Month" : "Week from"}</th><th scope="col">C</th><th scope="col">C++</th></tr></thead>
        <tbody>{shown.map((w) => <tr key={w.start}><th scope="row">{name(w)}</th><td>{w.c}</td><td>{w.cpp}</td></tr>)}</tbody>
      </table>
    </Part>
  );
}

const inLanguage = (l: Lesson) => (
  <>
    {l.title} <span className="text-[13px] text-muted-foreground">{languageNames[l.language]}</span>
  </>
);

/** A cell for every check until it passed. The ones that the sentence is about come first, then the most. */
function Checks({ lessons, first = [] }: { lessons: Lesson[]; first?: Lesson[] }) {
  const [all, setAll] = useState(false);
  const checked = [...first, ...lessons.filter((l) => l.checks && !first.includes(l)).sort((a, b) => b.checks - a.checks)];
  if (!checked.length) return null;
  const shown = all ? checked : checked.slice(0, 6);
  const most = Math.max(...checked.map((l) => l.checks));
  return (
    <Part title="Checks until it passed">
      <table className="w-full text-left text-[13px]">
        <thead className="sr-only"><tr><th scope="col">Lesson</th><th scope="col">Checks</th></tr></thead>
        <tbody>
          {shown.map((l, i) => (
            <Fragment key={`${l.lessonId} ${l.language}`}>
            {first.length > 0 && i === first.length && <tr aria-hidden className="h-4" />}
            <tr className="h-9">
              <th scope="row" className={cn("w-px max-w-[280px] truncate pr-5 text-sm whitespace-nowrap", first.includes(l) ? "font-[560]" : "font-normal")}>{inLanguage(l)}</th>
              <td>
                <span className="flex items-center gap-3">
                  {/* Many are narrower, so that the longest row still fits. */}
                  <span aria-hidden className="flex gap-[3px]">
                    {Array.from({ length: Math.min(l.checks, 40) }, (_, i) => {
                      const passed = l.passed && i === l.checks - 1;
                      return (
                        <i key={i} className={cn("grid h-4 place-items-center rounded-[calc(3px*var(--corner))] text-background", passed ? fills[l.language] : "border border-foreground/25")} style={{ width: most > 16 ? 6 : 16 }}>
                          {passed && most <= 16 && <Check className="size-3" strokeWidth={3} />}
                        </i>
                      );
                    })}
                  </span>
                  <span className="shrink-0 text-muted-foreground tabular-nums">{l.passed ? (l.checks === 1 ? "On the first try" : l.checks) : `${l.checks} so far`}</span>
                </span>
              </td>
            </tr>
            </Fragment>
          ))}
        </tbody>
      </table>
      {!all && checked.length > shown.length && <More onClick={() => setAll(true)}>Show all {checked.length}</More>}
    </Part>
  );
}

function Lessons({ lessons }: { lessons: Lesson[] }) {
  const [all, setAll] = useState(false);
  const most = Math.max(...lessons.map((l) => l.seconds), 15 * 60); // a minute is no long bar, also when it is all there is
  if (!lessons.length) return null;
  const shown = all ? lessons : lessons.slice(0, 6);
  return (
    <Part title="What took longest">
      <table className="w-full text-left text-[13px]">
        <thead className="sr-only"><tr><th scope="col">Lesson</th><th scope="col">Time</th></tr></thead>
        <tbody>
          {shown.map((l) => (
            <tr key={`${l.lessonId} ${l.language}`} className="h-9">
              <th scope="row" className="w-px max-w-[280px] truncate pr-5 text-sm font-normal whitespace-nowrap">
                {inLanguage(l)}
              </th>
              <td className="pr-4">
                <span className="flex items-center gap-2.5">
                  <i aria-hidden className={cn("h-3 min-w-1 rounded-[calc(4px*var(--corner))]", fills[l.language])} style={{ width: `${(l.seconds / most) * 62}%` }} />
                  <span className="shrink-0 tabular-nums">{lasted(l.seconds)}</span>
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {!all && lessons.length > shown.length && <More onClick={() => setAll(true)}>Show all {lessons.length}</More>}
    </Part>
  );
}
