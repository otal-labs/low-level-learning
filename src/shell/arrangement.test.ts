import assert from "node:assert/strict";
import { test } from "node:test";
import { even, fitHeight, fold, graft, move, named, type Node, type PanelId, panels, panelsOf, placeIn, prune, readTree, shape, stacked, toFront, width } from "./arrangement";

const first = named[0]!.tree;
const only = (...ids: PanelId[]) => (id: PanelId) => ids.includes(id);

test("a panel that was away comes back to where it stood", () => {
  for (const { tree } of named)
    for (const keep of [only("chat"), only("lesson"), only("lesson", "code", "chat"), only("code", "checks"), only("chat", "terminal")]) {
      const shown = prune(tree, keep)!;
      const back = graft(shown, tree);
      assert.equal(panelsOf(back).sort().join(), "chat,checks,code,lesson,terminal");
      assert.equal(shape(prune(back, keep)!), shape(shown));
    }
  // Nothing was moved, so nothing moves: not a panel, not a size. Also where learners put them by hand.
  const own = move(move(first, "lesson", "below"), "chat", "with terminal");
  const round = (n: unknown) => JSON.parse(JSON.stringify(n, (k, v) => (typeof v === "number" ? Math.round(v) : k === "front" ? undefined : v)));
  for (const tree of [own, move(own, "code", "left"), move(move(first, "checks", "left"), "code", "above")])
    for (const id of panelsOf(tree)) for (const keep of [only(id), (p: PanelId) => p !== id]) assert.deepEqual(round(graft(prune(tree, keep)!, tree)), round(tree));
  const back = graft(prune(first, only("lesson", "code", "chat"))!, first);
  assert.equal(shape(back), shape(first));
  assert.deepEqual(JSON.parse(JSON.stringify(back, (k, v) => (k === "id" ? undefined : typeof v === "number" ? Math.round(v) : v))), JSON.parse(JSON.stringify(first, (k, v) => (k === "id" ? undefined : v))));
});

test("no two parts have the same name, which the library finds them by", () => {
  const names = (n: Node): string[] => [n.id, ...("children" in n ? n.children.flatMap(names) : [])];
  let tree = first;
  let seed = 7;
  const pick = <T>(all: readonly T[]) => all[(seed = (seed * 1103515245 + 12345) % 2147483648) % 997 % all.length]!;
  for (let round = 0; round < 400; round++) {
    const [id, mate, closed] = [pick(panels).id, pick(panels).id, pick(panels).id];
    const shown = prune(tree, (p) => p !== closed || p === id || p === mate)!;
    tree = graft(move(shown, id, pick(["left", "right", "above", "below", ...(mate === id ? [] : [`with ${mate}` as const])])), tree);
    assert.equal(new Set(names(tree)).size, names(tree).length, names(tree).join());
    assert.equal(panelsOf(tree).length, 5);
  }
});

test("a move made while the terminal was closed keeps the terminal under the code", () => {
  const shown = prune(first, only("lesson", "code", "chat"))!;
  const moved = move(shown, "lesson", "left");
  const back = graft(moved, first);
  assert.ok(stacked(back, "code", "terminal"));
  assert.ok(!stacked(back, "lesson", "terminal") && !stacked(back, "chat", "terminal"));
});

test("a closed terminal goes along with the code", () => {
  const open = prune(first, only("lesson", "code", "chat"))!;
  const tree = graft(move(open, "code", "right"), first);
  assert.ok(stacked(tree, "code", "terminal") && !stacked(tree, "lesson", "terminal"));
  // A panel that was alone can go to a tab of another, and be the only one there is.
  assert.equal(panelsOf(graft(move(prune(first, only("chat"))!, "chat", "left"), first)).length, 5);
});

test("places in words", () => {
  assert.equal(placeIn(first, "chat"), "right");
  assert.equal(placeIn(named[3]!.tree, "chat"), "below");
  assert.equal(placeIn(first, "code"), "with lesson");
  for (const to of ["left", "right", "above", "below", "with code"] as const) {
    const tree = move(first, "chat", to);
    assert.equal(placeIn(tree, "chat"), to === "with code" ? "with lesson" : to);
    assert.equal(panelsOf(tree).length, 5);
  }
  assert.ok(stacked(first, "code", "checks") && !stacked(first, "code", "chat"));
  assert.equal(shape(move(move(first, "chat", "left"), "chat", "right")), shape(first));
});

test("without room, panels become tabs and no slivers", () => {
  const need = (id: PanelId) => ({ lesson: 420, code: 440, terminal: 300, checks: 300, chat: 340 })[id];
  const three = move(prune(first, only("lesson", "code", "chat"))!, "code", "right");
  assert.equal(shape(three), "across([lesson],[code],[chat])");
  assert.equal(shape(fold(three, 1300, need, "code")), shape(three));
  assert.equal(shape(fold(three, 1100, need, "chat")), "across([lesson,chat],[code])");
  const narrow = fold(three, 700, need, "code") as { tabs: string[]; front: string };
  assert.deepEqual([narrow.tabs.sort().join(), narrow.front], ["chat,code,lesson", "code"]);
  for (const { tree } of named) for (const room of [300, 500, 700, 900, 1200]) {
    const small = fold(tree, room, need, "code");
    assert.ok(width(small, need) <= Math.max(room, 440));
    assert.equal(panelsOf(small).length, 5);
  }
  const low = fold(named[0]!.tree, 260, (id) => ({ lesson: 180, code: 180, terminal: 130, checks: 130, chat: 190 })[id], "checks", true);
  assert.equal(shape(low), "across([lesson,code,terminal,checks],[chat])");
  const sizes = even(three) as { children: { size: number }[] };
  assert.ok(Math.abs(sizes.children.reduce((s, c) => s + c.size, 0) - 100) < 1e-9);
});

test("what cannot be read is no arrangement", () => {
  assert.equal(shape(readTree(JSON.parse(JSON.stringify(toFront(first, "code"))))!), shape(first));
  for (const bad of [null, 3, {}, prune(first, only("chat")), { ...first, size: "x" }, { id: "a", size: 1, tabs: ["lesson"], front: "code" }]) assert.equal(readTree(bad), null);
});

test("what a program printed gets as much height as it needs, and at most half", () => {
  const sizes = (height: number, wanted: number) => {
    const [middle] = (fitHeight(named[0]!.tree, height, ["terminal", "checks"], wanted) as { children: { children: { size: number }[] }[] }).children;
    return middle!.children.map((c) => Math.round(c.size));
  };
  assert.deepEqual(sizes(800, 200), [75, 25]);
  assert.deepEqual(sizes(800, 900), [50, 50]);
  assert.deepEqual(sizes(800, 10), [85, 15]);
  // Where it shares its place with the chat nothing changes.
  const beside = named.find((n) => n.id === "beside")!.tree;
  assert.deepEqual(fitHeight(beside, 800, ["terminal", "checks"], 200), beside);
});
