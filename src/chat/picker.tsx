import { cn } from "cn";
import { Check, Plus, Search, Star } from "lucide-react";
import { type KeyboardEvent, useEffect, useRef, useState } from "react";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { app, complain } from "../lib/app";
import { remember, remembered } from "../lib/store";
import { type Choice, type ProviderID, type ProviderStatus, Tutor } from "../mygo";
import { Light } from "./composer";
import { TutorMark } from "./mark";
import { effortsOf, effortWord, offered, pressed, usualEffort, whyNot } from "./switching";
import { choose, levelsOf, picker, useElsewhere, useMissing, useTutor } from "./tutors";
import { ctrl } from "../lib/keys";

type Tab = ProviderID | "favourites";

const keyOf = (who: Choice) => `${who.provider} ${who.model}`;
const idOf = (who: Choice) => `tutor-${who.provider}-${who.model}`;
const starred = () => remembered("favourite tutors").split("\n").filter(Boolean);
const rail = "relative flex aspect-square w-full items-center justify-center rounded-md transition-colors duration-100 hover:bg-foreground/10 focus-visible:bg-foreground/10 focus-visible:outline-none";

/** Who answers from the next question on: the tutors at the side, their models beside them, and a search over all. */
export function TutorPicker() {
  const { open } = picker.use((p) => p);
  const { choice, tutor, by } = useTutor();
  const missing = useMissing();
  if (!tutor || !choice) return null;
  const level = effortsOf(choice.provider, tutor.efforts).find(([id]) => id === choice.effort)?.[1];
  return (
    <Popover open={open} onOpenChange={(open) => picker.set({ open, effort: false })}>
      <PopoverTrigger aria-label={`Tutor: ${by}, ${tutor.name}${level ? `, ${effortWord(choice.provider).toLowerCase()} ${level}` : ""}`} className="flex h-8 shrink-0 items-center gap-1.5 rounded-(--pill) px-2.5 text-[13px] font-medium whitespace-nowrap transition-colors duration-100 hover:bg-accent data-open:chosen">
        {tutor.state !== "ready" && <Light state={tutor.unfit || (tutor.id === "local" && missing) ? "off" : tutor.state} />}
        <TutorMark id={tutor.id} className="size-4" />
        {by}
        {/* That the local tutor thinks is nothing to say each time. "Off" alone would read as if the tutor was. */}
        {choice.effort !== "on" && <span className="text-muted-foreground @max-[440px]:hidden">{choice.effort === "off" ? "No thinking" : level}</span>}
      </PopoverTrigger>
      <PopoverContent
        aria-label="Choose a tutor"
        align="end"
        side="top"
        sideOffset={20}
        collisionPadding={8}
        className="flex h-86.5 max-w-[calc(100vw-1rem)] max-sm:h-auto max-sm:w-90 max-sm:flex-col max-sm:overflow-y-auto"
        onCloseAutoFocus={(e) => {
          e.preventDefault();
          // What comes next is the question.
          if (!app.get().settingsPart) document.getElementById("message")?.focus({ preventScroll: true });
        }}
      >
        <Choices choice={choice} />
      </PopoverContent>
    </Popover>
  );
}

