import { cn } from "cn";
import { type CSSProperties, useLayoutEffect, useRef, useState } from "react";
import type { MemoryArea, MemoryCard, MemoryCell, MemoryStep } from "../mygo";
import { useScrollKeys } from "./keys";
import { Line } from "./quiz";
import { type Column, grid, type Plan } from "./grid";

/** Memory as boxes. A pointer is a box in ink that holds an address, and its arrow leads to the box with that address. Every length is a
 * multiple of 4 px and every line 2 px, so that they are whole at 125 and 150 percent too. */
export function Memory({ card, bare }: { card: MemoryCard; bare?: boolean }) {
  const scroller = useScrollKeys();
  const figure = useRef<HTMLElement>(null);
  // The same drawing may come again as another object, when a conversation is read anew. A plan is for one object only.
  const [made, setMade] = useState<{ card: MemoryCard; plan: Plan } | null>(null);
  const plan = made?.card === card && made.plan;

  useLayoutEffect(() => {
    const fit = () => setMade({ card, plan: grid(card.steps, figure.current!.clientWidth - (bare ? 0 : 40)) });
    fit();
    const watch = new ResizeObserver(fit);
    watch.observe(figure.current!);
    return () => watch.disconnect();
  }, [card, bare]);

  return (
    <figure ref={figure} className={cn("memory relative", !bare && "rounded-2xl bg-sunken")} style={{ "--weight": `${weight()}px` } as CSSProperties}>
      <p className="sr-only">{card.words}</p>
      <div ref={scroller} role="group" aria-label="Drawing of memory" className={cn("fade-x overflow-x-auto", bare ? "py-1" : "p-5")}>
        <div aria-hidden className="w-fit min-w-[min(320px,100%)]">
          {card.title && <p className="mb-4 w-0 min-w-full text-[13px] leading-5 text-muted-foreground"><Line html={card.title} /></p>}
          {plan && (
            <div className={cn("flex w-fit", plan.stacked && "flex-col")}>
              {card.steps.map((step, i) => (
                <Step key={i} step={step} plan={plan} className={i > 0 ? (plan.stacked ? "mt-5 border-t pt-4" : "ml-6 border-l pl-6") : ""} />
              ))}
            </div>
          )}
          {card.text && <p className="mt-4 w-0 min-w-full text-[13px] leading-5 text-muted-foreground"><Line html={card.text} /></p>}
        </div>
      </div>
    </figure>
  );
}

function Step({ step, plan, className }: { step: MemoryStep; plan: Plan; className: string }) {
  const place = useRef<HTMLDivElement>(null);
  const [arrows, setArrows] = useState<Arrow[]>([]);
  useLayoutEffect(() => {
    const node = place.current!;
    setArrows(route(node));
    // A column of the page may begin between two points of the screen, and every line here would be grey at its edges.
    const onPoints = () => {
      node.style.translate = "";
      const { left, top } = node.getBoundingClientRect();
      const off = (at: number) => (Math.ceil(at * devicePixelRatio) - at * devicePixelRatio) / devicePixelRatio;
      node.style.translate = `${off(left)}px ${off(top)}px`;
    };
    onPoints();
    const watch = new ResizeObserver(onPoints);
    watch.observe(node.closest("[data-panel]") ?? document.body);
    return () => watch.disconnect();
  }, [step, plan]);

  const { columns, named, raised, reached, lost } = plan.steps.get(step)!;
  const notes = columns.map(({ areas }) => step.areas[areas.at(-1)!]!.note);
  return (
    <div className={className} style={{ width: plan.width }}>
      {step.title && <p className="mb-3 text-[13px] leading-5 font-[560]"><Line html={step.title} /></p>}
      <div ref={place} className="relative">
        <div className="grid" style={{ gridTemplateColumns: columns.map((_, i) => `${plan.columns[i]!.width}px`).join(" "), columnGap: plan.gap }}>
          {columns.map((column, c) => (
            <div key={c} className="space-y-5">
              {column.areas.map((i, n) => {
                const area = step.areas[i]!;
                const first = n === 0;
                const look = { index: i, size: plan.columns[c]!, above: column.above, reached, lost };
                return (
                  <div key={i}>
                    {(area.name || (first && named)) && <h4 className="mb-2 h-5 text-[13px] leading-5 font-[560] whitespace-nowrap"><Line html={area.name} /></h4>}
                    {first && raised && !area.row && !(column.above && (area.cells?.[0]?.label || area.cells?.[0]?.address)) && <div className="h-5" />}
                    {area.row ? <Row area={area} {...look} /> : <Variables area={area} {...look} />}
                    {area.note && n < column.areas.length - 1 && <Note html={area.note} />}
                  </div>
                );
              })}
            </div>
          ))}
          {/* All notes begin at one height. */}
          {notes.some(Boolean) && notes.map((note, c) => <div key={`note ${c}`}>{note && <Note html={note} />}</div>)}
        </div>
        <svg className="pointer-events-none absolute inset-0 size-full overflow-visible">
          {arrows.map(({ d, head, bad }) => (
            <g key={d} className={cn("fill-none stroke-(length:--weight)", bad ? "stroke-destructive" : "stroke-point")} strokeLinejoin="round" strokeLinecap="round">
              <path d={d} />
              <path d={head} />
            </g>
          ))}
        </svg>
      </div>
    </div>
  );
}

