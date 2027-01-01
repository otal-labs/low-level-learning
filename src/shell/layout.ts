import { run, work } from "../editor/work";
import { app } from "../lib/app";
import { remember, remembered, store } from "../lib/store";
import { even, fitHeight, fold, graft, move, named, type Node, paneOf, type PanelId, panelsOf, type Place, placeIn, prune, readTree, shape, stacked, toFront, width } from "./arrangement";

interface Layout {
  /** The learner's arrangement, with every panel, also the closed ones. */
  wide: Node;
  /** What they made of it in a window where it has no room. Without one it folds by itself there. */
  small: Node | null;
  closed: PanelId[];
  /** The size of the place that the panels have. */
  room: number;
  height: number;
  /** What was brought to the front last. */
  last: PanelId;
  /** What was there before the last change. */
  before: (Pick<Layout, "wide" | "small" | "closed"> & { byHand: PanelId[] }) | null;
}

/** Closed until a program runs, or until somebody opens them. */
const quiet: PanelId[] = ["terminal", "checks"];
const first = { wide: named[0]!.tree, small: null as Node | null, closed: quiet };

function read(): typeof first {
  const text = remembered("panels");
  if (!text) return first;
  try {
    const { wide, small, closed } = JSON.parse(text) as Record<keyof typeof first, unknown>;
    const tree = readTree(wide);
    if (tree && Array.isArray(closed)) return { wide: tree, small: readTree(small), closed: closed.filter((id) => panelsOf(first.wide).includes(id as PanelId)) as PanelId[] };
  } catch {
    // It is put aside like one that is not whole.
  }
  remember("panels unreadable", text);
  return first;
}

export const layout = store<Layout>({ ...read(), room: 0, height: 0, last: "lesson", before: null });

/** What is closed by hand. What a run opens is closed again with the next lesson. */
let byHand = layout.get().closed;
/** Every change ends here. */
const save = () => {
  const { wide, small } = layout.get();
  remember("panels", JSON.stringify({ wide, small, closed: byHand }));
  // Closing or moving a panel can bring the other one to light, and then that is the one in front.
  const [lesson, code] = [visible("lesson"), visible("code")];
  const tab = lesson ? "lesson" : "code";
  if (working() && lesson !== code && work.get().tab !== tab) work.set({ tab });
};

/** What each panel needs to be of use. With less than that it is a tab. */
const least: Record<PanelId, number> = { lesson: 420, code: 440, terminal: 300, checks: 300, chat: 340 };
const leastHigh: Record<PanelId, number> = { lesson: 340, code: 300, terminal: 130, checks: 130, chat: 300 };
const easy: Record<PanelId, number> = { lesson: 680, code: 560, terminal: 420, checks: 420, chat: 330 };

const working = () => app.get().view === "chat" && !!(work.get().lessonId || work.get().scratch);

/** The arrangement in use, with every panel: the learner's own one where it fits. */
function inUse(): { which: "wide" | "small"; full: Node; open: Node } {
  const { wide, small, room, height, last } = layout.get();
  const openIn = (tree: Node) => prune(tree, isOpen) ?? prune(tree, (id) => id === "chat")!;
  const fits = (tree: Node) => !room || (width(tree, (id) => least[id]) <= room && width(tree, (id) => leastHigh[id], true) <= height);
  const open = openIn(wide);
  if (fits(open)) return { which: "wide", full: wide, open };
  const full = small ?? wide;
  return { which: "small", full, open: fold(fold(openIn(full), room, (id) => least[id], last), height, (id) => leastHigh[id], last, true) };
}

/** Whether a panel has something to show, and was not closed. */
function isOpen(id: PanelId) {
  const { lessonId, scratch, error } = work.get();
  if (!working()) return id === "chat";
  if (error) return id === "lesson" || (id === "chat" && !layout.get().closed.includes("chat"));
  if (id === "lesson" && !lessonId) return false;
  if (id === "checks" && scratch) return false;
  return !layout.get().closed.includes(id);
}

/** The panels that could be open here and are not. */
export function useClosed(): PanelId[] {
  layout.use((l) => l.closed);
  const { lessonId, scratch } = work.use((w) => w);
  return (["lesson", "code", "terminal", "checks", "chat"] as const).filter((id) => layout.get().closed.includes(id) && (id !== "lesson" || lessonId) && (id !== "checks" || !scratch));
}

/** What is on the page. What a program prints goes away with the code, when another tab covers the code above it. */
export function shown(): Node {
  const { open } = inUse();
  const code = paneOf(open, "code");
  if (!code || code.front === "code") return open;
  // What runs stays in sight, also while the lesson covers the code.
  if (["building", "running"].includes(run.now.get().state)) return open;
  return prune(open, (id) => !quiet.includes(id) || !stacked(open, "code", id) || code.tabs.includes(id))!;
}

