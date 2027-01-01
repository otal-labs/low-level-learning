/** What a program printed, held against what it should have printed. */
export const linesOf = (text: string) => text.replace(/\s+$/, "").split("\n").map((line) => line.trimEnd());

const escaped = (text: string) => text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");

/** What is wrong, as short as the two outputs below it allow. Both values are named where they are short enough for two lines in a narrow panel. It is
 * HTML, as the sentence that came. */
export function headline(plain: string, expected: string, actual: string) {
  const short = plain
    .replace(" of the output", "")
    .replace(/^(Line \d+) (?:says |is missing <code>|has <code>|is the first ).*$/s, "$1 is different.")
    .replace(/^(Line \d+ .* spaces?(?: too many)?) between <code>.*$/s, "$1.");
  const many = alike(short, linesOf(expected), linesOf(actual));
  if (many) return many;
  const at = Number(/^Line (\d+) is different\.$/.exec(short)?.[1]) - 1;
  const [want, got] = [linesOf(expected)[at], linesOf(actual)[at]];
  const pieces = want && got ? differences(want, got) : null;
  if (!pieces) return short;
  const [should, says] = pieces.map((side) => {
    const first = side.findIndex((p) => p.differs);
    return side.slice(first, side.findLastIndex((p) => p.differs) + 1).map((p) => p.text).join("").trim();
  }) as [string, string];
  if (!should || !says || should.length + says.length > 24) return short;
  return `Line ${at + 1} should say <code>${escaped(should)}</code>. <span class="inline-block">Yours says <code>${escaped(says)}</code>.</span>`;
}

/** What a headline is about, as the name of a conversation: the spaces where they are what is wrong. */
export function matter(headline: string) {
  const [, much, more] = /(?:missing|have|has) (a|[a-z]+|\d+) spaces?( too many)?/.exec(headline) ?? [];
  if (!much) return "a check that fails";
  return more ? `${much === "a" ? "a space" : "spaces"} too many` : much === "a" ? "a missing space" : "missing spaces";
}

/** How many spaces a line has less than it should, below zero for more. Nothing when something else is wrong in it, or nothing at all. */
function spaces(want = "", got = "") {
  if (want === got || want.replaceAll(" ", "") !== got.replaceAll(" ", "")) return;
  const count = (of: [Piece[], Piece[]]) => of[1].reduce((n, p) => n + p.lacks, 0);
  const [less, more] = [count(differences(want, got)!), count(differences(got, want)!)];
  return less && more ? undefined : less - more;
}

/** One sentence for lines below each other that are all wrong in the same way, which is certain only where spaces are all that differs. */
function alike(short: string, want: string[], got: string[]) {
  const [, line, is, what] = /^Line (\d+) (is missing|has) ((?:a|two|three|four|five|\d+) spaces?(?: too many)?)\.$/.exec(short) ?? [];
  if (!line || want.length !== got.length) return;
  const from = Number(line) - 1;
  const wrong = spaces(want[from], got[from]);
  let end = from;
  while (wrong && end + 1 < want.length && spaces(want[end + 1], got[end + 1]) === wrong) end++;
  if (end === from) return;
  return `Lines ${from + 1} ${end === from + 1 ? "and" : "to"} ${end + 1} ${is === "has" ? "each have" : "are each missing"} ${what}.`;
}

/** Two rows laid next to each other by their longest common subsequence: what is the same shares a place, and what is only in one
 * has an empty place across from it. */
function align(a: string[], b: string[]): [string | undefined, string | undefined][] {
  const size = Array.from({ length: a.length + 1 }, () => new Uint16Array(b.length + 1));
  for (let i = a.length - 1; i >= 0; i--)
    for (let j = b.length - 1; j >= 0; j--) size[i]![j] = a[i] === b[j] ? size[i + 1]![j + 1]! + 1 : Math.max(size[i + 1]![j]!, size[i]![j + 1]!);
  const all: [string | undefined, string | undefined][] = [];
  let [i, j] = [0, 0];
  while (i < a.length || j < b.length) {
    if (i < a.length && j < b.length && a[i] === b[j]) all.push([a[i++], b[j++]]);
    else if (j >= b.length || (i < a.length && size[i + 1]![j]! >= size[i]![j + 1]!)) all.push([a[i++], undefined]);
    else all.push([undefined, b[j++]]);
  }
  return all;
}

export interface Row {
  want: string | undefined;
  got: string | undefined;
  /** Its number in what is expected, or in the learner's own where nothing is expected. */
  line: number;
}

/** Lines that changed stand next to each other, and only the ones left over have nothing across from them. */
export function rows(want: string[], got: string[]): Row[] {
  // shortcut: long outputs are compared line by line, a real diff when a lesson prints a thousand lines.
  if (want.length * got.length > 90_000) return Array.from({ length: Math.max(want.length, got.length) }, (_, i) => ({ want: want[i], got: got[i], line: i + 1 }));
  const all: Row[] = [];
  let [only, extra]: [string[], string[]] = [[], []];
  let [a, b] = [0, 0];
  const add = (want: string | undefined, got: string | undefined) => {
    if (want !== undefined) a++;
    if (got !== undefined) b++;
    all.push({ want, got, line: want !== undefined ? a : b });
  };
  const flush = () => {
    for (let i = 0; i < Math.max(only.length, extra.length); i++) add(only[i], extra[i]);
    [only, extra] = [[], []];
  };
  for (const [x, y] of align(want, got)) {
    if (x !== undefined && y !== undefined) {
      flush();
      add(x, y);
    } else if (x !== undefined) only.push(x);
    else extra.push(y!);
  }
  flush();
  return all;
}

export interface Piece {
  text: string;
  differs: boolean;
  /** How many spaces the other one has more here. */
  lacks: number;
}

/** The pieces of two lines that differ, by whole words and numbers, as a part of a number says nothing. None when the lines have nothing in common:
 * then they are different lines. */
export function differences(want: string, got: string): [Piece[], Piece[]] | null {
  const words = (line: string) => line.match(/[ \t]+|\d+(?:[.,]\d+)*|[\p{L}\p{N}_]+|[^\s]/gu) ?? [];
  const sides: [Piece[], Piece[]] = [[], []];
  const same = want.replaceAll(" ", "") === got.replaceAll(" ", "");
  // Where only spaces differ, each of them counts.
  const all = align(...([want, got].map((line) => (same ? [...line] : words(line))) as [string[], string[]]));
  if (!all.some(([a, b]) => b !== undefined && /\S/.test(a ?? "")) && !same) return null;
  for (const pair of all) {
    const differs = pair[0] !== pair[1];
    sides.forEach((side, s) => {
      const last = side.at(-1);
      if (last?.differs === differs) last.text += pair[s] ?? "";
      else side.push({ text: pair[s] ?? "", differs, lacks: 0 });
    });
  }
  if (same) sides[1].forEach((p, i) => (p.lacks = Math.max(0, sides[0][i]!.text.length - p.text.length)));
  return sides;
}
