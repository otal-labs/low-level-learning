import assert from "node:assert/strict";
import { test } from "node:test";
import { settled } from "./settled";

// A terminal takes as long to get another size as five frames, and a handle that is dragged asks for one in every frame.
test("many moves of a handle are two changes of size, the first and the last", () => {
  const real = [globalThis.setTimeout, globalThis.clearTimeout] as const;
  const waiting = new Map<number, () => void>();
  let id = 0;
  const quiet = () => [...waiting].forEach(([n, act]) => (waiting.delete(n), act()));
  Object.assign(globalThis, { setTimeout: (act: () => void) => (waiting.set(++id, act), id), clearTimeout: (n: number) => waiting.delete(n) });
  try {
    let now = 0;
    const sizes: number[] = [];
    const change = settled(() => sizes.push(now));
    for (now = 1; now < 60; now++) change();
    change();
    assert.equal(waiting.size, 1);
    quiet();
    assert.deepEqual(sizes, [1, 60]);

    now = 61;
    change();
    quiet();
    assert.deepEqual(sizes, [1, 60, 61]);
  } finally {
    [globalThis.setTimeout, globalThis.clearTimeout] = real;
  }
});
