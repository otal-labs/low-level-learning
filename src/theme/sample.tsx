import { cn } from "cn";
import { Title } from "../lesson/title";
import type { Palette } from "../mygo";
import { variables } from "./colours";

const line = (...parts: [kind: string, text: string][]) => parts;
const short = [
  line(["type", "int"], ["text", " "], ["operator", "*"], ["text", "p "], ["operator", "="], ["text", " "], ["operator", "&"], ["text", "age;"]),
  line(["keyword", "return"], ["text", " "], ["number", "0"], ["text", ";"]),
];
/** One of every kind that has a colour. */
const program = [
  line(["directive", "#include"], ["text", " "], ["string", "<stdio.h>"], ["text", "  "], ["comment", "// what is at p?"]),
  line(["type", "int"], ["text", " "], ["operator", "*"], ["text", "p "], ["operator", "="], ["text", " "], ["operator", "&"], ["text", "age;"]),
  line(["keyword", "if"], ["text", " (p "], ["operator", "!="], ["text", " "], ["constant", "NULL"], ["text", ") "], ["function", "printf"], ["text", "("], ["string", '"'], ["escape", "%d\\n"], ["string", '"'], ["text", ", "], ["operator", "*"], ["text", "p);"]),
  line(["keyword", "return"], ["text", " "], ["number", "0"], ["text", ";"]),
];

/** A theme on a small piece of page, in its own colours and not in those around it. */
export function Sample({ theme }: { theme: Palette }) {
  const v = variables(theme);
  const style = Object.fromEntries(Object.entries(v).map(([name, colour]) => [`--${name}`, colour]));
  return (
    <span aria-hidden style={style} className="block overflow-hidden rounded-lg bg-frame text-left text-foreground">
      <span className="flex items-center gap-1.5 px-2.5 pt-2 pb-1.5">
        <b className="flex-1 truncate text-[12px] font-[620] tracking-[-0.01em]">{theme.name}</b>
        <i className="size-2 rounded-full bg-c" />
        <i className="size-2 rounded-full bg-cpp" />
        <i className="h-2 w-5 rounded-(--pill) bg-primary" />
      </span>
      <span className="block overflow-hidden rounded-t-md bg-background px-2.5 pt-1.5 pb-2 font-mono text-[9.5px] leading-[1.55] whitespace-pre">
        {short.map((parts, i) => (
          <span key={i} className="block">
            {parts.map(([kind, text], j) => (
              <span key={j} style={{ color: `var(--code-${kind})` }}>{text}</span>
            ))}
          </span>
        ))}
      </span>
    </span>
  );
}

/** A theme on a piece of page with everything that it changes: the two languages, text, code and a drawing of memory. With onPick each part
 * says which colour it has. */
export function Scene({ theme, picked, onPick }: { theme: Palette; picked?: string; onPick?: (key: string) => void }) {
  const style = Object.fromEntries(Object.entries(variables(theme)).map(([name, colour]) => [`--${name}`, colour]));
  const cell = "flex h-7 w-20 items-center justify-center rounded-[calc(5px*var(--corner))] border-2 font-mono text-[12px]";
  const pick = (key: string) => ({ "data-pick": key, "data-picked": key === picked || undefined });
  return (
    // The list below has the same for the keyboard.
    <div
      aria-hidden
      style={style}
      onClick={(e) => onPick?.((e.target as HTMLElement).closest<HTMLElement>("[data-pick]")?.dataset.pick ?? "ground")}
      className={cn("@container overflow-hidden rounded-2xl border bg-frame text-foreground", onPick && "picking")}
    >
      <div className="flex gap-1 px-3 pt-1.5 text-[12px]">
        <span {...pick("text")} className="max-w-full truncate rounded-t-lg border-t-2 border-primary bg-background px-3 py-1">
          {theme.name || "Your theme"}
        </span>
      </div>
      <div {...pick("ground")} className="space-y-2.5 bg-background p-2.5">
        <div className="flex gap-4">
          <div className="lesson-block flex min-w-0 flex-1 gap-3.5 rounded-xl p-2.5 [--tone:var(--c)]">
            <div className="flex w-12 shrink-0 flex-col gap-0.5 text-[12px] font-semibold text-background">
              <span {...pick("c")} className="grid h-8 place-items-center rounded-t-lg bg-c">C</span>
              <span {...pick("cpp")} className="grid h-8 place-items-center rounded-b-lg bg-cpp">C++</span>
            </div>
            <div className="min-w-0 self-center [&_h1]:text-[20px]! [&_h1]:leading-7!">
              <div {...pick("text")} className="w-fit">
                <Title text="Pointers" language="c" />
              </div>
              <p {...pick("text")} className="mt-1 w-fit text-[12px] leading-snug text-muted-foreground">
                An address, and what is there.
              </p>
            </div>
          </div>
          <div {...pick("accent")} className="flex shrink-0 flex-col items-end justify-center gap-1.5 font-mono text-[12px] @max-[459px]:hidden">
            <span className="flex items-center gap-2">
              age <span className={cn(cell, "border-line bg-cell")}>31</span>
            </span>
            <span className="flex items-center gap-2">
              p <span className={cn(cell, "border-point bg-pointer text-pointer-text")}>0x7ffd</span>
            </span>
          </div>
        </div>
        <div className="relative overflow-hidden rounded-lg bg-sunken px-3 py-1.5 font-mono text-[12px] leading-[1.5] whitespace-pre [font-variant-ligatures:none]">
          {(onPick ? program : program.slice(1, 3)).map((parts, i) => (
            <div key={i}>
              {parts.map(([kind, text], j) => (
                <span key={j} {...pick(kind)} style={{ color: `var(--code-${kind})` }}>
                  {text}
                </span>
              ))}
            </div>
          ))}
          <span {...pick("accent")} className="absolute right-2 bottom-2 rounded-(--pill) bg-primary px-3 py-0.5 font-sans text-[12px] font-medium text-primary-foreground">
            Check
          </span>
        </div>
      </div>
    </div>
  );
}
