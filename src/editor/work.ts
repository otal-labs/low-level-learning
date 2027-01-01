import { type CheckReport, type CheckResult, Course, History, type Language, type OpenLesson, Runner, Tutor, type Work } from "../mygo";
import { app, complain, findLesson } from "../lib/app";
import { inOrder, remember, remembered, store, words } from "../lib/store";
import { look, wentWrong } from "../again/state";
import { settle, show } from "../shell/layout";
import { createRun } from "./run";

/** A program from a lesson or from the tutor, opened to try something. It is not kept. */
export interface Scratch {
  /** Tells it apart from another one with the same title. */
  id: number;
  title: string;
  language: Language;
  files: Record<string, string>;
}

interface WorkState {
  /** The lesson that is asked for. Open is the same one once Go answered. */
  lessonId: string;
  language: Language;
  open: OpenLesson | null;
  error: string;
  files: Record<string, string>;
  scratch: Scratch | null;
  file: string;
  /** Which of the two was last in front. */
  tab: "lesson" | "code";
  saving: "" | "waiting" | "failed";
  /** What the last thing to happen was: a run, a check, or nothing yet. */
  below: "" | "terminal" | "checks";
  /** The check that runs, and how to stop it. */
  checking: AbortController | null;
  report: CheckReport | null;
  checkError: string;
  /** Counts the checks, and how often in a row the same one failed in the same way. */
  checks: number;
  again: number;
  /** Days since the lesson was open the last time. */
  days: number;
  /** The files as they were when they were last run and checked, which is what the messages are about. */
  ran: Record<string, string>;
  checked: Record<string, string>;
  /** For a question that is asked outside of a lesson: it takes along this, which Look again fills with what went wrong, and no code. */
  instead: string | null;
  /** A place in a file that the editor should go to. Line 0 is where its cursor is already. */
  goTo: { file: string; line: number; column: number } | null;
}

export const work = store<WorkState>({
  lessonId: "",
  language: remembered("language") === "cpp" ? "cpp" : "c",
  open: null,
  error: "",
  files: {},
  scratch: null,
  file: "",
  tab: "lesson",
  saving: "",
  below: "",
  checking: null,
  report: null,
  checkError: "",
  checks: 0,
  again: 0,
  days: 0,
  ran: {},
  checked: {},
  instead: null,
  goTo: null,
});

/** The language that the learner works in. Only they change it: a lesson that has just the other one leaves it as it is. */
export const chosen = (): Language => (remembered("language") === "cpp" ? "cpp" : "c");
export const choose = (language: Language) => remember("language", language);

/** Where what the learner did in a version of a lesson is kept. */
export const placeOf = ({ lesson, language }: OpenLesson) => `${lesson.id} ${language}`;

/** The run of the editor. Programs in a lesson have their own. */
export const run = createRun();

/** The file that the task is about, which says so, or else the one with main. */
const mainFile = (files: Record<string, string>) => fileOrder(files).find((f) => files[f]!.includes("TODO")) ?? fileOrder(files)[0] ?? "";

/** The file with main first, then the others by name. */
export const fileOrder = (files: Record<string, string>) =>
  Object.keys(files).sort((a, b) => Number(b.startsWith("main.")) - Number(a.startsWith("main.")) || a.localeCompare(b));

let timer: ReturnType<typeof setTimeout> | undefined;
let unsaved: (() => Promise<void>) | null = null;
let saves = Promise.resolve();

/** Saves what is typed now, instead of after the pause. */
export function flush() {
  clearTimeout(timer);
  if (unsaved) saves = inOrder(unsaved);
  unsaved = null;
  return saves;
}

function keep(open: OpenLesson, files: Record<string, string>) {
  work.set({ files, saving: "waiting" });
  const save = (unsaved = async () => {
    const shown = () => work.get().open === open;
    try {
      await Course.saveFiles(open.lesson.id, open.language, files);
      if (!unsaved && shown()) work.set({ saving: "" });
    } catch (err) {
      if (work.get().saving !== "failed") complain(err);
      if (!shown()) return;
      work.set({ saving: "failed" });
      // The disk may have room again. What was typed since is newer, and saves itself.
      if (unsaved) return;
      unsaved = save;
      clearTimeout(timer);
      timer = setTimeout(() => void flush(), 5000);
    }
  });
}

