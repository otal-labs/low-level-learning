/** Where the panels stand, as a tree: panes with tabs, and splits of panes side by side or below each other. Nothing here knows the page. */
export type PanelId = "lesson" | "code" | "terminal" | "checks" | "chat";
export const panels: { id: PanelId; name: string }[] = [
  { id: "lesson", name: "Lesson" },
  { id: "code", name: "Code" },
  { id: "terminal", name: "Terminal" },
  { id: "checks", name: "Checks" },
  { id: "chat", name: "Chat" },
];

export interface Pane {
  id: string;
  /** In percent of the split it is in. */
  size: number;
  tabs: PanelId[];
  front: PanelId;
}
export interface Split {
  id: string;
  size: number;
  /** Below each other, and not side by side. */
  down: boolean;
  children: Node[];
}
export type Node = Pane | Split;
export type Place = "left" | "right" | "above" | "below" | `with ${PanelId}`;

const isSplit = (n: Node): n is Split => "children" in n;
const pane = (size: number, ...tabs: PanelId[]): Pane => ({ id: tabs.join("+"), size, tabs, front: tabs[0]! });
const across = (size: number, ...children: Node[]): Split => ({ id: `across ${children.map((c) => c.id).join("|")}`, size, down: false, children });
const down = (size: number, ...children: Node[]): Split => ({ id: `down ${children.map((c) => c.id).join("|")}`, size, down: true, children });
const middle = (size: number) => down(size, pane(64, "lesson", "code"), pane(36, "terminal", "checks"));

/** The arrangements with a name. The first is what the page begins with. */
export const named: { id: string; name: string; tree: Node }[] = [
  { id: "right", name: "Chat on the right", tree: across(100, middle(70), pane(30, "chat")) },
  { id: "left", name: "Chat on the left", tree: across(100, pane(30, "chat"), middle(70)) },
  { id: "beside", name: "Lesson beside code", tree: across(100, pane(46, "lesson"), down(54, pane(58, "code"), pane(42, "chat", "terminal", "checks"))) },
  { id: "below", name: "Chat below", tree: down(100, pane(58, "lesson", "code"), across(42, pane(46, "terminal", "checks"), pane(54, "chat"))) },
];

export const panesOf = (n: Node): Pane[] => (isSplit(n) ? n.children.flatMap(panesOf) : [n]);
export const panelsOf = (n: Node): PanelId[] => panesOf(n).flatMap((p) => p.tabs);
export const paneOf = (n: Node, id: PanelId) => panesOf(n).find((p) => p.tabs.includes(id));

/** A split with one child is that child, one inside of another in the same direction is a part of it, and sizes add up to 100. */
function tidy(n: Node): Node {
  if (!isSplit(n)) return n;
  const all = n.children.map(tidy);
  if (all.length === 1) return { ...all[0]!, size: n.size };
  const sum = all.reduce((s, c) => s + c.size, 0) || 1;
  const children = all.flatMap((c): Node[] => {
    const size = (c.size / sum) * 100;
    return isSplit(c) && c.down === n.down ? c.children.map((g) => ({ ...g, size: (g.size * size) / 100 })) : [{ ...c, size }];
  });
  return { ...n, children };
}

/** The tree with some of its panels only. */
export function prune(n: Node, keep: (id: PanelId) => boolean): Node | null {
  const cut = (n: Node): Node | null => {
    if (isSplit(n)) {
      const children = n.children.map(cut).filter((c) => c !== null);
      return children.length ? { ...n, children } : null;
    }
    const tabs = n.tabs.filter(keep);
    return tabs.length ? { ...n, tabs, front: tabs.includes(n.front) ? n.front : tabs[0]! } : null;
  };
  const left = cut(n);
  return left && tidy(left);
}

const change = (n: Node, to: (n: Node) => Node): Node => to(isSplit(n) ? { ...n, children: n.children.map((c) => change(c, to)) } : n);

/** A name that no part of the tree has yet. */
function free(tree: Node, name: string): string {
  const taken = (n: Node): boolean => n.id === name || (isSplit(n) && n.children.some(taken));
  return taken(tree) ? free(tree, `${name} `) : name;
}

