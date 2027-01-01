import type { Overview } from "../mygo";

/** Ten weeks for full and long, a year for year, a break of a month for back, a day for error, and nothing for empty. */
export function fakeStats(kind: string): Overview {
  const count = { empty: 0, day: 1, error: 1, week: 5, year: 367, back: 62 }[kind] ?? 68;
  const days = Array.from({ length: count }, (_, i) => {
    const at = new Date(Date.now() - (count - 1 - i) * 86400e3).toISOString().slice(0, 10);
    const on = count === 1 || (kind === "back" ? i < 24 || i > 60 : (i * 7) % 5 < 3 && !(kind === "year" && i % 40 > 30));
    const every = kind === "year" ? 9 : 5;
    return { date: at, seconds: on ? 600 + ((i * 977) % 6000) : 0, checks: on ? i % 6 : 0, questions: on ? i % 4 : 0, again: on && i % 5 === 0 ? 5 : 0, c: on && i % every === 0 && i < count - 7 ? 1 : 0, cpp: on && i % (every + 2) === 2 && i < count - 7 ? 1 : 0 };
  });
  const lesson = (lessonId: string, title: string, language: "c" | "cpp", seconds: number, checks: number, passed = true) => ({ lessonId, title, language, seconds, checks, passed });
  return {
    days,
    learned: days.filter((d) => d.seconds).length,
    finished: count ? 5 : 0,
    lessons: count
      ? [
          lesson("strings", "Text", "c", 7300, 4),
          lesson("arrays", "Arrays", "c", 5100, 3),
          lesson("loops", "Loops", "cpp", 3900, 7),
          lesson("functions", "Functions", "cpp", 2600, 2),
          lesson("variables", "Variables", "cpp", 1900, 1),
          lesson("first-program", "Your first program", "c", 1500, 1),
          lesson("loops", "Loops", "c", 1400, 5),
          lesson("structs", "Structs", "c", 800, 2, false),
        ].slice(count < 2 ? 8 : count < 8 ? 5 : 0)
      : [],
  };
}
