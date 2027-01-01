import type { Language, LessonProgress, StageProgress } from "../mygo";

export const allLessons = (stages: StageProgress[] | null): LessonProgress[] => (stages ?? []).flatMap((s) => s.lessons);

export interface Next {
  progress: LessonProgress;
  language: Language;
}

const open = ({ lesson, ticks }: LessonProgress, language: Language) => lesson.languages.includes(language) && !ticks[language].done;

/** What to do after a lesson in a language, or first of all: the only place that decides it. Whoever does the lessons in both languages
 * goes through them one by one. Everybody else goes on in their language to its end, then takes up what they left out, and then the
 * other language from its beginning. */
export function whatNext(stages: StageProgress[] | null, language: Language, after?: string): Next | undefined {
  const all = allLessons(stages);
  const second: Language = language === "c" ? "cpp" : "c";
  const here = all.find((l) => l.lesson.id === after);
  // The practical bridge runs beside the course: whoever is in it goes on in it, and then with the course.
  const course = allLessons((stages ?? []).filter((s) => !s.highlighted));
  const beside = (stages ?? []).find((s) => s.highlighted && s.lessons.includes(here!))?.lessons ?? [];
  const own = beside.length ? beside : course;
  const at = own.indexOf(here!);
  const inOrder = [...own, ...course, ...all].filter((l) => l !== here);
  const further = [...own.slice(at + 1), ...inOrder];

  const when = (l: LessonProgress) => l.ticks[language].completedAt ?? "";
  const last = all.filter((l) => l !== here && l.lesson.languages.length > 1 && l.ticks[language].done).sort((a, b) => when(b).localeCompare(when(a)))[0];
  if (last?.done) {
    if (here?.ticks[language].done && open(here, second)) return { progress: here, language: second };
    const progress = further.find((l) => !l.done);
    // They begin a lesson in the language that they began the last one in.
    const [first, then]: [Language, Language] = last.ticks.cpp.completedAt! < last.ticks.c.completedAt! ? ["cpp", "c"] : ["c", "cpp"];
    return progress && { progress, language: open(progress, first) ? first : then };
  }
  const progress = further.find((l) => open(l, language));
  if (progress) return { progress, language };
  const left = [...own, ...course, ...all].find((l) => open(l, second) && (l !== here || !open(l, language)));
  return left && { progress: left, language: second };
}
