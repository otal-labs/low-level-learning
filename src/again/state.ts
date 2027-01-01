import { app, complain } from "../lib/app";
import { inOrder, store } from "../lib/store";
import { Again, type AgainQuestion, events } from "../mygo";

interface Look {
  /** The questions for today that were not answered yet. */
  due: AgainQuestion[];
  /** Those that are being asked, with how they went: whether it was right, and in how many days it comes back once that is saved. */
  asked: { question: AgainQuestion; right?: boolean; days?: number }[];
  at: number;
}

export const look = store<Look>({ due: [], asked: [], at: 0 });

const load = () => Again.due().then((due) => look.set({ due: due ?? [] }), complain);

export function watchAgain() {
  void load();
  events.progressChanged.on(() => void load());
  addEventListener("focus", () => void load()); // another day may have begun
}

export function begin() {
  look.set(({ due }) => ({ asked: due.map((question) => ({ question })), at: 0 }));
  app.set({ view: "again" });
}

/** Each answer is saved at once, so that leaving in the middle loses none. */
export async function answer(at: number, right: boolean) {
  const change = (more: Partial<Look["asked"][number]>) => look.set(({ asked }) => ({ asked: asked.map((a, i) => (i === at ? { ...a, ...more } : a)) }));
  const { question } = look.get().asked[at]!;
  change({ right });
  try {
    change({ days: await inOrder(() => Again.answer(question.lessonId, question.key, right)) });
    look.set(({ due }) => ({ due: due.filter((q) => q.lessonId !== question.lessonId || q.key !== question.key) }));
  } catch (err) {
    complain(err);
  }
}

export function notNow() {
  look.set({ due: [] });
  Again.notNow().catch((err) => {
    complain(err);
    void load();
  });
}

/** What the tutor is told when it is asked from here. */
export const wentWrong = ({ asked }: Look) =>
  asked
    .filter((a) => a.right === false)
    .map((a) => `${a.question.title}: ${a.question.text}`)
    .join("\n");
