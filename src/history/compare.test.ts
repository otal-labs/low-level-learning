import assert from "node:assert/strict";
import { test } from "node:test";
import type { DiffLine } from "../mygo";
import { beside, fold } from "./compare";

const lines = (signs: string): DiffLine[] => [...signs].map((s, i) => ({ sign: s === "=" ? "" : s, old: i + 1, new: i + 1, across: 0, moved: 0, html: String(i) }));
const told = (signs: string) => fold(lines(signs)).map((p) => ("folded" in p ? `(${p.folded.length})` : p.lines.map((l) => l.sign || "=").join(""))).join(" ");

test("what did not change is folded, but for three lines around a change", () => {
  assert.equal(told("==========-+=========="), "(7) ===-+=== (7)");
  assert.equal(told("=====+==+======+="), "=====+==+======+=");
  assert.equal(told("+==========+"), "+=== (4) ===+");
  assert.equal(told("======"), "(6)");
});

test("no line is lost beside each other, and what became another line stands across from it", () => {
  const all = lines("=--+=+-");
  assert.deepEqual(beside(all).map(([a, b]) => `${a?.html ?? "·"}${b?.html ?? "·"}`), ["00", "·3", "1·", "2·", "44", "·5", "6·"]);
  all[3]!.across = all[2]!.old;
  assert.deepEqual(beside(all).map(([a, b]) => `${a?.html ?? "·"}${b?.html ?? "·"}`), ["00", "1·", "23", "44", "·5", "6·"]);
});