function Choices({ choice }: { choice: Choice }) {
  const providers = app.use((a) => a.providers);
  const missing = useMissing();
  const host = useElsewhere();
  const [favourites, setFavourites] = useState(starred);
  const ready = offered(providers, missing);
  const [tab, setTab] = useState<Tab>(() => (ready.some((who) => favourites.includes(keyOf(who))) ? "favourites" : choice.provider));
  const [query, setQuery] = useState("");
  const [at, setAt] = useState<string>(keyOf(choice));
  const search = useRef<HTMLInputElement>(null);
  useEffect(() => void Tutor.look().catch(complain), []);

  const words = query.trim().toLowerCase();
  const all = providers.flatMap((p) => (whyNot(p, missing) ? [] : (p.models ?? []).map((m) => ({ tutor: p, name: m.name, who: { provider: p.id, model: m.id } as Choice }))));
  const rows = all.filter((r) => (words ? `${r.name} ${r.tutor.name}`.toLowerCase().includes(words) : tab === "favourites" ? favourites.includes(keyOf(r.who)) : r.tutor.id === tab));
  const shown = rows.map((r) => r.who);
  const active = Math.max(0, rows.findIndex((r) => keyOf(r.who) === at));
  const setup = words || tab === "favourites" ? undefined : providers.find((p) => p.id === tab && whyNot(p, missing));
  const marked = rows[active] && idOf(rows[active].who);
  useEffect(() => void document.getElementById(marked ?? "")?.scrollIntoView({ block: "nearest" }), [marked]);
  const tabs: Tab[] = ["favourites", ...providers.map((p) => p.id)];

  const column = useRef<HTMLDivElement>(null);
  const toEffort = () => column.current?.querySelector<HTMLElement>("[tabindex='0']")?.focus();
  const { effort } = picker.use((p) => p);
  useEffect(() => void (effort && toEffort()), [effort]);
  // The list stays open, and the keys go on to how long it thinks.
  const pick = (who: Choice) => {
    if (keyOf(who) !== keyOf(choice)) void choose({ provider: who.provider, model: who.model });
    setAt(keyOf(who));
    requestAnimationFrame(toEffort);
  };
  const settings = () => {
    picker.set({ open: false });
    app.set({ settingsPart: "tutor" });
  };
  const go = (to: Tab) => {
    setTab(to);
    setQuery("");
  };
  const star = (who: Choice) => {
    const next = favourites.includes(keyOf(who)) ? favourites.filter((f) => f !== keyOf(who)) : [...favourites, keyOf(who)];
    setFavourites(next);
    remember("favourite tutors", next.join("\n"));
  };
  const keys = (e: KeyboardEvent<HTMLElement>) => {
    if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key.toLowerCase() === "e") {
      e.preventDefault();
      return toEffort();
    }
    const what = pressed(e, shown);
    if (!what) return;
    e.preventDefault();
    if (what === "close") picker.set({ open: false });
    else if ("step" in what) go(tabs.at((tabs.indexOf(tab) + what.step) % tabs.length)!);
    else pick(what.pick);
  };
  const searchKeys = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey || e.nativeEvent.isComposing) return;
    if ((e.key === "ArrowDown" || e.key === "ArrowUp") && rows.length) {
      e.preventDefault();
      setAt(keyOf(shown.at((active + (e.key === "ArrowDown" ? 1 : -1)) % shown.length)!));
    } else if (e.key === "Enter") {
      e.preventDefault();
      if (rows[active]) pick(rows[active].who);
      else if (setup) settings();
    } else if (e.key === "ArrowLeft" && !query) {
      e.preventDefault();
      e.currentTarget.closest("[role=dialog]")?.querySelector<HTMLElement>("[aria-pressed=true]")?.focus();
    } else if (e.key === "ArrowRight" && e.currentTarget.selectionStart === query.length) {
      e.preventDefault();
      if (rows[active]) pick(rows[active].who);
      else toEffort();
    }
  };

  return (
    <div onKeyDown={keys} className="flex min-w-0 flex-1 max-sm:flex-col">
      <div className="flex min-h-0 w-90 shrink-0 max-sm:w-full">
      <div
        role="toolbar"
        aria-label="Tutors"
        aria-orientation="vertical"
        onKeyDown={(e) => {
          if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return;
          const buttons = [...e.currentTarget.querySelectorAll("button")];
          const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
          if (e.key === "ArrowRight") search.current?.focus();
          else if (step) buttons.at((buttons.indexOf(document.activeElement as HTMLButtonElement) + step) % buttons.length)?.focus();
          else return;
          e.preventDefault();
        }}
        className="flex w-11 shrink-0 flex-col gap-1 bg-foreground/[0.03] p-1"
      >
        <Side label="Favourites" chosen={tab === "favourites" && !words} onPick={() => go("favourites")}>
          <Star aria-hidden className="size-5 fill-current" />
        </Side>
        <div aria-hidden className="border-b" />
        {providers.map((p) => (
          <Side key={p.id} label={labelOf(p, missing, host)} chosen={tab === p.id && !words} faint={!!whyNot(p, missing)} onPick={() => go(p.id)}>
            <TutorMark id={p.id} className="size-5" />
          </Side>
        ))}
        <span className="mt-auto">
          <Side label="Tutor settings" onPick={settings}>
            <Plus aria-hidden className="size-5 text-muted-foreground" />
          </Side>
        </span>
      </div>
      <div className="flex min-w-0 flex-1 flex-col border-l max-sm:min-h-52 bg-foreground/[0.015]">
        <label className="block shrink-0 cursor-text px-3 pt-2.5">
          <span className="relative block border-b pb-1.5 transition-colors duration-100 focus-within:border-ring">
            <Search aria-hidden className="pointer-events-none absolute top-1.5 left-0 size-4 text-muted-foreground" />
            <input
              ref={search}
              autoFocus
              role="combobox"
              aria-label="Search models"
              aria-expanded
              aria-controls="tutor-models"
              aria-activedescendant={marked}
              placeholder="Search models…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onKeyDown={searchKeys}
              className="h-6.5 w-full bg-transparent pl-6 text-sm leading-6.5 outline-none placeholder:text-muted-foreground"
            />
          </span>
        </label>
        <div id="tutor-models" role="listbox" aria-label="Models" className="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto px-2 py-1.5">
          {rows.map((r, i) => {
            const key = keyOf(r.who);
            const mine = favourites.includes(key);
            return (
              <div
                key={key}
                id={idOf(r.who)}
                role="option"
                aria-label={`${r.name}, ${r.tutor.name}`}
                aria-selected={key === keyOf(choice)}
                aria-keyshortcuts={i < 9 ? `Control+${i + 1}` : undefined}
                onPointerMove={() => setAt(key)}
                onClick={() => pick(r.who)}
                className={cn("group flex min-h-8 shrink-0 cursor-pointer items-center gap-2 rounded-sm px-2 py-1 text-sm", i === active && "bg-foreground/[0.09]")}
              >
                <TutorMark id={r.tutor.id} className="size-4" />
                <span className="truncate">{r.name}</span>
                {key === keyOf(choice) && <Check aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />}
                <button
                  type="button"
                  tabIndex={i === active ? 0 : -1}
                  aria-label={mine ? "Remove from favourites" : "Add to favourites"}
                  onClick={(e) => {
                    e.stopPropagation();
                    star(r.who);
                    search.current?.focus();
                  }}
                  className={cn("ml-auto flex size-6 shrink-0 items-center justify-center rounded-sm text-muted-foreground hover:bg-foreground/10", (!mine || tab === "favourites") && i !== active && "opacity-0 group-hover:opacity-100")}
                >
                  <Star aria-hidden className={cn("size-3", mine && "fill-current text-warn")} />
                </button>
                {i < 9 && <kbd className={cn("flex h-5 min-w-5 shrink-0 items-center justify-center rounded bg-foreground/[0.07] px-1 font-sans text-xs font-medium", i !== active && "text-muted-foreground")}>{ctrl}+{i + 1}</kbd>}
              </div>
            );
          })}
          {!rows.length && !setup && <p className="p-2 text-center text-sm text-muted-foreground">{words ? "No models found" : favourites.length ? "Your favourites are not ready" : "No favourites yet. Press the star beside a model."}</p>}
        </div>
        {setup && (
          <div className="shrink-0 border-t px-3 py-2.5 text-xs leading-snug">
            <p className="text-muted-foreground">{whyNot(setup, missing)}</p>
            <button type="button" onClick={settings} className="mt-1 rounded-sm font-medium underline decoration-ring/60 underline-offset-4 hover:decoration-foreground">
              Set it up
            </button>
          </div>
        )}
      </div>
      </div>
      <Efforts ref={column} choice={choice} name={all.find((r) => keyOf(r.who) === keyOf(choice))?.name ?? ""} back={() => search.current?.focus()} />
    </div>
  );
}

