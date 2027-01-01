import { toast } from "sonner";
import { Course, type Download, Downloads, events, type Language, type LessonProgress, type ProviderStatus, Settings, type StageProgress, Tutor } from "../mygo";
import { allLessons } from "./next";
import { inOrder, remember, remembered, store, words } from "./store";

export type SettingsPart = "tutor" | "voice" | "memories" | "themes" | "panels" | "app";

interface App {
  stages: StageProgress[] | null;
  stagesError: string;
  settings: Settings | null;
  providers: ProviderStatus[];
  downloads: Download[];
  /** The colours in use: the setting, or the system's when the setting says so. */
  theme: "light" | "dark";
  /** Changes with every colour of the page. */
  look: string;
  /** What the main pane shows. */
  view: "home" | "again" | "chat";
  narrow: boolean;
  sidebar: boolean;
  /** The panels need the room of the sidebar. Whoever opens it there has it until they leave. */
  crowded: boolean;
  sidebarAnyway: boolean;
  settingsPart: SettingsPart | null;
  finding: boolean;
}

const narrow = matchMedia("(max-width: 1023px)");

export const app = store<App>({
  stages: null,
  stagesError: "",
  settings: null,
  providers: [],
  downloads: [],
  theme: document.documentElement.dataset.theme === "dark" ? "dark" : "light",
  look: "",
  view: "home",
  narrow: narrow.matches,
  sidebar: !narrow.matches && remembered("sidebar") !== "closed",
  crowded: false,
  sidebarAnyway: false,
  settingsPart: null,
  finding: false,
});

export const languageNames: Record<Language, string> = { c: "C", cpp: "C++" };
export const languages: Language[] = ["c", "cpp"];

/** Tells the learner about something they did that failed, where no other place on the page could say it. */
export const complain = (err: unknown) => void toast.error(words(err));

async function loadStages() {
  try {
    app.set({ stages: await Course.overview(), stagesError: "" });
  } catch (err) {
    app.set({ stagesError: words(err) });
  }
}

async function loadProviders() {
  try {
    app.set({ providers: await Tutor.providers() });
  } catch (err) {
    complain(err);
  }
}

let listed = 0;

async function loadDownloads() {
  const mine = ++listed;
  try {
    const downloads = await Downloads.list();
    if (mine === listed) app.set({ downloads }); // an older answer can come last, and would show a download that is over as running
  } catch (err) {
    complain(err);
  }
}

export async function saveSettings(change: Partial<Settings>) {
  const before = app.get().settings;
  if (!before) return;
  app.set({ settings: { ...before, ...change } });
  try {
    await inOrder(() => Settings.save({ ...before, ...change }));
    await loadProviders(); // Go has started another tutor if it had to
  } catch (err) {
    complain(err);
    // Others may have been saved since.
    const settings = await Settings.get().catch(() => before);
    app.set({ settings });
  }
}

export function toggleSidebar(sidebar = !app.get().sidebar) {
  app.set({ sidebar });
  if (!app.get().narrow) remember("sidebar", sidebar ? "open" : "closed");
}

/** Where there is only room for the page itself, going somewhere puts the sidebar away. */
export const leaveSidebar = () => app.get().narrow && app.set({ sidebar: false });

export async function setDone(lessonId: string, language: Language, done: boolean) {
  try {
    await inOrder(() => Course.setDone(lessonId, language, done));
  } catch (err) {
    complain(err);
  }
}

export const findLesson = (stages: StageProgress[] | null, id: string) => allLessons(stages).find((l) => l.lesson.id === id);

/** What a lesson takes. In the second language it is about half, since the idea is known by then. */
export const minutes = ({ lesson, ticks, done }: LessonProgress) => `${!done && lesson.languages.some((l) => ticks[l].done) ? Math.round(lesson.minutes / 2) : lesson.minutes} min`;

async function tellDamaged() {
  try {
    // It is said once, so it stays until somebody has read it.
    for (const text of (await Settings.damaged()) ?? []) toast(text, { duration: Infinity, closeButton: true });
  } catch (err) {
    complain(err);
  }
}

export function startApp() {
  Course.css().then((css) => {
    const style = document.createElement("style");
    style.textContent = css;
    document.head.append(style);
  }, complain);
  void loadStages();
  void loadProviders();
  void loadDownloads();
  Settings.get().then((settings) => app.set({ settings }), complain);
  Tutor.start("").catch(() => {
    // The tutor's own state says what is wrong, where the learner looks for it.
  });
  events.progressChanged.on(() => void loadStages());
  events.tutorChanged.on(() => {
    void loadProviders();
    void loadDownloads(); // a model that looked as if it was here can turn out to be damaged
  });
  events.downloadsChanged.on(() => void loadDownloads());
  events.fileDamaged.on(() => void tellDamaged());
  void tellDamaged();
  narrow.addEventListener("change", () => app.set({ narrow: narrow.matches, sidebar: !narrow.matches && remembered("sidebar") !== "closed" }));
}
