import type { Day } from "../mygo";

export interface Week {
  /** Its Monday. */
  start: string;
  days: (Day | null)[];
  c: number;
  cpp: number;
}

const date = (d: string) => new Date(`${d}T12:00:00Z`);

/** Puts days that follow each other into weeks from Monday to Sunday. What is before the first and after the last is null. */
export function weeksOf(days: Day[]): Week[] {
  const weeks: Week[] = [];
  for (const day of days) {
    const at = (date(day.date).getUTCDay() + 6) % 7;
    if (!weeks.length || at === 0) {
      const monday = date(day.date);
      monday.setUTCDate(monday.getUTCDate() - at);
      weeks.push({ start: monday.toISOString().slice(0, 10), days: Array(7).fill(null), c: 0, cpp: 0 });
    }
    const week = weeks.at(-1)!;
    week.days[at] = day;
    week.c += day.c;
    week.cpp += day.cpp;
  }
  return weeks;
}

/** Such as "1 h 20 min", as rough as it was counted. */
export function lasted(seconds: number) {
  const minutes = Math.round(seconds / 60);
  if (minutes < 1) return seconds ? "< 1 min" : "0 min";
  if (minutes < 60) return `${minutes} min`;
  return minutes % 60 ? `${Math.floor(minutes / 60)} h ${minutes % 60} min` : `${minutes / 60} h`;
}

export const dayName = (d: string, long = false) => date(d).toLocaleDateString("en-GB", { weekday: long ? "long" : undefined, day: "numeric", month: long ? "long" : "short", timeZone: "UTC" });

/** Puts days that follow each other into their months. Each begins with its first day that is there. */
export function monthsOf(days: Day[]): { start: string; c: number; cpp: number }[] {
  const months: { start: string; c: number; cpp: number }[] = [];
  for (const d of days) {
    if (months.at(-1)?.start.slice(0, 7) !== d.date.slice(0, 7)) months.push({ start: d.date, c: 0, cpp: 0 });
    const month = months.at(-1)!;
    month.c += d.c;
    month.cpp += d.cpp;
  }
  return months;
}

export const monthName = (d: string) => date(d).toLocaleDateString("en-GB", { month: "short", timeZone: "UTC" });