/** Puts a pane beside a node of the tree. The pane gets its share of the room, and the others keep theirs among each other. */
function beside(tree: Node, at: Node, add: Node, isDown: boolean, before: boolean): Node {
  const wrapped = (n: Node): Node => {
    const both = [{ ...n, size: 100 - add.size }, add];
    return { id: free(tree, `${isDown ? "down" : "across"} ${n.id}|${add.id}`), size: n.size, down: isDown, children: before ? both.reverse() : both };
  };
  let done = false;
  const out = change(tree, (n) => {
    if (done || !isSplit(n) || n.down !== isDown) return n;
    const i = n.children.findIndex((c) => c.id === at.id);
    if (i < 0) return n;
    done = true;
    const children = n.children.map((c) => ({ ...c, size: (c.size * (100 - add.size)) / 100 }));
    children.splice(before ? i : i + 1, 0, add);
    return { ...n, children };
  });
  return done ? tidy(out) : tidy(change(tree, (n) => (n.id === at.id ? wrapped(n) : n)));
}

/** The smallest part of the tree that has all of these panels. */
function around(n: Node, ids: PanelId[]): Node {
  const inside = isSplit(n) && n.children.find((c) => ids.every((id) => panelsOf(c).includes(id)));
  return inside ? around(inside, ids) : n;
}

/** Gives a tree the sizes and the tabs in front of its shown part, which stands the way it did. */
function resized(all: Node, shown: Node): Node {
  if (!isSplit(all)) return { ...all, front: (shown as Pane).front };
  const here = panelsOf(shown);
  const there = all.children.filter((c) => panelsOf(c).some((id) => here.includes(id)));
  const old = there.reduce((s, c) => s + c.size, 0);
  const children = all.children.map((c): Node => {
    if (!there.includes(c)) return c;
    if (there.length === 1) return { ...resized(c, shown), size: c.size };
    // What is left of it may be several parts of the split around it, in the same direction.
    const parts = (shown as Split).children.filter((g) => panelsOf(g).some((id) => panelsOf(c).includes(id)));
    const share = parts.reduce((s, g) => s + g.size, 0);
    const mine = parts.length > 1 ? { ...(shown as Split), children: parts.map((g) => ({ ...g, size: (g.size / share) * 100 })) } : parts[0]!;
    return { ...resized(c, mine), size: (old * share) / 100 };
  });
  return { ...all, children };
}

/** Brings the panels that are not shown back into a tree that was changed while they were away, as near to where they stood as it goes. */
export function graft(shown: Node, before: Node): Node {
  const was = prune(before, (id) => panelsOf(shown).includes(id));
  if (was && shape(was) === shape(shown)) return resized(before, shown);
  let tree = shown;
  const has = (id: PanelId) => panelsOf(tree).includes(id);
  const trail = (n: Node, id: PanelId): Node[] => [n, ...(isSplit(n) ? trail(n.children.find((c) => panelsOf(c).includes(id))!, id) : [])];
  for (const old of panesOf(before)) {
    for (const id of old.tabs) {
      if (has(id)) continue;
      const mates = old.tabs.filter(has);
      if (mates.length) {
        const at = old.tabs.indexOf(id);
        const mate = mates.findLast((m) => old.tabs.indexOf(m) < at) ?? mates[0]!;
        tree = change(tree, (n) => {
          if (isSplit(n) || !n.tabs.includes(mate)) return n;
          const tabs = [...n.tabs];
          tabs.splice(tabs.indexOf(mate) + (old.tabs.indexOf(mate) < at ? 1 : 0), 0, id);
          return { ...n, tabs };
        });
        continue;
      }
      // Its whole pane was away: it goes beside the nearest neighbour that is there.
      const way = trail(before, id);
      for (let i = way.length - 1; i > 0; i--) {
        const parent = way[i - 1] as Split;
        const me = parent.children.indexOf(way[i]!);
        const near = parent.children.map((c, j) => ({ j, there: panelsOf(c).filter(has) })).filter(({ there }) => there.length).sort((a, b) => Math.abs(a.j - me) - Math.abs(b.j - me))[0];
        if (!near) continue;
        const whole = around(tree, near.there);
        // What a program prints goes with the code, wherever the lesson went.
        const at = near.there.includes("code") && isSplit(whole) ? paneOf(tree, "code")! : whole;
        tree = beside(tree, at, { ...old, id: free(tree, old.id), tabs: [id], front: id, size: way[i]!.size }, parent.down, me < near.j);
        break;
      }
    }
  }
  // The pane that was away as a whole comes back with the tab that was in front.
  return change(tree, (n) => {
    if (isSplit(n) || n.tabs.some((id) => panelsOf(shown).includes(id))) return n;
    const old = paneOf(before, n.tabs[0]!)!;
    return n.tabs.includes(old.front) ? { ...n, front: old.front } : n;
  });
}