/** All lines are 2 px, or the whole points of the screen that come nearest to it. */
const weight = () => Math.floor(2 * devicePixelRatio) / devicePixelRatio;

const Note = ({ html }: { html: string }) => <p className="mt-2 text-[13px] leading-5 text-muted-foreground"><Line html={html} /></p>;

interface Arrow {
  d: string;
  head: string;
  bad: boolean;
}

type Point = [number, number];

/** A line through these points, with round corners. */
function line(points: Point[]) {
  let d = `M${points[0]}`;
  for (let i = 1; i < points.length - 1; i++) {
    const [[ax, ay], [x, y], [bx, by]] = [points[i - 1]!, points[i]!, points[i + 1]!];
    const r = Math.min(8, Math.hypot(x - ax, y - ay) / 2, Math.hypot(bx - x, by - y) / 2);
    d += ` L${x - Math.sign(x - ax) * r} ${y - Math.sign(y - ay) * r} Q${x} ${y} ${x + Math.sign(bx - x) * r} ${y + Math.sign(by - y) * r}`;
  }
  return `${d} L${points.at(-1)}`;
}

const heads = { right: "m-7 -6 7 6-7 6", left: "m7 -6-7 6 7 6", up: "m-6 7 6-7 6 7" };

/** One rule for all arrows: out of the pointer, along the grid, and with a straight piece into the box. */
function route(node: HTMLElement): Arrow[] {
  const all = node.getBoundingClientRect();
  const at = (cell: HTMLElement) => {
    const r = cell.getBoundingClientRect();
    return { left: Math.round(r.left - all.left), right: Math.round(r.right - all.left), bottom: Math.round(r.bottom - all.top), y: Math.round(r.top - all.top + r.height / 2) };
  };
  // Arrows to the same box share their way, and those to others keep apart.
  const ways = new Map<string, number>();
  return [...node.querySelectorAll<HTMLElement>("[data-to]")].flatMap((source): Arrow[] => {
    const goal = source.dataset.to!;
    const target = node.querySelector<HTMLElement>(`[data-cell="${goal}"]`);
    if (!target) return [];
    const [a, b] = [at(source), at(target)];
    const low = "row" in source.dataset;
    const inner = "row" in target.dataset && !goal.endsWith(".0");
    const start: Point = low ? [a.left + 16, a.bottom] : [a.right, a.y];
    const over = b.left > a.right;
    const straight = over && !low && !inner && Math.abs(a.y - b.y) < 3;
    if (!straight && !ways.has(goal)) ways.set(goal, ways.size);
    const way = 8 * ((ways.get(goal) ?? 0) % 3);
    const under = Math.max(a.bottom, b.bottom) + 28 + (low ? way : 0);

    let points: Point[];
    let to: keyof typeof heads;
    if (inner || (low && !over)) {
      points = low ? [start, [a.left + 16, under], [b.left + 16, under], [b.left + 16, b.bottom + 3]] : [start, [a.right + 16 + way, a.y], [a.right + 16 + way, under], [b.left + 16, under], [b.left + 16, b.bottom + 3]];
      to = "up";
    } else if (over) {
      const x = low ? a.left + 16 : a.right + 16 + way;
      points = straight ? [start, [b.left - 3, a.y]] : [start, ...(low ? [] : [[x, a.y] as Point]), [x, b.y], [b.left - 3, b.y]];
      to = "right";
    } else {
      // In the same column it goes round on the right. A box that points somewhere itself has a line in the middle.
      const out = Math.max(a.right, b.right) + 20 + way;
      const y = target.dataset.to ? b.y - 12 : b.y;
      points = [start, [out, a.y], [out, y], [b.right + 3, y]];
      to = "left";
    }
    return [{ d: line(points), head: `M${points.at(-1)}${heads[to]}`, bad: target.dataset.bad === "true" }];
  });
}

interface Look {
  area: MemoryArea;
  index: number;
  size: Column;
  /** Names stand above the boxes that an arrow comes to from the left, where they would be in its way. */
  above: boolean;
  reached: Set<string>;
  /** Places that must not be used. */
  lost: Set<string>;
}

/** What a box says about itself to the arrows, and how it looks: a pointer is ink, what it leads to has an edge in ink, room that is not
 * used has only its edge, what is not yours a dashed one, and what must not be used any more is hatched and struck out in red. */
