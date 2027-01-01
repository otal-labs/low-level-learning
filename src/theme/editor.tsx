import { cn } from "cn";
import { Copy, TriangleAlert, X } from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Slider } from "@/components/ui/slider";
import { app, complain, saveSettings } from "../lib/app";
import { arrows } from "../lib/arrows";
import { inOrder, words } from "../lib/store";
import { type Corners, type Depth, type Fill, type Palette, Themes } from "../mygo";
import { codeKinds, faint, fromHsl, isDark, toHsl, toText } from "./colours";
import { Scene } from "./sample";
import { Segments } from "./segments";
import { loadThemes, themes } from "./theme";

const main = [
  ["ground", "Ground"],
  ["text", "Text"],
  ["accent", "Accent"],
  ["c", "C"],
  ["cpp", "C++"],
] as const;
const kinds: Record<(typeof codeKinds)[number], string> = {
  keyword: "Keywords",
  type: "Types",
  function: "Functions",
  string: "Texts",
  escape: "Escapes",
  number: "Numbers",
  constant: "Constants",
  directive: "Directives",
  operator: "Operators",
  comment: "Comments",
};

/** One of each, in the words of a program. */
const examples: Record<(typeof codeKinds)[number], string> = { keyword: "return", type: "int", function: "printf", string: '"text"', escape: "\\n", number: "42", constant: "NULL", directive: "#include", operator: "=", comment: "// why" };

const shapes: { id: Corners; name: string }[] = [
  { id: "", name: "Round" },
  { id: "small", name: "Small" },
  { id: "square", name: "Square" },
];
const frames: { id: Depth; name: string }[] = [
  { id: "flat", name: "Flat" },
  { id: "", name: "Quiet" },
  { id: "deep", name: "Deep" },
  { id: "tinted", name: "Tinted" },
];
const fills: { id: Fill; name: string }[] = [
  { id: "", name: "Soft" },
  { id: "line", name: "Line" },
  { id: "full", name: "Full" },
];

/** Changes a theme beside the page, which shows every step at once. Nothing is saved before it is asked for. */
export function ThemeEditor() {
  const trying = themes.use((t) => t.trying);
  const title = useId();
  const name = useId();
  const [open, setOpen] = useState("ground");
  const top = useRef<HTMLDivElement>(null);
  const [error, setError] = useState("");
  const there = !!trying;
  useEffect(() => {
    if (!there) return;
    setOpen("ground");
    setError("");
    document.getElementById(name)?.focus();
  }, [there]);
  if (!trying) return null;

  const change = (to: Partial<Palette>) => themes.set({ trying: { ...trying, ...to } });
  const leave = () => {
    themes.set({ trying: null });
    app.set({ settingsPart: "themes" });
  };
  const save = async () => {
    try {
      const saved = await inOrder(() => Themes.save(trying));
      await loadThemes();
      themes.set({ picked: saved.id });
      await saveSettings({ ...(saved.dark ? { night: saved.id } : { day: saved.id }), ...(app.get().settings?.theme !== "system" && { theme: saved.dark ? "dark" : "light" }) });
      leave();
    } catch (err) {
      setError(words(err));
    }
  };
  const pick = (key: string) => {
    setOpen(key);
    top.current?.scrollTo({ top: 0 }); // the piece of page and the sliders are seen together
  };
  const hard = faint(trying);
  const rows = [
    ...main.map(([key, label]) => ({ key: key as string, label: label as string, colour: trying[key], set: (colour: string) => change({ [key]: colour, ...(key === "ground" && { dark: isDark(colour) }) }) })),
    ...codeKinds.map((kind) => ({ key: kind as string, label: kinds[kind], colour: trying.code?.[kind] || trying.text, set: (colour: string) => change({ code: { ...trying.code, [kind]: colour } }) })),
  ];
  const now = rows.find((r) => r.key === open)!;
  const row = ({ key, label, colour }: (typeof rows)[number]) => (
    <button key={key} type="button" role="radio" aria-checked={open === key} onClick={() => pick(key)} className={cn("flex h-7 min-w-0 items-center gap-2 rounded-lg px-2 text-left text-[13px] transition-colors duration-100 hover:bg-accent [@media(max-height:820px)]:h-6", open === key && "chosen")}>
      <i className="size-4 shrink-0 rounded-[calc(5px*var(--corner))] border border-field" style={{ background: colour }} />
      <span className="truncate">{label}</span>
      {key in examples && <code className="min-w-0 flex-1 truncate text-right font-mono text-[12px] text-muted-foreground">{examples[key as keyof typeof examples]}</code>}
      {hard.has(key) && <TriangleAlert role="img" aria-label="Hard to read" className="size-3.5 shrink-0 text-warn" />}
    </button>
  );

  return (
    <aside
      role="dialog"
      aria-modal="false"
      aria-labelledby={title}
      onKeyDown={(e) => {
        if (e.key !== "Escape") return;
        e.stopPropagation();
        leave();
      }}
      className="fixed inset-y-0 right-0 z-40 flex w-[392px] flex-col border-l bg-popover"
    >
      <div className="flex h-14 shrink-0 items-center gap-3 [@media(max-height:820px)]:h-12 pr-2.5 pl-5">
        <h2 id={title} className="shrink-0 text-[17px] font-[620] tracking-[-0.01em]">
          Your theme
        </h2>
        <Input id={name} aria-label="Name" placeholder="Name" value={trying.name} maxLength={40} onChange={(e) => change({ name: e.target.value })} className="h-8 flex-1" />
        <Button variant="ghost" size="icon-pill" aria-label="Leave it as it was" className="text-muted-foreground" onClick={leave}>
          <X />
        </Button>
      </div>
      <div ref={top} className="fade-y min-h-0 flex-1 overflow-y-auto overscroll-contain px-3 pt-1 pb-4 [@media(max-height:820px)]:pb-2">
        <div className="px-2">
          <Scene theme={trying} picked={open} onPick={pick} />
          <p className="mt-1.5 text-[13px] leading-snug text-muted-foreground">Click what you want to change, here or below.</p>
        </div>
        <div role="radiogroup" aria-label="Colours" onKeyDown={arrows} className="mt-2">
          <div className="flex justify-between">{rows.slice(0, main.length).map(row)}</div>
          <div className="grid grid-cols-2">{rows.slice(main.length).map(row)}</div>
        </div>
        <section aria-label="Shape" className="mt-3 space-y-2 px-2 [@media(max-height:820px)]:mt-2 [@media(max-height:820px)]:space-y-1.5">
          <div className="flex items-center gap-3 text-[13px]">
            <span className="w-16 shrink-0">Corners</span>
            <Segments label="Corners" all={shapes} value={trying.corners} onChange={(corners) => change({ corners })} className="w-auto flex-1" />
          </div>
          <div className="flex items-center gap-3 text-[13px]">
            <span className="w-16 shrink-0">Frame</span>
            <Segments label="Frame" all={frames} value={trying.depth} onChange={(depth) => change({ depth })} className="w-auto flex-1" />
          </div>
          <div className="flex items-center gap-3 text-[13px]">
            <span className="w-16 shrink-0">Block</span>
            <Segments label="Block" all={fills} value={trying.fill} onChange={(fill) => change({ fill })} className="w-auto flex-1" />
          </div>
        </section>
      </div>
      <section aria-label={now.label} className="shrink-0 border-t px-3 pt-2.5">
        <Colour key={now.key} label={now.label} colour={now.colour} onChange={now.set} hard={hard.get(now.key)} />
      </section>
      {error && (
        <p role="alert" className="border-t px-5 pt-3 text-[13px] text-destructive">
          {error}
        </p>
      )}
      <div className={cn("flex shrink-0 items-center gap-2 px-5 py-3.5 [@media(max-height:820px)]:py-2.5", !error && "border-t")}>
        <Button size="pill-sm" disabled={!trying.name.trim()} onClick={() => void save()}>
          Save
        </Button>
        <Button size="pill-sm" variant="ghost" onClick={leave}>
          Cancel
        </Button>
        <span className="flex-1" />
        <Button size="pill-sm" variant="ghost" onClick={() => navigator.clipboard.writeText(toText(trying)).then(() => toast("The theme is copied as text"), complain)}>
          <Copy data-icon="inline-start" /> Copy
        </Button>
      </div>
    </aside>
  );
}