export const toFront = (tree: Node, id: PanelId) => change(tree, (n) => (!isSplit(n) && n.tabs.includes(id) ? { ...n, front: id } : n));

/** Moves a panel to an edge of the whole, or to the tabs of another one. */
export function move(tree: Node, id: PanelId, to: Place): Node {
  const rest = prune(tree, (p) => p !== id);
  if (!rest) return tree;
  if (to.startsWith("with ")) {
    const mate = to.slice(5) as PanelId;
    return change(rest, (n) => (!isSplit(n) && n.tabs.includes(mate) ? { ...n, tabs: [...n.tabs, id], front: id } : n));
  }
  // Left or right means of the other one, for the lesson and the code. The chat keeps its place at the edge.
  const mate = (["lesson", "code"] as const).find((p) => p !== id && panelsOf(rest).includes(p));
  if (mate && (id === "lesson" || id === "code") && (to === "left" || to === "right")) {
    const whole = around(rest, panelsOf(rest).filter((p) => p !== "chat"));
    const at = panelsOf(whole).includes("chat") ? paneOf(rest, mate)! : whole;
    return beside(rest, at, { id: free(rest, id), size: 50, tabs: [id], front: id }, false, to === "left");
  }
  const isDown = to === "above" || to === "below";
  const size = id === "chat" ? 32 : id === "terminal" || id === "checks" ? 34 : 45;
  return beside(rest, rest, { id: free(rest, id), size, tabs: [id], front: id }, isDown, to === "left" || to === "above");
}

/** Where a panel stands, in the words of move, and nothing for one that is alone somewhere in between. */
export function placeIn(tree: Node, id: PanelId): Place | "" {
  const home = paneOf(tree, id);
  const mate = home?.tabs.find((t) => t !== id);
  if (mate) return `with ${mate}`;
  const edges = (n: Node, all: Place[]): Place[] => {
    if (!isSplit(n)) return n === home ? all : [];
    const last = n.children.length - 1;
    const [first, end]: Place[] = n.down ? ["above", "below"] : ["left", "right"];
    return n.children.flatMap((c, i) => edges(c, all.filter((e) => (e !== first || i === 0) && (e !== end || i === last))));
  };
  const at = edges(tree, ["left", "right", "above", "below"]);
  const [acrossOnly, downOnly] = [at.filter((e) => e === "left" || e === "right"), at.filter((e) => e === "above" || e === "below")];
  // At the bottom and at a side is below, in the eyes of who looks at it.
  if (downOnly.join() === "below") return "below";
  return acrossOnly.length === 1 ? acrossOnly[0]! : downOnly.length === 1 ? downOnly[0]! : "";
}

/** True when one stands above the other, and not beside it. */
export function stacked(tree: Node, a: PanelId, b: PanelId): boolean {
  const n = around(tree, [a, b]);
  return isSplit(n) && n.down;
}

/** What the tree needs from side to side, or from top to bottom, when every panel needs so much. */
export const width = (n: Node, of: (id: PanelId) => number, down = false): number => (isSplit(n) ? (n.down !== down ? Math.max : (...all: number[]) => all.reduce((s, w) => s + w, 0))(...n.children.map((c) => width(c, of, down))) : Math.max(...n.tabs.map(of)));

/** Without sizes and what is in front, to tell whether two are the same arrangement. */
export const shape = (n: Node): string => (isSplit(n) ? `${n.down ? "down" : "across"}(${n.children.map(shape).join()})` : `[${n.tabs.join()}]`);