const box = (cell: MemoryCell, place: string, { reached, lost }: Pick<Look, "reached" | "lost">) => ({
  "data-cell": place,
  "data-to": cell.to || undefined,
  "data-bad": cell.bad,
  className: cn(
    "relative flex h-12 shrink-0 items-center border-(length:--weight) font-mono text-[15px] leading-5 whitespace-nowrap",
    cell.to
      ? lost.has(cell.to)
        ? "z-20 border-destructive bg-destructive text-background"
        : "z-20 border-point bg-pointer text-pointer-text"
      : cell.bad
        ? "hatched z-10 border-dashed border-destructive text-destructive line-through decoration-2"
        : cn("border-line", cell.outside ? "border-dashed" : cell.free ? "text-muted-foreground" : "bg-cell", reached.has(place) && "z-10 border-point"),
  ),
});
const addressLook = (cell: MemoryCell) => cn("text-[12px] leading-4 whitespace-nowrap", cell.bad && "text-destructive");

/** Variables: each has its name in front or above, and stands for itself. */
function Variables({ area, index, size, above, ...rest }: Look) {
  const sized = size.unit > 0;
  return (
    <div className={above ? "space-y-3" : "space-y-2"}>
      {(area.cells ?? []).map((cell, j) => {
        const { className, ...at } = box(cell, `${index}.${j}`, rest);
        const name = above ? (
          (cell.label || cell.address) && (
            <span className="mb-1 flex h-4 items-baseline gap-2 font-mono text-[13px] leading-4 whitespace-nowrap">
              {cell.label}
              <span className={addressLook(cell)}>{cell.label && cell.address && "at "}{cell.address}</span>
            </span>
          )
        ) : size.label > 0 ? (
          <span className="mr-3 shrink-0 text-right font-mono text-[13px] leading-5 whitespace-nowrap" style={{ width: size.label - 12 }}>
            {cell.label}
            {cell.address && <span className={cn("block", addressLook(cell))}>{cell.label && "at "}{cell.address}</span>}
          </span>
        ) : null;
        return (
          <div key={j} className={above ? "" : "flex items-center"}>
            {name}
            <span {...at} className={cn(className, "rounded-lg", cell.bytes ? "justify-center" : "px-3.5")} style={{ width: cell.bytes ? cell.bytes * size.unit + weight() : size.width - (above ? 0 : size.label) }}>
              {cell.value}
              <Bytes cell={cell} unit={size.unit} />
            </span>
            {sized && cell.bytes > 0 && <span className="ml-3 text-[13px] leading-5 whitespace-nowrap text-muted-foreground">{cell.bytes === 1 ? "1 byte" : `${cell.bytes} bytes`}</span>}
          </div>
        );
      })}
    </div>
  );
}

/** Cells without anything between them, as in an array, with the index above. With sizes the numbers count bytes. */
function Row({ area, index, size, ...rest }: Look) {
  const cells = area.cells ?? [];
  const widths = size.row(cells);
  const total = cells.reduce((sum, cell) => sum + cell.bytes, 0);
  const reached = cells.map((cell, j) => !!cell.to || (j > 0 && rest.reached.has(`${index}.${j}`)));
  let offset = 0;
  return (
    <div className={cn("flex", reached.some(Boolean) && "pb-9")}>
      {cells.map((cell, j) => {
        const label = cell.label || String(total ? offset : j);
        offset += cell.bytes;
        const { className, ...at } = box(cell, `${index}.${j}`, rest);
        return (
          <div key={j} className="relative shrink-0" style={{ width: widths[j] }}>
            <span className={cn("mb-1 block h-4 font-mono text-[12px] leading-4 whitespace-nowrap text-muted-foreground", cell.bytes ? "pl-1" : "flex justify-center")}>{label}</span>
            {/* Two boxes share the line between them. */}
            <span {...at} data-row className={cn(className, "justify-center", cell.bytes && "text-[14px]", j === 0 && "rounded-l-lg", j === cells.length - 1 && "rounded-r-lg")} style={{ width: widths[j]! + weight() }}>
              {cell.value}
              {total <= 24 && <Bytes cell={cell} unit={widths[j]! / (cell.bytes || 1)} />}
            </span>
            {cell.address && <span className={cn("absolute top-[72px] font-mono", reached[j] ? "left-[26px]" : "left-0.5", addressLook(cell))}>{cell.address}</span>}
          </div>
        );
      })}
      {cells.some((cell) => cell.address) && !reached.some(Boolean) && <span className="h-[88px]" />}
    </div>
  );
}

/** A line between every two bytes of a box, a short one where something is written. */
function Bytes({ cell, unit }: { cell: MemoryCell; unit: number }) {
  if (cell.bad || cell.to || cell.bytes < 2 || !unit) return null;
  return Array.from({ length: cell.bytes - 1 }, (_, i) => <i key={i} className={cn("absolute bottom-0 w-(--weight) bg-line", cell.value ? "h-2" : "h-full")} style={{ left: (i + 1) * unit - weight() }} />);
}