/** How long the picked model thinks before it answers. */
function Efforts({ ref, choice, name, back }: { ref: React.Ref<HTMLDivElement>; choice: Choice; name: string; back: () => void }) {
  const own = app.use((a) => levelsOf(a.providers));
  const levels = effortsOf(choice.provider, own);
  const keys = (e: KeyboardEvent<HTMLElement>) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "ArrowLeft") back();
    else {
      const rows = [...e.currentTarget.querySelectorAll<HTMLElement>("[role=radio]")];
      const at = rows.indexOf(document.activeElement as HTMLElement);
      const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
      const letter = e.key.length === 1 && e.key !== " ";
      const to = step ? rows[at + step] : letter ? [...rows.slice(at + 1), ...rows.slice(0, at + 1)].find((r) => r.textContent!.toLowerCase().startsWith(e.key.toLowerCase())) : undefined;
      if (!step && !letter) return;
      to?.focus();
    }
    e.preventDefault();
  };
  return (
    <div ref={ref} onKeyDown={keys} className="flex min-h-0 w-48 shrink-0 flex-col border-l bg-foreground/[0.015] max-sm:w-full max-sm:border-t max-sm:border-l-0">
      <div className="mx-3 mt-2.5 flex h-8.25 shrink-0 items-center gap-2 border-b pb-1.5 text-sm text-muted-foreground">
        <span>{effortWord(choice.provider)}</span>
        <span className="ml-auto truncate">{name}</span>
      </div>
      <div role="radiogroup" aria-label={`${effortWord(choice.provider)} of ${name}`} className="flex flex-col gap-0.5 px-2 py-1.5">
        {levels.map(([id, label]) => (
          <button
            key={id}
            type="button"
            role="radio"
            aria-checked={id === choice.effort}
            tabIndex={id === choice.effort ? 0 : -1}
            onClick={() => id !== choice.effort && void choose({ effort: id })}
            className="flex h-8 w-full shrink-0 items-center gap-2 rounded-sm px-2 text-left text-sm outline-none hover:bg-foreground/[0.09] focus-visible:bg-foreground/[0.09]"
          >
            <span className="flex-1">{label}</span>
            {id === choice.effort ? <Check aria-hidden className="size-3.5 text-muted-foreground" /> : id === usualEffort(choice.provider, own) && <span className="text-xs text-muted-foreground">Default</span>}
          </button>
        ))}
      </div>
      <p className="mt-auto px-4 py-3 text-xs leading-snug text-muted-foreground">
        {choice.provider === "local" ? `${own?.length ? "More takes" : "Takes a few seconds"} longer, and is right more often. In a call it is always off, so you wait less.` : "More takes longer and uses more of your plan or key. A call always uses Low, so you wait less."}
      </p>
    </div>
  );
}

const labelOf = (p: ProviderStatus, missing: string, host: string) => {
  const to = p.leaves ? "Anthropic" : host;
  return `${p.name}. ${whyNot(p, missing) || (to ? `What it sees goes to ${to}` : "Nothing leaves this computer")}`;
};

/** A button in the narrow column at the side, with a line at the edge while it is the chosen one. */
function Side({ label, chosen, faint, onPick, children }: { label: string; chosen?: boolean; faint?: boolean; onPick: () => void; children: React.ReactNode }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button type="button" aria-label={label} aria-pressed={chosen} onClick={onPick} className={rail}>
          <span className={cn("contents", faint && "[&>svg]:opacity-45")}>{children}</span>
          {chosen && <i aria-hidden className="absolute right-0 h-5 w-0.75 rounded-full bg-primary" />}
        </button>
      </TooltipTrigger>
      <TooltipContent side="left" sideOffset={8}>
        {label}
      </TooltipContent>
    </Tooltip>
  );
}
