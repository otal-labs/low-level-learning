import assert from "node:assert/strict";
import { test } from "node:test";
import { renderToStaticMarkup } from "react-dom/server";
import { Seen } from "./seen";

test("the editor behind a lesson is not made before somebody looks at it", () => {
  const page = (visible: boolean) => renderToStaticMarkup(<Seen of="loops c" visible={visible}>editor</Seen>);
  assert.equal(page(false), "");
  assert.equal(page(true), "editor");
});
