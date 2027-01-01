import type { Corners, Depth, Fill, Palette } from "../mygo";

/** The kinds of a piece of code, which Go's highlighting, the editor and the terminal share as --code-keyword and so on. */
export const codeKinds = ["keyword", "type", "function", "string", "escape", "number", "constant", "directive", "operator", "comment"] as const;

const parts = (hex: string) => [1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16));

/** One colour with a share of another. */
export function mix(from: string, to: string, share: number) {
  const other = parts(to);
  return `#${parts(from)
    .map((v, i) => Math.round(v + (other[i]! - v) * share).toString(16).padStart(2, "0"))
    .join("")}`;
}

function light(hex: string) {
  const [r, g, b] = parts(hex).map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
}

/** How well one is read on the other, from 1 to 21. Text needs 4.5. */
export function contrast(a: string, b: string) {
  const [x, y] = [light(a), light(b)];
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
}

/** Moves a colour towards another until it can be read on the ground. */
function readable(colour: string, on: string, towards: string, wanted = 4.5) {
  for (let share = 0; share < 1; share += 0.02) {
    const next = mix(colour, towards, share);
    if (contrast(next, on) >= wanted) return next;
  }
  return towards;
}

/** Black or white, whichever a ground is further from. */
const away = (ground: string) => (contrast(ground, "#000000") > contrast(ground, "#ffffff") ? "#000000" : "#ffffff");

/** Puts a colour with an alpha on a ground. */
export const over = (ground: string, wash: string) => mix(ground, wash.slice(0, 7), parseInt(wash.slice(7) || "ff", 16) / 255);

/** A wash of one colour that can be seen on each of these grounds, with at least this contrast to what is there now. */
function seen(colour: string, grounds: string[], wanted = 1.2, now = grounds) {
  for (let alpha = 6; alpha < 256; alpha++) {
    const next = `${colour}${alpha.toString(16).padStart(2, "0")}`;
    if (grounds.every((g, i) => contrast(over(g, next), now[i]!) >= wanted && contrast(over(g, next), g) >= contrast(now[i]!, g))) return next;
  }
}

/** What is hovered, selected, and pressed on top of either, on every ground. In the colour of the text, or in black or white where that is too close to the grounds. */
function states(text: string, grounds: string[], dark: boolean) {
  // By day a wash weighs more on the eye than at night.
  const [hover, select] = dark ? [1.2, 1.2] : [1.14, 1.16];
  const far = away(grounds[0]!);
  for (const colour of [text, far]) {
    const hovered = seen(colour, grounds, hover);
    const lit = hovered && grounds.map((g) => over(g, hovered));
    const selected = lit && seen(colour, grounds, select, lit);
    if (!selected) continue;
    const chosen = grounds.map((g) => over(g, selected));
    const press = seen(colour, [...lit, ...chosen]) ?? seen(far, [...lit, ...chosen]) ?? seen(far === "#000000" ? "#ffffff" : "#000000", [...lit, ...chosen])!;
    if (parseInt(selected.slice(7), 16) < 150 || colour === far) return { hovered, selected, press, lit, chosen };
  }
  return { hovered: text, selected: text, press: text, lit: grounds, chosen: grounds }; // never: black and white are far enough apart
}

/** Moves a colour towards black or white until it can be told from every one of these grounds. */
function apart(colour: string, grounds: string[]) {
  for (const towards of [away(grounds[0]!), away(away(grounds[0]!))])
    for (let share = 0; share <= 1; share += 0.02) {
      const next = mix(colour, towards, share);
      if (grounds.every((g) => contrast(next, g) >= 1.6)) return next;
    }
  return away(grounds[0]!);
}

/** A filled button one step further from the letters on it, or closer where there is no further. */
function step(colour: string, letters: string, wanted: number) {
  for (const towards of [away(letters), letters])
    for (let share = 0.02; share <= 1; share += 0.02) {
      const next = mix(colour, towards, share);
      if (contrast(next, colour) >= wanted) return next;
    }
  return colour;
}

/** A press on filled buttons, on the step they are at under the pointer. */
function pressed(colours: string[], letters: string) {
  const now = colours.map((c) => step(c, letters, 1.2));
  return seen(away(letters), now) ?? seen(away(away(letters)), now)!;
}

