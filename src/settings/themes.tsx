import { cn } from "cn";
import { Plus } from "lucide-react";
import { type CSSProperties, useId, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { app, complain, saveSettings } from "../lib/app";
import { arrows } from "../lib/arrows";
import { inOrder, words } from "../lib/store";
import { type Palette, type Settings as Choices, type Theme, Themes } from "../mygo";
import { fromText, variables } from "../theme/colours";
import { finished } from "../theme/finished";
import { Sample, Scene } from "../theme/sample";
import { Segments } from "../theme/segments";
import { loadThemes, themeFor, themes } from "../theme/theme";

const modes: { id: Theme; name: string }[] = [
  { id: "light", name: "Day" },
  { id: "dark", name: "Night" },
  { id: "system", name: "Like the system" },
];

/** What the page looks like: one theme for the day, one for the night, and when to use which. */
export function ThemesPart({ settings }: { settings: Choices }) {
  const own = themes.use((t) => t.own) ?? [];
  const look = app.use((a) => a.theme);
  const [pasting, setPasting] = useState(false);
  const all = [...finished, ...own];
  const picked = themes.use((t) => t.picked);
  const shown = all.find((t) => t.id === picked && themeFor(t.dark) === t) ?? themeFor(look === "dark");

  const edit = (theme: Palette) => {
    app.set({ settingsPart: null });
    themes.set({ trying: theme });
  };
  const copy = ({ name, ...rest }: Palette) => {
    let free = `My ${name}`;
    for (let n = 2; all.some((t) => t.name === free); n++) free = `My ${name} ${n}`;
    edit({ ...rest, id: "", name: free });
  };
  const choose = (p: Palette) => {
    themes.set({ picked: p.id });
    void saveSettings({ ...(p.dark ? { night: p.id } : { day: p.id }), ...(settings.theme !== "system" && { theme: p.dark ? "dark" : "light" }) });
  };
  const remove = async (p: Palette) => {
    try {
      await inOrder(() => Themes.delete(p.id));
      await loadThemes();
      toast(`“${p.name}” is deleted`, {
        action: {
          label: "Undo",
          onClick: () =>
            void inOrder(() => Themes.save({ ...p, id: "" }))
              .then(async (saved) => (await loadThemes(), choose(saved)))
              .catch(complain),
        },
      });
    } catch (err) {
      complain(err);
    }
  };
  const [near, setNear] = useState<Palette | null>(null);
  const mine = own.some((t) => t.id === shown.id);

  const group = (title: string, dark: boolean) => (
    <section className="mt-3">
      <h3 className="mb-1.5 text-[13px] text-muted-foreground">
        {title}
        {look === (dark ? "dark" : "light") && <span className="text-foreground">, in use now</span>}
      </h3>
      <div role="radiogroup" onKeyDown={arrows} aria-label={title} className="grid grid-cols-2 gap-2 min-[760px]:grid-cols-4">
        {all
          .filter((t) => t.dark === dark)
          .map((t) => {
            const chosen = themeFor(dark).id === t.id;
            return (
              <button
                key={t.id}
                type="button"
                role="radio"
                aria-checked={chosen}
                aria-label={t.name}
                onClick={() => choose(t)}
                onPointerEnter={() => setNear(t)}
                onPointerLeave={() => setNear(null)}
                onFocus={() => setNear(t)}
                onBlur={() => setNear(null)}
                style={{ "--corner": variables(t).corner } as CSSProperties}
                className={cn("min-w-0 rounded-[calc(13px*var(--corner))] border border-input p-0.5 transition-[border-color,box-shadow] duration-150 hover:border-ring", chosen && "border-primary ring-1 ring-primary hover:border-primary")}
              >
                <Sample theme={t} />
              </button>
            );
          })}
      </div>
    </section>
  );

  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <Segments label="When to use which" all={modes} value={settings.theme} onChange={(theme) => (themes.set({ picked: "" }), void saveSettings({ theme }))} />
        <span className="flex-1" />
        <Button size="pill-sm" variant="ghost" aria-expanded={pasting} className="text-muted-foreground" onClick={() => setPasting(!pasting)}>
          Add a copied theme
        </Button>
        <Button size="pill-sm" variant="secondary" onClick={() => copy(shown)}>
          <Plus data-icon="inline-start" /> Make your own
        </Button>
      </div>
      {pasting && <Paste onDone={(p) => (setPasting(false), edit(p))} />}
      <div className="mt-3">
        <Scene theme={near ?? shown} />
      </div>
      {group("For the day", false)}
      {group("For the night", true)}
      {mine && (
        <div className="mt-3 -ml-3.5 flex flex-wrap items-center gap-2">
          <Button size="pill-sm" variant="ghost" onClick={() => edit(shown)}>
            Change “{shown.name}”
          </Button>
          <Button size="pill-sm" variant="ghost" className="ml-auto text-destructive hover:text-destructive" onClick={() => void remove(shown)}>
            Delete
          </Button>
        </div>
      )}
    </>
  );
}

/** A theme that somebody copied as text. It opens in the editor, and is saved there. */
function Paste({ onDone }: { onDone: (p: Palette) => void }) {
  const id = useId();
  const [error, setError] = useState("");
  return (
    <div className="mt-3">
      <label htmlFor={id} className="text-[13px] text-muted-foreground">
        The text of a theme
      </label>
      <Textarea
        id={id}
        autoFocus
        spellCheck={false}
        aria-invalid={!!error}
        onChange={(e) => {
          const theme = fromText(e.target.value);
          if (theme) onDone(theme);
          else setError(e.target.value.trim() ? words("this is not a theme. Copy one with Copy in the editor of a theme") : "");
        }}
        className="mt-1 h-20 resize-none font-mono text-[12px]"
      />
      {error && <p role="alert" className="mt-1.5 text-[13px] text-destructive">{error}</p>}
    </div>
  );
}
