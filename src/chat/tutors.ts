import { toast } from "sonner";
import { app, complain } from "../lib/app";
import { inOrder, store } from "../lib/store";
import { type Choice, type Settings as Choices, type ProviderStatus, Settings, Tutor } from "../mygo";
import { effortFor, effortsOf, effortWord, elsewhere } from "./switching";
import { asksIn, chats } from "./threads";

/** Whether the list of tutors at the message box is open. */
export const picker = store({ open: false, effort: false });

/** The levels of thinking that the learner's own model server has, if there is one. */
export const levelsOf = (providers: ProviderStatus[]) => providers.find((p) => p.id === "local")?.efforts;

const full = (who: Choice, settings?: Choices | null): Choice => ({ provider: who.provider, model: who.model, effort: effortFor(who.provider, who.effort, levelsOf(app.get().providers), settings ?? undefined) });
const choiceOf = (thread: Choice | undefined, settings: Choices | null): Choice | undefined =>
  thread?.provider ? full(thread) : settings ? full({ provider: settings.provider, model: settings.provider === "local" ? "" : settings.claudeModel, effort: "" }, settings) : undefined;

/** Who answers in a conversation: its own tutor, or the one that new conversations begin with. */
export const choiceIn = (id: string) => choiceOf(chats.get().threads[id], app.get().settings);

/** What the answers of a choice are kept under, such as "Opus 5.6". */
export const nameOfChoice = (providers: ProviderStatus[], who: Choice | undefined) => providers.find((p) => p.id === who?.provider)?.models?.find((m) => m.id === who?.model)?.by ?? who?.model ?? "";

/** Who gets the next question, and the conversation it goes to. */
export function useTutor() {
  const again = app.use((a) => a.view === "again");
  const current = chats.use((c) => c.current);
  const id = again ? "" : current;
  const thread = chats.use((c) => c.threads[id]);
  const settings = app.use((a) => a.settings);
  const providers = app.use((a) => a.providers);
  const choice = choiceOf(thread, settings);
  return { id, thread, choice, tutor: providers.find((p) => p.id === choice?.provider), by: nameOfChoice(providers, choice) };
}

/** The other computer that the local tutor's model runs on, empty when it is this one. */
export const useElsewhere = () => app.use((a) => elsewhere(a.settings?.serverUrl ?? ""));

/** What the local tutor's model is as long as that has to be downloaded before it can answer, and empty after that. */
export const useMissing = () =>
  app.use((a) => {
    const d = a.downloads.find((d) => d.id === "local");
    if (!d || (d.ready && !d.busy) || a.settings?.serverUrl) return ""; // the files are checked before it is over
    return d.busy ? `is being downloaded, ${Math.floor((d.done / d.bytes) * 100)}%` : "is not on this computer yet";
  });

/** Has somebody else answer from the next question on, or the same with another effort. New conversations begin with it too. */
export async function choose(change: Partial<Choice>) {
  const now = choiceIn(asksIn());
  if (!now) return;
  // The effort stays when the model changes. Between Claude and the local tutor each has the last one that was chosen for it.
  const other = change.provider && (change.provider === "local") !== (now.provider === "local");
  const who = full({ ...now, effort: other ? "" : now.effort, ...change }, app.get().settings);
  const { threads } = chats.get();
  const id = asksIn();
  const thread = threads[id];
  const { settings } = app.get();
  if (!settings) return;
  app.set({ settings: { ...settings, provider: who.provider, ...(who.provider === "local" ? { localEffort: who.effort } : { claudeModel: who.model, claudeEffort: who.effort }) } });
  if (thread) chats.set({ threads: { ...threads, [id]: { ...thread, ...who } } });
  try {
    await inOrder(() => Tutor.choose(id, who));
  } catch (err) {
    complain(err);
    if (thread) chats.set(({ threads }) => ({ threads: { ...threads, [id]: { ...threads[id]!, provider: thread.provider, model: thread.model, effort: thread.effort } } }));
    app.set({ settings: await Settings.get().catch(() => settings) });
  }
}

/** A step more or less thinking, without opening the list. Beside a lesson the button has no room for the effort, so a message says it. */
export function think(step: 1 | -1) {
  const now = choiceIn(asksIn());
  const levels = now ? effortsOf(now.provider, levelsOf(app.get().providers)) : [];
  const to = levels[levels.findIndex(([id]) => id === now?.effort) + step];
  if (!to) return;
  toast(`${effortWord(now!.provider)}: ${to[1]}`, { id: "effort", duration: 2000 });
  void choose({ effort: to[0] });
}
