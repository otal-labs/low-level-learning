import type { Day, Overview } from "../mygo";
import { lasted, weeksOf } from "./weeks";

export type Lesson = NonNullable<Overview["lessons"]>[number];
export type Chart = "days" | "weeks" | "checks" | "lessons";

export interface Sentence {
  text: string;
  /** The chart that shows it, which stands right below. */
  chart: Chart;
  /** The lessons that it is about. */
  lessons?: Lesson[];
}

const names = ["no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"];
const nth = ["", "first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth", "eleventh", "twelfth"];
const few = (n: number) => names[n] ?? String(n);
export const plural = (n: number, one: string, more = `${one}s`) => `${n} ${n === 1 ? one : more}`;
const worded = (n: number, one: string) => `${few(n)} ${n === 1 ? one : `${one}s`}`;
const capital = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
const learned = (d: Day) => d.seconds + d.checks + d.questions + d.again + d.c + d.cpp > 0;

/** Such as "nine lessons in C and five in C++". */
const finished = (c: number, cpp: number) => (c && cpp ? `${worded(c, "lesson")} in C and ${few(cpp)} in C++` : c ? `${worded(c, "lesson")} in C` : `${worded(cpp, "lesson")} in C++`);

/** A time in a sentence, such as "about 25 minutes". */
const about = (seconds: number) => (seconds < 3570 ? `about ${worded(Math.max(1, Math.round(seconds / 60)), "minute")}` : `about ${lasted(Math.round(seconds / 900) * 900)}`);

/**
 * The one thing that the statistics say first, or null when there is none. The kinds are in DESIGN.md, and the first that fits is taken: what is special
 * about today comes before what is true on every day. It never counts what was not done.
 */
export function says({ days, lessons }: Overview): Sentence | null {
  if (!days?.length) return null;
  const sum = (all: Day[], of: (d: Day) => number) => all.reduce((n, d) => n + of(d), 0);
  const [c, cpp] = [sum(days, (d) => d.c), sum(days, (d) => d.cpp)];
  const on = days.flatMap((d, i) => (learned(d) ? [i] : []));
  const today = days.length - 1;
  const weeks = weeksOf(days);

  // Back after three weeks or more, and for two days after that.
  const last = on.at(-1) ?? 0;
  const gap = on.findLast((i, k) => k > 0 && i - on[k - 1]! > 21 && last - i <= 2 && today - i <= 2);
  if (gap !== undefined) {
    const before = on[on.indexOf(gap) - 1]!;
    const kept = [sum(days.slice(0, before + 1), (d) => d.c), sum(days.slice(0, before + 1), (d) => d.cpp)] as const;
    return { text: `Back after ${gap - before} days. ${kept[0] + kept[1] ? `What you finished is all still here: ${finished(...kept)}.` : "Everything is where you left it."}`, chart: kept[0] + kept[1] ? "weeks" : "days" };
  }
  if (today - last > 21 && c + cpp) return { text: `What you finished is all still here: ${finished(c, cpp)}.`, chart: "weeks" };

  if (days.length === 1) {
    const [d] = days as [Day];
    const did = c + cpp ? `${finished(c, cpp)} finished` : d.checks ? `${worded(d.checks, "check")} of your own code` : d.seconds >= 60 ? about(d.seconds) : d.questions ? `${worded(d.questions, "question")} asked` : d.again ? `${worded(d.again, "question")} looked at again` : "";
    return did ? { text: `Your first day: ${did}.`, chart: "days" } : null;
  }
  if (days.length >= 366 && days.length <= 372 && c + cpp) return { text: `You began a year ago. Since then you finished ${finished(c, cpp)}.`, chart: "weeks" };
  if (days.length <= 7 && on.length > 1) return { text: `You learned on ${few(on.length)} days of your first week${c + cpp ? ` and finished ${finished(c, cpp)}` : ""}.`, chart: "days" };

  const now = weeks.at(-1)!;
  if (weeks.length > 2 && now.c + now.cpp > 1 && weeks.slice(0, -1).every((w) => w.c + w.cpp < now.c + now.cpp)) return { text: `This is your best week so far: ${finished(now.c, now.cpp)} finished.`, chart: "weeks" };

  const passed = (lessons ?? []).filter((l) => l.passed && l.checks > 0);
  const title = (l: Lesson) => `${l.title} in ${l.language === "c" ? "C" : "C++"}`;
  const hard = passed.reduce<Lesson | undefined>((a, b) => (b.checks > 2 && b.checks > (a?.checks ?? 0) ? b : a), undefined);
  if (hard) {
    const firsts = passed.filter((l) => l.checks === 1 && l.lessonId !== hard.lessonId);
    const easy = firsts.find((l) => l.language === hard.language) ?? firsts[0];
    return { text: easy ? `${title(hard)} took you ${worded(hard.checks, "check")}. You passed ${title(easy)} on the first try.` : `You passed ${title(hard)} at the ${nth[hard.checks] ?? `${hard.checks}th`} check.`, chart: "checks", lessons: easy ? [hard, easy] : [hard] };
  }
  const longest = lessons?.reduce((a, b) => (b.seconds > a.seconds ? b : a), lessons[0]!);
  if (longest && lessons!.length > 1 && longest.seconds >= 1800) return { text: `You gave ${title(longest)} the most time: ${about(longest.seconds)}.`, chart: "lessons" };
  return c + cpp ? { text: capital(`${finished(c, cpp)} finished so far.`), chart: weeks.length > 1 ? "weeks" : "days" } : null;
}

/** The sum in one quiet line: what there is, and three facts at most. Nothing on the first day, which the sentence has told. */
export function totals({ days, learned }: Overview) {
  if ((days?.length ?? 0) < 2) return [];
  const sum = (of: (d: Day) => number) => days!.reduce((n, d) => n + of(d), 0);
  const [c, cpp, seconds, questions, again] = [sum((d) => d.c), sum((d) => d.cpp), sum((d) => d.seconds), sum((d) => d.questions), sum((d) => d.again)];
  return [seconds >= 60 && `${seconds < 36000 ? lasted(seconds) : `${Math.round(seconds / 3600)} h`} in lessons on ${plural(learned, "day")}`, questions > 0 && `${plural(questions, "question")} to the tutor`, again > 0 && `${plural(again, "quiz question")} repeated`, c + cpp > 0 && `${[c && `${c} in C`, cpp && `${cpp} in C++`].filter(Boolean).join(" and ")} finished`].filter((t): t is string => !!t).slice(0, 3);
}