/** The same arrangement for less room: panes that stand side by side become tabs of one, until all of them have what they need. The chat
 * goes first, since it can wait behind the code, and what somebody looked at last is in front. */
export function fold(tree: Node, room: number, need: (id: PanelId) => number, last: PanelId, down = false): Node {
  let now = tidy(tree);
  while (isSplit(now) && width(now, need, down) > room) {
    // The innermost split in that direction.
    const split = (n: Node): Split | undefined => (isSplit(n) ? (n.children.map(split).find(Boolean) ?? (n.down === down ? n : undefined)) : undefined);
    const tight = split(now);
    if (!tight) break;
    const all = panesOf(tight);
    const moving = all.find((p) => p.tabs.includes("chat")) ?? all.at(-1)!;
    // It joins the pane that the work is in, and not the one that only shows what was printed.
    const host = all.find((p) => p !== moving && p.tabs.some((t) => t === "lesson" || t === "code")) ?? all.find((p) => p !== moving)!;
    const tabs = [...host.tabs, ...moving.tabs];
    const without = (n: Node): Node | null => {
      if (isSplit(n)) {
        const children = n.children.map(without).filter((c) => c !== null);
        return children.length ? { ...n, children } : null;
      }
      return n.id === moving.id ? null : n.id === host.id ? { ...n, tabs, front: tabs.includes(last) ? last : host.front } : n;
    };
    now = tidy(without(now)!);
  }
  return now;
}

/** Gives the panes below each other that hold only these panels so much height, in pixels of all the room, and the rest of it to the others. */
export function fitHeight(tree: Node, height: number, ids: PanelId[], wanted: number): Node {
  if (!isSplit(tree)) return tree;
  if (!tree.down) return { ...tree, children: tree.children.map((c) => fitHeight(c, height, ids, wanted)) };
  const mine = tree.children.findIndex((c) => !isSplit(c) && c.tabs.every((id) => ids.includes(id)));
  if (mine < 0) return { ...tree, children: tree.children.map((c) => fitHeight(c, (height * c.size) / 100, ids, wanted)) };
  const size = Math.min(50, (Math.max(wanted, 120) / height) * 100);
  const others = 100 - tree.children[mine]!.size;
  return { ...tree, children: tree.children.map((c, i) => ({ ...c, size: i === mine ? size : (c.size / others) * (100 - size) })) };
}

/** Every split with the sizes that its panels have at first. */
export const even = (tree: Node): Node =>
  change(tree, (n) => {
    if (!isSplit(n)) return n;
    const sizes = firstSizes(n);
    return { ...n, children: n.children.map((c) => ({ ...c, size: sizes[c.id]! })) };
  });

/** The sizes that the panels begin with, for the children of a split wherever somebody put them. */
export function firstSizes(n: Split): Record<string, number> {
  const weight = (c: Node) => Math.max(...panelsOf(c).map((id) => (n.down ? { lesson: 64, code: 64, terminal: 36, checks: 36, chat: 42 } : { lesson: 60, code: 70, terminal: 50, checks: 50, chat: 30 })[id]));
  const sum = n.children.reduce((s, c) => s + weight(c), 0);
  return Object.fromEntries(n.children.map((c) => [c.id, (weight(c) / sum) * 100]));
}

/** An arrangement that was saved, or null for one that has not every panel once. */
export function readTree(value: unknown): Node | null {
  const read = (v: unknown): Node | null => {
    const n = v as Partial<Split> & Partial<Pane>;
    if (!n || typeof n.id !== "string" || !Number.isFinite(n.size) || n.size! <= 0) return null;
    if (Array.isArray(n.children)) {
      const children = n.children.map(read);
      return children.length && children.every((c) => c !== null) ? { id: n.id, size: n.size!, down: !!n.down, children } : null;
    }
    return Array.isArray(n.tabs) && n.tabs.length && n.tabs.includes(n.front!) ? { id: n.id, size: n.size!, tabs: n.tabs, front: n.front! } : null;
  };
  const tree = read(value);
  return tree && panelsOf(tree).sort().join() === panels.map((p) => p.id).sort().join() ? tidy(tree) : null;
}
