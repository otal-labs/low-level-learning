import assert from "node:assert/strict";
import { test } from "node:test";
import { hanging, linesOfHtml } from "./lines";

test("each line has its own colours, also of a comment that goes over several", () => {
  assert.deepEqual(linesOfHtml('<span class="k">int</span> a;\n\n<span class="cm">/* one\n   two */</span> b;\n'), ['<span class="k">int</span> a;', "", '<span class="cm">/* one</span>', '<span class="cm">   two */</span> b;']);
  assert.deepEqual(linesOfHtml("a &lt; b"), ["a &lt; b"]);
});

test("a line that wraps goes on further in than it begins", () => {
  assert.deepEqual(hanging('<span class="w">    </span>return 0;'), { paddingLeft: "min(8ch, 35cqi)", textIndent: "calc(-1 * min(8ch, 35cqi))" });
  assert.deepEqual(hanging("int a;"), { paddingLeft: "min(4ch, 35cqi)", textIndent: "calc(-1 * min(4ch, 35cqi))" });
});
