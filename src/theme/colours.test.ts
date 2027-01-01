import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { contrast, faint, fromHsl, fromText, isDark, mix, over, toHsl, toText, variables } from "./colours";
import { finished } from "./finished";

test("every finished theme is read well everywhere, and the page begins with the first two", () => {
  const css = readFileSync(new URL("../style.css", import.meta.url), "utf8");
  for (const theme of finished) {
    assert.deepEqual([...faint(theme).keys()], [], theme.id);
    const v = variables(theme);
    const body = contrast(v.foreground!, v.background!);
    assert.ok(body > 10 && body < 12.5, `${theme.id}: the text has ${body}`);
    for (const ground of ["background", "card", "popover", "sunken", "frame"]) {
      assert.ok(contrast(v["muted-foreground"]!, over(v[ground]!, v.accent!)) >= 4.5, `${theme.id}: quiet text on a hovered row of ${ground}`);
      assert.ok(contrast(v["muted-selected"]!, over(v[ground]!, v.selected!)) >= 4.5, `${theme.id}: quiet text on a selected row of ${ground}`);
    }
    for (const colour of [v.good!, v.destructive!])
      for (const ground of [v.background!, v.sunken!]) {
        const tint = mix(ground, colour, 0.11);
        assert.ok(contrast(colour, tint) >= 4.5, `${theme.id}: ${colour} on its own tint`);
        assert.ok(contrast(v.foreground!, mix(tint, colour, 0.25)) >= 4.5, `${theme.id}: a mark in the checks`);
      }
    // The letters on a strip of their own colour have a share of the text.
    for (const colour of [v.c!, v.cpp!]) assert.ok(contrast(mix(colour, v.foreground!, 0.3), mix(v.background!, colour, 0.18)) >= 4.5, `${theme.id}: ${colour} on its own tint`);
    assert.ok(contrast(v.line!, v.cell!) >= 3 && contrast(v.line!, v.background!) >= 3, `${theme.id}: the lines of drawings`);
    assert.ok(contrast(v["pointer-text"]!, v.pointer!) >= 4.5, `${theme.id}: a pointer`);
    for (const ground of ["background", "popover", "sunken"]) assert.ok(contrast(v.off!, v[ground]!) >= 3, `${theme.id}: a switch that is off on ${ground}`);
    assert.ok(contrast(v["primary-foreground"]!, v.primary!) >= 4.5, `${theme.id}: the main button`);
    if (["paper", "charcoal"].includes(theme.id)) for (const [name, colour] of Object.entries(v)) assert.ok(css.includes(`  --${name}: ${colour};`), `style.css has another --${name} than ${theme.id}`);
  }
});

test("numbers, constants, escapes, keywords and functions have colours that are told apart, in every finished theme", () => {
  for (const theme of finished) {
    const hues = (["number", "constant", "escape", "keyword", "function"] as const).map((kind) => [kind, toHsl(theme.code![kind]!)[0]] as const);
    for (const [i, [a, x]] of hues.entries())
      for (const [b, y] of hues.slice(i + 1)) {
        const apart = Math.abs(((x - y + 540) % 360) - 180);
        assert.ok(apart >= 24, `${theme.id}: ${a} and ${b} are ${Math.round(apart)} degrees apart`);
      }
  }
});

test("no state vanishes, also in a theme that somebody makes", () => {
  // Black, white, the greys between which both are equally far, and strong colours: where a wash or a step has the least room.
  const grounds = ["#000000", "#ffffff", "#767676", "#5f5f5f", "#009835", "#36bd58", "#f5fae8", "#ff0000", "#0000ff", "#ffff00", "#1e2630"];
  const own = grounds.flatMap((ground, i) =>
    [mix(ground, "#808080", 0.1), "#c8fe11", "#000000", "#ffffff"].map((text, k) => {
      const [accent, c, cpp] = [0, 4, 7].map((n) => grounds[(i + k + n) % grounds.length]!) as [string, string, string];
      return { ...finished[(i + k) % 8]!, id: `own ${ground}`, dark: isDark(ground), ground, text, accent, c, cpp };
    }),
  );
  for (const theme of [...finished, ...own]) {
    const v = variables(theme);
    for (const name of ["background", "card", "popover", "sunken", "frame"]) {
      const ground = v[name]!;
      const [hovered, selected] = [over(ground, v.accent!), over(ground, v.selected!)];
      const steps = [contrast(hovered, ground), contrast(selected, hovered), contrast(over(hovered, v.press!), hovered), contrast(over(selected, v.press!), selected)];
      assert.ok(contrast(v.well!, ground) >= 1.59 && contrast(v["well-selected"]!, selected) >= 1.59, `${theme.id} ${theme.text}: what is not done on ${name}`);
      assert.ok(contrast(over(ground, v.secondary!), ground) >= 1.195 && contrast(over(ground, v["secondary-hover"]!), over(ground, v.secondary!)) >= 1.145, `${theme.id} ${theme.text}: a button on ${name}`);
      const least = theme.dark ? [1.195, 1.195, 1.195, 1.195] : [1.135, 1.155, 1.195, 1.195];
      assert.ok(steps.every((s, i) => s >= least[i]!) && contrast(selected, ground) >= 1.3, `${theme.id} ${theme.text}: ${steps.map((s) => s.toFixed(2)).join(" ")} on ${name}`);
    }
    assert.ok(contrast(v.raised!, v.muted!) >= 1.2, `${theme.id}: one of a few`);
    for (const ground of ["background", "sunken", "popover"]) assert.ok(contrast(v.field!, v[ground]!) >= 2.95, `${theme.id} ${theme.text}: the edge of a field on ${ground}`);
    for (const name of ["primary", "c", "cpp"]) assert.ok(contrast(v[`${name}-hover`]!, v[name]!) >= 1.195, `${theme.id}: ${name} under the pointer`);
  }
});

test("a colour that is hard to read is allowed, and named", () => {
  assert.ok(faint({ ...finished[0]!, text: "#b0a890" }).has("text"));
});

test("a theme goes through a text, and colours through their sliders", () => {
  for (const theme of finished) {
    assert.deepEqual(fromText(toText(theme)), { ...theme, id: "" });
    for (const colour of [theme.ground, theme.accent, ...Object.values(theme.code!)]) assert.equal(fromHsl(toHsl(colour!)), colour);
  }
  for (const bad of ["", "{}", '{"name":"x","ground":"red"}', "[1]"]) assert.equal(fromText(bad), null);
});
