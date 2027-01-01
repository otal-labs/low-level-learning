import type { DiffLine } from "../mygo";

/** A piece of a comparison: lines that stayed and are folded away, or lines to show. */
export type Piece = { folded: DiffLine[] } | { lines: DiffLine[] };

/** What stays visible around a change, and how many lines are worth a fold. */
const around = 3;
const worth = 4;

/** Folds long stretches that did not change. */
export function fold(lines: DiffLine[]): Piece[] {
  const pieces: Piece[] = [];
  const show = (more: DiffLine[]) => {
    const last = pieces.at(-1);
    if (last && "lines" in last) last.lines.push(...more);
    else if (more.length) pieces.push({ lines: [...more] });
  };
  for (let at = 0; at < lines.length; ) {
    let end = at;
    while (end < lines.length && !lines[end]!.sign === !lines[at]!.sign) end++;
    const run = lines.slice(at, end);
    const [head, tail] = [at === 0 ? 0 : around, end === lines.length ? 0 : around];
    if (run[0]!.sign || run.length < head + tail + worth) show(run);
    else {
      show(run.slice(0, head));
      pieces.push({ folded: run.slice(head, run.length - tail) });
      show(run.slice(run.length - tail));
    }
    at = end;
  }
  return pieces;
}

export type Row = [old: DiffLine | null, now: DiffLine | null];

/** Puts a line that went beside the one that it became. What is only in one text has nothing beside it. */
export function beside(lines: DiffLine[]): Row[] {
  const rows: Row[] = [];
  let [went, came]: [DiffLine[], DiffLine[]] = [[], []];
  const end = () => {
    for (const line of came) {
      const at = line.across ? went.findIndex((l) => l.old === line.across) : -1;
      // Both texts keep their order: what went before the pair stands above it.
      for (const old of went.splice(0, Math.max(at, 0))) rows.push([old, null]);
      rows.push([at < 0 ? null : went.shift()!, line]);
    }
    for (const line of went) rows.push([line, null]);
    [went, came] = [[], []];
  };
  for (const line of lines) {
    if (line.sign === "-") went.push(line);
    else if (line.sign === "+") came.push(line);
    else {
      end();
      rows.push([line, line]);
    }
  }
  end();
  return rows;
}