export function edit(file: string, text: string) {
  const { scratch, files, open } = work.get();
  if (scratch) {
    work.set({ scratch: { ...scratch, files: { ...scratch.files, [file]: text } } });
    return;
  }
  if (!open || files[file] === text) return;
  // With the lesson beside it nothing else says that somebody writes now.
  if (work.get().tab !== "code") work.set({ tab: "code" });
  keep(open, { ...files, [file]: text });
  clearTimeout(timer);
  // Shorter than the way to the close button: what is not saved when the window closes is lost, also with the flush on pagehide.
  timer = setTimeout(() => void flush(), 150);
}

export async function openLesson(lessonId: string, wanted: Language = chosen(), tab: "lesson" | "code" = "lesson") {
  const offered = findLesson(app.get().stages, lessonId)?.lesson.languages ?? [wanted];
  const language = offered.includes(wanted) ? wanted : offered[0]!;
  const before = work.get();
  if (before.open?.lesson.id === lessonId && before.open.language === language) {
    if (before.scratch) closeScratch();
    // Another language may be on its way, and is not wanted any more.
    work.set({ tab, language, error: "" });
    show(tab);
    remember("lesson language", language);
    return;
  }
  const saved = flush();
  run.clear();
  const same = before.lessonId === lessonId;
  // A check that runs goes on and may still tick its lesson. What it says is not about this one.
  work.set({ lessonId, language, error: "", scratch: null, tab, checking: null, report: null, checkError: "", below: "", saving: "", ...(same ? {} : { open: null, files: {} }) });
  settle();
  show(tab);
  remember("lesson", lessonId);
  remember("lesson language", language);
  try {
    await saved; // of this lesson too, for somebody who went away and came back at once
    const open = await Course.open(lessonId, language);
    if (work.get().lessonId !== lessonId || work.get().language !== language) return;
    work.set({ open, files: open.files, file: mainFile(open.starter), days: daysAway(lessonId) });
  } catch (err) {
    if (work.get().lessonId === lessonId && work.get().language === language) work.set({ open: null, error: words(err) });
  }
}

/** The learner's own choice of a language, which later lessons open in too. */
export function chooseLanguage(language: Language) {
  choose(language);
  void openLesson(work.get().lessonId, language, work.get().tab);
}

export function closePanel() {
  void flush();
  run.clear();
  work.set({ lessonId: "", open: null, scratch: null, files: {}, below: "", checking: null, report: null, error: "" });
}

let examples = 0;

export function openScratch(example: Omit<Scratch, "id">) {
  run.clear();
  // A lesson that could not be opened would stand in its place.
  const { error, lessonId } = work.get();
  work.set({ scratch: { ...example, id: ++examples }, file: mainFile(example.files), tab: "code", below: "", error: "", lessonId: error ? "" : lessonId });
  settle();
  show("code");
}

export function closeScratch() {
  run.clear();
  const { open } = work.get();
  if (!open) return closePanel();
  work.set({ scratch: null, file: mainFile(open.starter), below: "" });
  settle();
}

/** Puts other files of the lesson in the place of what is in the editor. Go keeps what was there as a version. */
async function replace(other: (open: OpenLesson) => Promise<Record<string, string>>) {
  const { open } = work.get();
  if (!open) return;
  await flush();
  const files = await inOrder(() => other(open));
  if (work.get().open !== open) return;
  // What was typed meanwhile belongs to the text that is gone.
  clearTimeout(timer);
  unsaved = null;
  run.clear();
  stopCheck();
  work.set({ files, file: mainFile(files), report: null, below: "", saving: "" });
  settle();
}

export const reset = () => replace((open) => History.startOver(open.lesson.id, open.language)).catch(complain);

export const bringBack = (version: number) => replace((open) => History.bringBackCode(open.lesson.id, open.language, version));

export function runWork() {
  const { open, files, scratch } = work.get();
  if (!scratch && !open) return;
  void flush();
  work.set({ below: "terminal", tab: "code", ran: scratch?.files ?? files });
  show("code", "terminal");
  void run.start({
    lessonId: scratch ? "" : open!.lesson.id,
    language: scratch?.language ?? open!.language,
    files: scratch?.files ?? files,
    build: scratch ? "" : open!.exercise.build,
    sanitizer: scratch ? "" : open!.exercise.sanitizer,
  });
}

