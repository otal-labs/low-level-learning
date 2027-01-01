import assert from "node:assert/strict";
import { test } from "node:test";
import { renderToStaticMarkup } from "react-dom/server";
import { more, useEarlier } from "./earlier";

test("a conversation of 300 messages begins with the last ones, and never brings more than 20 at once", () => {
  const Count = () => `${useEarlier("a", 298)}`;
  assert.equal(renderToStaticMarkup(<Count />), "0");
  let steps = 0;
  for (let count = 0; count < 298; steps++) {
    const next = more(count, 298);
    assert.ok(Math.min(next, 298) - count <= 20, `${count} to ${next}`);
    count = next;
  }
  assert.equal(steps, 15);
  // One more question later, and all of them are still there.
  assert.ok(more(280, 298) >= 300);
});