const corners: Record<Corners, [corner: string, pill: string]> = { "": ["1", "999px"], small: ["0.5", "9px"], square: ["0.15", "2px"] };
/** How much of the text the frame has by day, and of black by night. */
const depths: Record<Depth, [day: number, night: number]> = { "": [0.09, 0.24], flat: [0.045, 0.1], deep: [0.15, 0.42], tinted: [0.07, 0.3] };
/** The block of the next lesson: how much of the language's colour it has in two corners and in its edge. */
const blocks: Record<Fill, [from: number, to: number, line: number, edge: number]> = { "": [13, 3, 20, 1], line: [0, 0, 45, 2], full: [14, 14, 30, 1] };

/** Everything the page is painted with, from the few colours of a theme. */
export function variables(p: Palette): Record<string, string> {
  const { dark, ground, text, accent } = p;
  const [corner, pill] = corners[p.corners] ?? corners[""];
  const depth = depths[p.depth] ?? depths[""];
  const on = (share: number) => mix(ground, text, share);
  const lifted = (share: number) => mix(ground, dark ? text : "#ffffff", share);
  const sunken = on(0.05);
  const far = dark ? "#ffffff" : "#000000";
  const frame = p.depth === "tinted" ? mix(dark ? mix(ground, "#000000", depth[1]) : on(depth[0]), accent, dark ? 0.1 : 0.16) : dark ? mix(ground, "#000000", depth[1]) : on(depth[0]);
  // Also on a ground that is tinted with itself, as in the checks.
  const fixed = (colour: string) => readable(readable(colour, mix(sunken, colour, 0.12), far, 4.6), frame, far);
  const point = mix(text, accent, 0.45);
  // The states are one ladder on every ground: nothing, hovered, selected, and pressed on top of either.
  const menu = lifted(dark ? 0.14 : 0.5);
  const block = blocks[p.fill] ?? blocks[""];
  const grounds = [ground, lifted(dark ? 0.05 : 0.35), lifted(dark ? 0.07 : 0.3), sunken, frame, menu];
  const { hovered, selected, press, lit, chosen } = states(text, grounds, dark);
  const button = seen(hovered.slice(0, 7), grounds) ?? hovered;
  const quiet = (on: string[], from: string) => on.reduce((colour, g) => readable(colour, g, text), from);
  const raised = lifted(dark ? 0.24 : 0.45);
  const silent = quiet(lit, on(0.68));
  const letters = contrast(ground, accent) >= 5 ? ground : dark ? "#000000" : "#ffffff";
  const code = Object.fromEntries(codeKinds.map((kind) => [`code-${kind}`, p.code?.[kind] || text]));
  return {
    background: ground,
    foreground: text,
    card: lifted(dark ? 0.05 : 0.35),
    popover: lifted(dark ? 0.07 : 0.3),
    // A menu lies on a card, and at night what is nearer is lighter.
    menu,
    primary: accent,
    "primary-foreground": letters,
    "primary-hover": step(accent, letters, 1.2),
    // A button has to be seen before anybody points at it.
    secondary: button,
    "secondary-hover": seen(button.slice(0, 7), grounds, 1.15, grounds.map((g) => over(g, button))) ?? selected,
    muted: readable(on(dark ? 0.11 : 0.075), raised, away(raised), 1.21),
    "muted-foreground": silent,
    // Where something is selected: src/style.css.
    "muted-selected": quiet(chosen, silent),
    accent: hovered,
    selected,
    press,
    "press-filled": pressed([accent, p.c, p.cpp], ground),
    destructive: fixed(dark ? "#ff8a80" : "#b3261e"),
    border: on(dark ? 0.15 : 0.13),
    input: on(0.26),
    // The edge of a field is all that says it is one.
    field: [ground, sunken, lifted(dark ? 0.07 : 0.3)].reduce((colour, g) => readable(colour, g, away(ground), 3.25), on(0.4)),
    ring: on(0.58),
    sunken,
    // The frame around the panels: the sidebar, the bar and the tabs.
    frame,
    // What is not done yet has to be seen too, also in the row that is selected.
    well: apart(on(0.28), grounds),
    "well-selected": apart(on(0.28), chosen),
    chip: on(dark ? 0.13 : 0.095),
    // Drawings of memory take a little of the accent, so that they belong to the theme too.
    cell: mix(on(0.07), accent, 0.1),
    line: readable(mix(on(0.55), accent, 0.35), mix(on(0.07), accent, 0.1), text, 3),
    point,
    // A pointer is filled, and at night it must not outshine everything else.
    pointer: p.fill === "line" ? ground : dark ? mix(ground, accent, 0.3) : point,
    "pointer-text": dark || p.fill === "line" ? text : ground,
    // A switch that is off.
    off: readable(on(0.35), dark ? lifted(0.07) : sunken, text, 3.05),
    raised,
    c: p.c,
    "c-hover": step(p.c, ground, 1.2),
    cpp: p.cpp,
    "cpp-hover": step(p.cpp, ground, 1.2),
    good: fixed(dark ? "#4cc68b" : "#0d7040"),
    "good-selected": chosen.reduce((colour, g) => readable(colour, g, far), fixed(dark ? "#4cc68b" : "#0d7040")),
    "destructive-selected": chosen.reduce((colour, g) => readable(colour, g, far), fixed(dark ? "#ff8a80" : "#b3261e")),
    warn: fixed(dark ? "#e0ac4c" : "#865300"),
    "code-text": text,
    ...code,
    corner,
    pill,
    "block-from": `${block[0]}%`,
    "block-to": `${block[1]}%`,
    "block-line": `${block[2]}%`,
    "block-edge": `${block[3]}px`,
    "block-quiet": [p.c, p.cpp].reduce((colour, tone) => readable(colour, mix(ground, tone, Math.max(block[0], 5) / 100), text), silent),
  };
}

