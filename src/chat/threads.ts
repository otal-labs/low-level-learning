import { Channel } from "mygo-runtime";
import { toast } from "sonner";
import { look, wentWrong } from "../again/state";
import { type AnswerEvent, type Block, type Choice, events, type Language, type Message, type Summary, type Thread, Tutor } from "../mygo";
import { app, complain, findLesson } from "../lib/app";
import { show } from "../shell/layout";
import { forget, inOrder, remember, remembered, store, words } from "../lib/store";
import { openLesson, showWork, work } from "../editor/work";
import { choiceIn, nameOfChoice } from "./tutors";

interface Threads {
  list: Summary[] | null;
  /** The conversation on the page. Empty is a new one, which Go makes with its first message. */
  current: string;
  threads: Record<string, Thread>;
  /** The conversations an answer is arriving in. */
  answering: Record<string, AbortController>;
  /** Why a conversation could not be opened, or its last question got no answer. */
  errors: Record<string, string>;
  /** Counts the questions asked, for the page to go to the one just sent. */
  asked: number;
}

export const chats = store<Threads>({ list: null, current: "", threads: {}, answering: {}, errors: {}, asked: 0 });

/** Conversations that got a message from a call while an answer to a typed one was arriving. */
const missed = new Set<string>();

/** What is typed and not sent, by conversation. */
export const draftKey = () => chats.get().current || `new ${work.get().lessonId}`;
export const readDraft = (key: string) => remembered(`draft ${key}`);
export const writeDraft = (key: string, text: string) => (text ? remember(`draft ${key}`, text) : forget(`draft ${key}`));

/** The conversation that the next question goes to, empty for a new one: what is asked from Look again begins one. */
export const asksIn = () => (app.get().view === "again" ? "" : chats.get().current);

const patch = (id: string, change: (messages: Message[]) => Message[]) =>
  chats.set(({ threads }) => {
    const thread = threads[id];
    return thread ? { threads: { ...threads, [id]: { ...thread, messages: change(thread.messages) } } } : {};
  });
const fail = (id: string, error: string) => chats.set(({ errors }) => ({ errors: { ...errors, [id]: error } }));

export async function loadList() {
  try {
    chats.set({ list: (await Tutor.threads("")) ?? [] });
  } catch (err) {
    chats.set({ list: [] });
    complain(err);
  }
}

async function load(id: string) {
  try {
    const thread = await Tutor.thread(id);
    // It was read before the question that is being answered now, and would take it off the page.
    if (chats.get().answering[id]) return void missed.add(id);
    chats.set(({ threads }) => ({ threads: { ...threads, [id]: { ...thread, messages: thread.messages ?? [] } } }));
  } catch (err) {
    fail(id, words(err));
  }
}

export async function openThread(id: string) {
  chats.set({ current: id });
  app.set({ view: "chat" });
  show("chat"); // it can be a tab behind the code
  if (!chats.get().answering[id]) await load(id);
  const thread = chats.get().threads[id];
  if (thread?.lessonId && chats.get().current === id && thread.lessonId !== work.get().lessonId) {
    void openLesson(thread.lessonId, thread.language);
    show("chat");
  }
}

export function newThread() {
  chats.set({ current: "" });
  app.set({ view: "chat" });
  show("chat");
  // After the page is there. From Home the box stays the same one, and nothing else would give it the keys.
  setTimeout(() => document.getElementById("message")?.focus({ preventScroll: true }));
}

/** A lesson that was open when the app ended, or was replaced by its next version, is open again. */
export function watchOpen() {
  const [lessonId = "", language, tab] = remembered("open").split(" ") as [string?, Language?, ("lesson" | "code")?];
  let begun = false;
  const look = () => {
    const { stages, view } = app.get();
    if (!begun) {
      if (!stages || !chats.get().list) return;
      begun = true;
      // Somebody quick has been somewhere already.
      if (view === "home" && !work.get().lessonId && findLesson(stages, lessonId)) return void goToLesson(lessonId, language, tab);
    }
    const now = work.get();
    const open = view === "chat" && now.lessonId ? `${now.lessonId} ${now.language} ${now.tab}` : "";
    if (open !== remembered("open")) remember("open", open);
  };
  app.on(look);
  chats.on(look);
  work.on(look);
}

/** Opens a lesson with the conversation about it, or room for a first one. */
export async function goToLesson(lessonId: string, language?: Language, tab?: "lesson" | "code") {
  void openLesson(lessonId, language, tab);
  app.set({ view: "chat" });
  const last = chats.get().list?.find((t) => t.lessonId === lessonId);
  chats.set({ current: last?.id ?? "" });
  if (last && !chats.get().threads[last.id]) await load(last.id);
}

const nothing: Omit<Message, "id" | "role" | "text"> = { at: "", spoken: false, error: "", provider: "", blocks: [] };
const arriving = "arriving ";
let answers = 0;
/** The answer that is on its way is on the page before Go gave it an ID. */
export const isArriving = (m: Message) => m.id.startsWith(arriving);

/** The name a message has on the page for as long as it is there: what was picked and run in an answer must not go when it is complete. */
const firstIds = new Map<string, string>();
export const nameOf = (m: Message) => firstIds.get(m.id) ?? m.id;

