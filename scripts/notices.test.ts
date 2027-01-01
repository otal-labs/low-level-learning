import assert from "node:assert/strict";
import { test } from "node:test";
import { kindsOf, write } from "./notices";

const mit = "Permission is hereby granted, free of charge, to any person obtaining a\ncopy of this software and associated documentation files";

test("a text that several share stands there once, below everybody's name", () => {
  const all = write([{ name: "a", version: "1", text: mit }, { name: "b", version: "2", text: `${mit}\n` }]);
  assert.equal(all.split("free of charge").length, 2);
  assert.match(all, /a 1: MIT\nb 2: MIT\n/);
});

test("a licence that nobody looked at stops the build", () => {
  assert.throws(() => write([{ name: "a", version: "1", text: "You may not use this for money." }]), /licence of a/);
  assert.deepEqual(kindsOf("SIL OPEN FONT LICENSE Version 1.1 Permission is hereby granted, free of charge, to any person obtaining a copy of the Font Software"), ["OFL-1.1"]);
});