/** True when a panel can be seen, and is not only a tab behind another one. */
export const visible = (id: PanelId) => paneOf(shown(), id)?.front === id;

export function useVisible(id: PanelId) {
  run.now.use((r) => r.state);
  layout.use((l) => l);
  work.use((w) => w);
  app.use((a) => a.view);
  return visible(id);
}

/** Opens a panel and brings it to the front. */
export function show(...ids: PanelId[]) {
  for (const id of ids) {
    const { closed, wide, small } = layout.get();
    layout.set({ closed: closed.filter((c) => c !== id), wide: toFront(wide, id), small: small && toFront(small, id), last: id });
  }
  save();
}

/** Somebody pressed a tab. */
export const touched = (last: PanelId) => layout.set({ last });

/** By hand, which later lessons and the next start keep to. */
export function open(id: PanelId) {
  byHand = byHand.filter((c) => c !== id);
  show(id);
}

export function close(id: PanelId) {
  byHand = [...new Set([...byHand, id])];
  layout.set((l) => ({ closed: [...new Set([...l.closed, id])] }));
  save();
}

/** A lesson begins with what was left open by hand. */
export const settle = () => layout.set({ closed: byHand });

/** Takes over a change made with the pointer or the keys: panels were moved, sized, or brought to the front. */
export function take(next: Node, moved: boolean) {
  const { wide, small, closed } = layout.get();
  const { which, full } = inUse();
  layout.set({ [which]: graft(next, full), ...(moved && { before: { wide, small, closed, byHand } }) });
  save();
}

/** Whoever gives what is below the code a height of their own keeps it. */
const own = "result height";
export const keepHeight = (kept: boolean) => remember(own, kept ? "own" : "");

/** What a program printed or a check found is as high as that is, once it is all there. */
export function fitResult(wanted: number) {
  if (remembered(own)) return;
  const { height } = layout.get();
  const { which, full } = inUse();
  const now = shown();
  const next = fitHeight(now, height, quiet, wanted);
  if (height && panesDiffer(now, next)) layout.set({ [which]: graft(next, full) });
}
const panesDiffer = (a: Node, b: Node): boolean => Math.abs(a.size - b.size) > 0.5 || ("children" in a && a.children.some((c, i) => panesDiffer(c, (b as typeof a).children[i]!)));

/** The same for the learner's own arrangement, also where the window has no room for it. */
export function takeWide(next: Node, moved: boolean) {
  const { wide, small, closed } = layout.get();
  layout.set({ wide: graft(next, wide), small: null, ...(moved && { before: { wide, small, closed, byHand } }) });
  save();
}

/** What a run opened is not open by hand, so the two lists change each for itself. */
function rearrange(change: Partial<Pick<Layout, "wide" | "small">>, close = (closed: PanelId[]) => closed) {
  const { wide, small, closed } = layout.get();
  layout.set({ ...change, closed: close(closed), before: { wide, small, closed, byHand } });
  byHand = close(byHand);
  save();
}

export const arrange = (tree: Node) => rearrange({ wide: toFront(tree, work.get().tab), small: null }, (closed) => closed.filter((id) => quiet.includes(id)));
export const startOver = () => (keepHeight(false), rearrange({ wide: toFront(first.wide, work.get().tab), small: null }, () => first.closed));
export function place(id: PanelId, to: Place) {
  const { wide, closed } = layout.get();
  // What is closed is put back after the move. What lies under the code goes along with it, open or not.
  const along = (p: PanelId) => id === "code" && quiet.includes(p) && stacked(wide, "code", p) && to !== `with ${p}`;
  const open = prune(wide, (p) => (!closed.includes(p) && !along(p)) || p === id || to === `with ${p}`)!;
  // One that is alone has no edge to go to, and goes to one of them all.
  rearrange({ wide: even(panelsOf(open).length > 1 ? graft(move(open, id, to), wide) : move(wide, id, to)), small: null });
}
/** Where a panel stands among those that are open. */
export function placeNow({ wide, closed }: Layout, id: PanelId) {
  const open = prune(wide, (p) => p === id || !closed.includes(p))!;
  const at = placeIn(open, id);
  // Beside the code is the left or the right one, whether the chat stands at that edge or not.
  return at || id === "chat" ? at : placeIn(prune(open, (p) => p !== "chat")!, id);
}
export function undo() {
  const { before } = layout.get();
  if (!before) return;
  const { wide, small, closed } = before;
  layout.set({ wide, small, closed, before: null });
  byHand = before.byHand;
  save();
}

/** The arrangement with a name that this one is. */
export const nameOf = (tree: Node) => named.find((n) => shape(n.tree) === shape(tree));

/** Whether the panels would like the sidebar to make room for them. */
export const tight = (room: number) => working() && width(prune(layout.get().wide, isOpen) ?? layout.get().wide, (id) => easy[id]) > room;