function Colour({ label, colour, onChange, hard }: { label: string; colour: string; onChange: (colour: string) => void; hard?: number }) {
  // Grey has no hue, and black and white no saturation. The sliders keep what they were put to.
  const [hsl, setHsl] = useState(() => toHsl(colour));
  const [text, setText] = useState(colour);
  const move = (at: number, value: number) => {
    const next = hsl.map((v, i) => (i === at ? value : v)) as [number, number, number];
    setHsl(next);
    setText(fromHsl(next));
    onChange(fromHsl(next));
  };
  const [h, s, l] = hsl;
  const slider = (at: number, name: string, max: number, track: string) => (
    <div className="flex items-center gap-3">
      <span className="w-[68px] shrink-0 text-[13px] text-muted-foreground">{name}</span>
      <Slider aria-label={`${label}, ${name}`} min={0} max={max} step={1} value={[Math.round(hsl[at]!)]} onValueChange={([v]) => move(at, v!)} style={{ "--track": track } as React.CSSProperties} className="**:data-[slot=slider-range]:bg-transparent **:data-[slot=slider-track]:h-3 **:data-[slot=slider-track]:border **:data-[slot=slider-track]:border-ring/60 **:data-[slot=slider-track]:[background:var(--track)]" />
    </div>
  );
  return (
    <div className="space-y-2 px-2 pb-3 [@media(max-height:820px)]:space-y-1.5 [@media(max-height:820px)]:pb-2">
      <div className="flex items-center gap-3">
        <label className="contents">
          <span className="w-[68px] shrink-0 truncate text-sm font-[560]">{label}</span>
          <Input
            value={text}
            spellCheck={false}
            maxLength={7}
            onChange={(e) => {
              const typed = e.target.value.trim().toLowerCase();
              setText(typed);
              if (!/^#[0-9a-f]{6}$/.test(typed)) return;
              setHsl(toHsl(typed));
              onChange(typed);
            }}
            onBlur={() => setText(colour)}
            className="h-8 flex-1 font-mono text-[13px]"
          />
        </label>
      </div>
      {slider(0, "Hue", 360, `linear-gradient(to right, ${[0, 60, 120, 180, 240, 300, 360].map((n) => `hsl(${n} 70% 50%)`).join()})`)}
      {slider(1, "Strength", 100, `linear-gradient(to right, hsl(${h} 0% ${l}%), hsl(${h} 100% ${l}%))`)}
      {slider(2, "Lightness", 100, `linear-gradient(to right, #000, hsl(${h} ${s}% 50%), #fff)`)}
      {hard !== undefined && <p className="text-[13px] leading-snug text-warn">Hard to read there: {hard.toFixed(1)} to 1, and 4.5 is good. You can keep it.</p>}
    </div>
  );
}