/** The conversation to add to, made now when there is none yet. */
export async function threadToUse(): Promise<string> {
  const current = asksIn();
  if (current) return current;
  const { open, lessonId, language } = work.get();
  const made = await Tutor.newThread(open ? lessonId : "", open ? language : ("" as Language));
  chats.set(({ threads }) => ({ current: made.id, threads: { ...threads, [made.id]: { ...made, messages: made.messages ?? [] } } }));
  void loadList();
  return made.id;
}

/** Gives a conversation who it begins with, as Go does. One that has its own tutor keeps it, which can have been picked a moment ago. */
export const beginWith = (id: string, who: Choice) =>
  chats.set(({ threads }) => (threads[id] && !threads[id].provider ? { threads: { ...threads, [id]: { ...threads[id], ...who } } } : {}));

/** Follows an answer to its end. Kept is called once Go has the question. */
async function listen(id: string, ask: (signal: AbortSignal, answer: Channel<AnswerEvent>) => Promise<void>, kept?: () => void) {
  const stop = new AbortController();
  chats.set(({ answering, errors }) => ({ answering: { ...answering, [id]: stop }, errors: { ...errors, [id]: "" } }));
  let done = false;
  const channel = new Channel<AnswerEvent>((e) => {
    if (e.kind === "asked") {
      patch(id, (all) => all.map((m) => (m.id === "asked" ? e.message : m)));
      kept?.();
      void loadList(); // the first question is the title
    } else if (e.kind === "text") {
      patch(id, (all) => all.map((m) => (isArriving(m) ? { ...m, blocks: [...m.blocks.slice(0, e.from), ...(e.blocks as Block[])] } : m)));
    } else {
      done = true;
      patch(id, (all) =>
        all.map((m) => {
          if (!isArriving(m)) return m;
          firstIds.set(e.message.id, m.id);
          return e.message;
        }),
      );
    }
  });
  try {
    if (app.get().settings?.showWork) await showWork();
    await inOrder(async () => {}); // what was switched off a moment ago does not go along
    await ask(stop.signal, channel);
  } catch (err) {
    if (!stop.signal.aborted) fail(id, words(err));
  } finally {
    chats.set(({ answering: { [id]: _, ...answering } }) => ({ answering }));
    // Go knows what it kept of an answer that ended early, and what was said in a call meanwhile.
    if (!done || missed.delete(id)) {
      const { errors } = chats.get();
      await load(id);
      if (errors[id]) fail(id, errors[id]);
    }
    void loadList();
  }
}

let making = false;

/** False when the question was not taken, for its text to stay where it was written. */
/** Sends a question. What the app asks for the learner comes with a topic, which names a conversation that begins with it. */
export async function send(text: string, topic?: string) {
  let id: string;
  // Who stands at the message box now gets it, and nobody who is picked while it is on its way.
  let who = choiceIn(asksIn());
  if (making || !who) return false;
  making = true;
  const { view } = app.get();
  work.set({ instead: view === "chat" ? null : view === "again" ? wentWrong(look.get()) : "" });
  try {
    id = await threadToUse();
  } catch (err) {
    complain(err);
    return false;
  } finally {
    making = false;
  }
  if (!chats.get().threads[id]) {
    await load(id);
    who = choiceIn(id)!;
  }
  if (chats.get().answering[id]) return false; // pressed twice
  const { open, scratch } = work.get();
  const about = scratch?.title ?? open?.lesson.title;
  if (topic && about && !chats.get().threads[id]?.messages.length) await rename(id, `${about}: ${topic}`);
  app.set({ view: "chat" });
  const provider = nameOfChoice(app.get().providers, who);
  patch(id, (all) => [...all, { ...nothing, id: "asked", role: "learner", text, provider }, { ...nothing, id: arriving + ++answers, role: "tutor", text: "", provider }]);
  beginWith(id, who);
  chats.set(({ asked }) => ({ asked: asked + 1 }));
  return new Promise<boolean>((done) => {
    const ended = listen(id, (signal, answer) => Tutor.send.with({ signal })(id, text, who, answer), () => done(true));
    void ended.then(() => {
      work.set({ instead: null }); // the next one is asked beside the lesson
      const { errors } = chats.get();
      // An empty conversation has no place for the reason.
      if (errors[id] && !chats.get().threads[id]?.messages.length) toast.error(errors[id]);
      done(false);
    });
  });
}

export function retry(id: string) {
  const who = choiceIn(id);
  if (chats.get().answering[id] || !who) return;
  patch(id, (all) => [...all.slice(0, all.findLastIndex((m) => m.role === "learner") + 1), { ...nothing, id: arriving + ++answers, role: "tutor", text: "", provider: nameOfChoice(app.get().providers, who) }]);
  void listen(id, (signal, answer) => Tutor.retry.with({ signal })(id, who, answer));
}

export const stop = (id: string) => chats.get().answering[id]?.abort();

export async function rename(id: string, title: string) {
  try {
    await inOrder(() => Tutor.renameThread(id, title));
    await loadList();
  } catch (err) {
    complain(err);
  }
}

export async function remove(id: string) {
  stop(id);
  try {
    await Tutor.deleteThread(id);
  } catch (err) {
    complain(err); // it can be gone from the list and still be in a damaged copy
  }
  await loadList();
  if (chats.get().list?.some((t) => t.id === id)) return;
  writeDraft(id, "");
  if (chats.get().current === id) chats.set({ current: "" });
}

export function watchThreads() {
  void loadList();
  events.threadChanged.on((id) => {
    void loadList();
    if (chats.get().answering[id]) missed.add(id);
    else if (chats.get().threads[id]) void load(id);
  });
}