export async function checkWork() {
  const { open, files, scratch, checking } = work.get();
  if (!open || scratch || checking) return;
  void flush();
  run.stop();
  const mine = new AbortController();
  work.set({ checks: work.get().checks + 1, checking: mine, below: "checks", tab: "code", checkError: "", report: null, checked: files });
  show("code", "checks");
  const say = (change: Partial<WorkState>) => work.get().checking === mine && work.set({ ...change, checking: null });
  try {
    const report = await Runner.check.with({ signal: mine.signal })(open.lesson.id, open.language, files);
    const results = report.results ?? [];
    say({ report: { ...report, diagnostics: report.diagnostics ?? [], results }, again: sameAgain(open, results) });
  } catch (err) {
    say({ checkError: words(err) });
  }
}

const misses = new Map<string, { miss: string; times: number }>();

/** How often in a row a version failed at the same check in the same way. */
function sameAgain(open: OpenLesson, results: CheckResult[]) {
  const failed = results.find((r) => !r.passed);
  const miss = failed ? `${failed.check.name} ${failed.miss}` : "";
  const before = misses.get(placeOf(open));
  const times = miss && before?.miss === miss ? before.times + 1 : 1;
  misses.set(placeOf(open), { miss, times });
  return times;
}

/** Days since a lesson was open the last time, and remembers that it is open now. Asked once for each in a run of the app. */
const away = new Map<string, number>();
function daysAway(lessonId: string) {
  const key = `seen ${lessonId}`;
  const days = away.get(key) ?? Math.floor((Date.now() - (Number(remembered(key)) || Date.now())) / 86_400_000);
  away.set(key, days);
  remember(key, `${Date.now()}`);
  return days;
}

export function stopCheck() {
  work.get().checking?.abort();
  work.set({ checking: null });
}

/** What the tutor is shown with a question. Without a lesson it is nothing, which Go has to hear too: it would go on with the last one. */
function shown(): Work {
  const { open, files, scratch, report, below, checked, language, instead } = work.get();
  if (instead !== null || (!open && !scratch)) return { lessonId: "", language, files: {}, messages: "", terminal: "", checks: "", again: instead ?? "" };
  const state = run.now.get();
  const messages = [...(below === "checks" ? (report?.diagnostics ?? []) : [...state.diagnostics, ...state.report])]
    .map((d) => `${d.file}:${d.line}:${d.column}: ${d.severity}: ${d.message}`)
    .concat(below === "checks" ? (report?.log ?? "") : state.log)
    .filter(Boolean)
    .join("\n");
  const checks = (report?.results ?? [])
    .filter((r) => !r.passed)
    .map((r) => `The check "${r.check.name}" failed.\nInput:\n${r.check.stdin}\nExpected output:\n${r.check.stdout}\nActual output:\n${r.outcome.stdout}\n${r.outcome.stderr}`)
    .join("\n");
  return {
    lessonId: open?.lesson.id ?? "",
    language: scratch?.language ?? open!.language,
    files: scratch?.files ?? files,
    messages,
    terminal: run.text(),
    checks: scratch ? "" : checks || (report?.passed && checked === files ? "Every check passed." : ""),
    again: "",
  };
}

export async function showWork() {
  const now = shown();
  await inOrder(() => Tutor.showWork(now));
}

/** What stands above the message box about it, in the learner's words. */
export function useShown(): string[] {
  const { open, scratch, below } = work.use((w) => w);
  const { state, printed } = run.now.use((r) => r);
  const view = app.use((a) => a.view);
  const wrong = !!look.use(wentWrong);
  if (view === "again" && wrong) return ["what you missed"];
  if (view !== "chat" || (!open && !scratch)) return [];
  return [
    ...(open && !scratch ? ["lesson"] : []),
    scratch ? "the example" : "code",
    ...(below === "checks" ? ["checks"] : state !== "idle" && (printed || state === "ended") ? ["terminal"] : []),
  ];
}

export function watchWork() {
  let quiet: ReturnType<typeof setTimeout> | undefined;
  const changed = () => {
    clearTimeout(quiet);
    quiet = setTimeout(() => app.get().settings?.showWork && void showWork().catch(() => {}), 1000);
  };
  work.on(changed);
  run.now.on(changed);
  addEventListener("pagehide", () => void flush());
}
