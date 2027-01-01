import type { MemoryArea, MemoryCell, MemoryStep } from "../mygo";

/** The grid of the drawings of memory. All widths are worked out here, in steps of 4 px: a fraction of a pixel makes one line thicker than
 * the next, and a column that is wider after than before looks like a change that means something. */

/** A column as it is in every step of a card. */
export interface Column {
  width: number;
  /** Of it, the room for the names in front of the boxes. */
  label: number;
  /** One byte, where variables are drawn to scale. */
  unit: number;
  row(cells: MemoryCell[]): number[];
}

export interface Plan {
  stacked: boolean;
  /** One step. */
  width: number;
  gap: number;
  columns: Column[];
  steps: Map<MemoryStep, { columns: { areas: number[]; above: boolean }[]; named: boolean; raised: boolean; reached: Set<string>; lost: Set<string> }>;
}

const up = (n: number) => Math.ceil(n / 4) * 4;
const down = (n: number) => Math.floor(n / 4) * 4;
const sum = (all: number[]) => all.reduce((a, b) => a + b, 0);
const most = (all: number[]) => Math.max(0, ...all);

// JetBrains Mono is 0.6 of its size wide.
const value = (text: string) => text.length * 9;
const name = (text: string) => text.length * 7.8;
const small = (text: string) => text.length * 7.2;
const plain = (html: string) => html.replace(/<[^>]*>/g, "").replace(/&[^;]+;/g, "x").length * 7.2;

const cellsOf = (area: MemoryArea) => area.cells ?? [];

interface Need {
  label: number;
  least: number;
  best: number;
  /** The most bytes in a variable drawn to scale. */
  bytes: number;
}

/** What an area needs, and how wide it looks good. */
function need(area: MemoryArea, above: boolean, alone: boolean): Need {
  const cells = cellsOf(area);
  const head = plain(area.name);
  if (area.row) {
    const total = sum(cells.map((c) => c.bytes));
    if (total) return { label: 0, bytes: 0, least: up(Math.max(head, Math.min(320, total * 42), most(cells.map((c) => (c.value.length * 8.4 * total) / c.bytes)) + 4)), best: total * 64 };
    const each = cells.map((c) => up(Math.max(32, value(c.value) + 12, small(c.label) + 8)));
    const same = most(each) <= 96;
    return { label: 0, bytes: 0, least: up(Math.max(head, same ? most(each) * cells.length : sum(each))) + 4, best: (same ? 92 * cells.length : sum(each) * 1.4) + 4 };
  }
  const label = above ? 0 : up(most(cells.map((c) => Math.max(name(c.label), small(c.address && (c.label ? `at ${c.address}` : c.address)))))) + 12;
  const front = label > 12 ? label : 0;
  const bytes = most(cells.map((c) => c.bytes));
  if (bytes) return { label: front, bytes, least: front + bytes * 20 + 76, best: front + bytes * 52 + 76 };
  const inside = Math.max(84, most(cells.map((c) => value(c.value) + 32)), above ? most(cells.map((c) => name(c.label) + (c.address ? small(`at ${c.address}`) + 8 : 0))) : 0);
  return { label: front, bytes, least: Math.max(up(head), front + up(inside)), best: front + Math.max(inside, alone ? 280 : 200) };
}

/** The widths of the cells of a row that has this much room. */
function split(cells: MemoryCell[], room: number): number[] {
  const total = sum(cells.map((c) => c.bytes));
  if (total) {
    const unit = down((room - 2) / total);
    if (unit >= 12) return cells.map((c) => c.bytes * unit);
    return cells.map((c) => down(((room - 2) * c.bytes) / total));
  }
  const each = cells.map((c) => Math.max(32, value(c.value) + 12, small(c.label) + 8));
  if (most(each) <= 96) return cells.map(() => Math.min(92, down((room - 2) / cells.length)));
  return each.map((w) => down(((room - 2) * w) / sum(each)));
}

export function grid(steps: MemoryStep[], room: number): Plan {
  const known: Plan["steps"] = new Map();
  const needs: Need[] = [];
  let loops = false;
  for (const step of steps) {
    const places = step.areas.map(() => 0);
    const columns: { areas: number[]; above: boolean }[] = [];
    step.areas.forEach((area, i) => {
      if (area.below && columns.length) columns.at(-1)!.areas.push(i);
      else columns.push({ areas: [i], above: false });
      places[i] = columns.length - 1;
    });
    const reached = new Set<string>();
    const lost = new Set<string>();
    step.areas.forEach((area, i) => {
      for (const { to } of cellsOf(area)) {
        const [at, cell] = to.split(".").map(Number) as [number, number];
        if (!to || !step.areas[at]) continue;
        reached.add(to);
        if (cellsOf(step.areas[at])[cell]?.bad) lost.add(to);
        if (places[at]! > places[i]!) columns[places[at]!]!.above = true;
        else if (places[at] === places[i] && !area.row) loops = true;
      }
    });
    // The first boxes of all columns stand at one height, whatever stands above some of them.
    const first = columns.map(({ areas, above }) => ({ area: step.areas[areas[0]!]!, above }));
    known.set(step, { columns, named: first.some(({ area }) => !!area.name), raised: first.some(({ area, above }) => area.row || (above && cellsOf(area).some((c) => c.label || c.address))), reached, lost });
    columns.forEach(({ areas, above }, c) => {
      for (const i of areas) {
        const n = need(step.areas[i]!, above, columns.length === 1);
        const before = needs[c] ?? { label: 0, least: 0, best: 0, bytes: 0 };
        // A longer name in one area moves the boxes of all.
        const label = Math.max(before.label, n.label);
        needs[c] = { label, bytes: Math.max(before.bytes, n.bytes), least: Math.max(before.least - before.label, n.least - n.label) + label, best: Math.max(before.best, n.best) };
      }
    });
  }

  const boxes = sum(needs.map((n) => n.least));
  const roomy = needs.length > 2 ? 48 : 60;
  // An arrow needs 40 to turn.
  const gap = boxes + roomy * (needs.length - 1) > room ? 40 : roomy;
  const around = gap * (needs.length - 1) + (loops ? 40 : 0);
  const least = boxes + around;
  const beside = down((room - 49 * (steps.length - 1)) / steps.length);
  const stacked = steps.length > 1 && least > beside;
  const width = Math.max(least, stacked || steps.length < 2 ? down(room) : beside);

  // What is left goes to the columns that can still use it, by how much they can.
  const widths = needs.map((n) => n.least);
  const spare = width - around - sum(widths);
  const wants = needs.map((n) => Math.max(0, n.best - n.least));
  const share = Math.min(1, spare / (sum(wants) || 1));
  const columns = needs.map((n, i): Column => {
    const w = down(widths[i]! + wants[i]! * share);
    return { width: w, label: n.label, unit: n.bytes ? down((w - n.label - 76) / n.bytes) : 0, row: (cells) => split(cells, w) };
  });
  // What no box wants is left beside the whole drawing, which stands in the middle.
  return { stacked, width: stacked || steps.length < 2 ? sum(columns.map((c) => c.width)) + around : width, gap, columns, steps: known };
}