/** What is hard to read in a theme: where its text stands, and how well it is read there. */
export function faint(p: Palette) {
  const v = variables(p);
  const pairs: [name: string, colour: string, ground: string][] = [
    ["text", p.text, v.sunken!],
    ["accent", p.accent, p.ground],
    ["c", p.c, v.sunken!],
    ["cpp", p.cpp, v.sunken!],
    ...codeKinds.map((kind): [string, string, string] => [kind, v[`code-${kind}`]!, v.sunken!]),
  ];
  return new Map(pairs.map(([name, colour, ground]): [string, number] => [name, contrast(colour, ground)]).filter(([, value]) => value < 4.5));
}

/** Whether a ground is for the night. */
export const isDark = (ground: string) => light(ground) < 0.18;

/** Hue from 0 to 360, the other two from 0 to 100. */
export function toHsl(hex: string): [number, number, number] {
  const [r, g, b] = parts(hex).map((v) => v / 255) as [number, number, number];
  const [max, min] = [Math.max(r, g, b), Math.min(r, g, b)];
  const [d, l] = [max - min, (max + min) / 2];
  if (!d) return [0, 0, l * 100];
  const h = max === r ? ((g - b) / d + 6) % 6 : max === g ? (b - r) / d + 2 : (r - g) / d + 4;
  return [h * 60, (d / (1 - Math.abs(2 * l - 1))) * 100, l * 100];
}

export function fromHsl([h, s, l]: [number, number, number]) {
  const a = (s / 100) * Math.min(l / 100, 1 - l / 100);
  const f = (n: number) => {
    const k = (n + h / 30) % 12;
    return Math.round(255 * (l / 100 - a * Math.max(-1, Math.min(k - 3, 9 - k, 1))));
  };
  return `#${[f(0), f(8), f(4)].map((v) => v.toString(16).padStart(2, "0")).join("")}`;
}

const isColour = (v: unknown): v is string => typeof v === "string" && /^#[0-9a-f]{6}$/i.test(v);

/** A theme as a text that can be sent to somebody, and back. */
export const toText = ({ name, ground, text, accent, c, cpp, code, corners, depth, fill }: Palette) => JSON.stringify({ name, ground, text, accent, c, cpp, code, corners, depth, fill }, null, 2);

export function fromText(source: string): Palette | null {
  try {
    const v = JSON.parse(source) as Partial<Palette>;
    const main = [v.ground, v.text, v.accent, v.c, v.cpp];
    if (typeof v.name !== "string" || !v.name.trim() || !main.every(isColour)) return null;
    const [ground, text, accent, c, cpp] = main.map((x) => x!.toLowerCase()) as [string, string, string, string, string];
    const code = Object.fromEntries(codeKinds.map((kind) => [kind, v.code?.[kind]]).filter(([, colour]) => isColour(colour)).map(([kind, colour]) => [kind, colour!.toLowerCase()]));
    return { id: "", name: v.name.trim().slice(0, 40), dark: isDark(ground), ground, text, accent, c, cpp, code, corners: v.corners && Object.hasOwn(corners, v.corners) ? v.corners : "", depth: v.depth && Object.hasOwn(depths, v.depth) ? v.depth : "", fill: v.fill && Object.hasOwn(blocks, v.fill) ? v.fill : "" };
  } catch {
    return null;
  }
}
