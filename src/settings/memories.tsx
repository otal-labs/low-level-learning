import { cn } from "cn";
import { ChevronRight, Plus, Trash2 } from "lucide-react";
import { useEffect, useId, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { complain } from "../lib/app";
import { DeletedMemories } from "../history/deleted";
import { HistoryClock } from "../history/history";
import { undelete } from "../history/memory";
import { arrows } from "../lib/arrows";
import { forgetKept, useKept } from "../lib/kept";
import { inOrder, words } from "../lib/store";
import { type Category, type Memory, Memories as Service } from "../mygo";

const categories: { id: Category; name: string; about: string }[] = [
  { id: "tutor", name: "How you want to be taught", about: "" },
  { id: "design", name: "Design", about: "How the app looks" },
  { id: "project", name: "Project", about: "How the app is built" },
];

const blank: Memory = { id: "", title: "", body: "", category: "tutor", enabled: true };

/** The standing instructions that go with every question. */
export function Memories({ onHistory }: { onHistory: (memory: Memory) => void }) {
  const [list, setList] = useState<Memory[] | null>(null);
  const [error, setError] = useState("");
  // A click beside the dialog closes it, and must not take a half written memory along.
  const [editing, setEditing] = useKept<string | null>("memory open", () => null);
  const close = () => {
    if (editing !== null) forgetKept(`memory ${editing}`);
    setEditing(null);
  };

  const load = () =>
    Service.list().then(
      (all) => setList(all ?? []),
      (err) => setError(words(err)),
    );
  useEffect(() => void load(), []);

  const save = async (memory: Memory) => {
    await inOrder(() => Service.save(memory));
    await load();
  };
  const remove = async (memory: Memory) => {
    try {
      await inOrder(() => Service.delete(memory.id));
      close();
      await load();
      toast(`“${memory.title}” is deleted`, { action: { label: "Undo", onClick: () => void undelete(memory).then(load, complain) } });
    } catch (err) {
      complain(err);
    }
  };

  const group = ({ id, name, about }: (typeof categories)[number]) => {
    const own = (list ?? []).filter((m) => m.category === id);
    if (!own.length) return null;
    return (
      <section key={id} className="mt-2">
        <h3 className="text-[13px] leading-8 text-muted-foreground">
          {name}{about && ` · ${about}`}
        </h3>
        <ul className="divide-y">
          {own.map((m) =>
            editing === m.id ? (
              <li key={m.id}>
                <Form memory={m} onSave={save} onClose={close} onRemove={() => void remove(m)} />
              </li>
            ) : (
              <li key={m.id} className="group flex items-center gap-6">
                <button type="button" aria-label={`Change ${m.title}`} onClick={() => setEditing(m.id)} className={cn("min-w-0 flex-1 rounded-lg py-2.5 text-left", !m.enabled && "text-muted-foreground")}>
                  <span className="block text-sm font-[560] decoration-ring/60 underline-offset-4 group-hover:underline">{m.title}</span>
                  {m.body && <span className="mt-0.5 block text-[13px] leading-snug text-muted-foreground">{m.body}</span>}
                </button>
                <HistoryClock name={m.title} onClick={() => onHistory(m)} className="-mx-4" />
                <Switch aria-label={`Use ${m.title}`} checked={m.enabled} onCheckedChange={(enabled) => void save({ ...m, enabled }).catch(complain)} />
              </li>
            ),
          )}
        </ul>
      </section>
    );
  };

  if (error) return <p role="alert" className="text-sm text-destructive select-text">{error}</p>;
  if (!list) return null;
  return (
    <>
      <div className="flex items-center justify-between gap-6">
        <p className="text-[13px] leading-snug text-muted-foreground">The tutor reads these with every question.</p>
        <Button size="pill-sm" onClick={() => setEditing("")} disabled={editing === ""}>
          <Plus data-icon="inline-start" /> Add
        </Button>
      </div>
      {editing === "" && <Form memory={blank} onSave={save} onClose={close} />}
      {!list.length && editing !== "" && <p className="mt-10 text-center text-sm text-muted-foreground">Nothing yet. Tell the tutor what you know already, or how you like things explained.</p>}
      {categories.slice(0, 1).map(group)}
      {list.some((m) => m.category !== "tutor") && (
        <details className="group/about mt-2 border-t pt-3">
          <summary className="flex list-none items-center gap-2 rounded-md text-sm decoration-ring/60 underline-offset-4 hover:underline">
            What the tutor knows about the app
            <ChevronRight className="size-3.5 text-muted-foreground transition-transform duration-150 group-open/about:rotate-90" />
          </summary>
          <p className="mt-1 max-w-[52ch] text-[13px] leading-snug text-muted-foreground">Notes of the people who made it, told to the tutor as background. You can change or delete them.</p>
          {categories.slice(1).map(group)}
        </details>
      )}
      <DeletedMemories others={list} onHistory={onHistory} />
    </>
  );
}

function Form({ memory, onSave, onClose, onRemove }: { memory: Memory; onSave: (memory: Memory) => Promise<void>; onClose: () => void; onRemove?: () => void }) {
  const [now, setNow] = useKept(`memory ${memory.id}`, () => memory);
  const [error, setError] = useState("");
  const [title, body] = [useId(), useId()];
  return (
    <form
      className="my-3 rounded-2xl border p-4"
      onKeyDown={(e) => {
        if (e.key !== "Escape") return;
        // Escape leaves the form and not the whole dialog.
        e.stopPropagation();
        onClose();
      }}
      onSubmit={(e) => {
        e.preventDefault();
        onSave({ ...now, enabled: memory.enabled }).then(onClose, (err) => setError(words(err)));
      }}
    >
      <label htmlFor={title} className="text-[13px] text-muted-foreground">
        Title
      </label>
      <Input id={title} autoFocus value={now.title} onChange={(e) => setNow({ ...now, title: e.target.value })} className="mt-1 h-9" />
      <label htmlFor={body} className="mt-3 block text-[13px] text-muted-foreground">
        What the tutor should know
      </label>
      <Textarea id={body} value={now.body} onChange={(e) => setNow({ ...now, body: e.target.value })} className="mt-1 max-h-60 min-h-20 leading-relaxed" />
      <div role="radiogroup" onKeyDown={arrows} aria-label="Category" className="mt-3 flex gap-1">
        {categories.map(({ id, name }) => (
          <button key={id} type="button" role="radio" aria-checked={now.category === id} onClick={() => setNow({ ...now, category: id })} className={cn("h-8 rounded-(--pill) px-3 text-[13px] text-muted-foreground transition-colors duration-100 hover:text-foreground", now.category === id && "chosen text-foreground")}>
            {name}
          </button>
        ))}
      </div>
      {error && (
        <p role="alert" className="mt-3 text-[13px] text-destructive">
          {error}
        </p>
      )}
      <div className="mt-4 flex items-center gap-2">
        <Button type="submit" size="pill-sm" disabled={!now.title.trim()}>
          Save
        </Button>
        <Button type="button" size="pill-sm" variant="ghost" onClick={onClose}>
          Cancel
        </Button>
        <span className="flex-1" />
        {onRemove && (
          <Button type="button" size="pill-sm" variant="ghost" className="text-destructive hover:text-destructive" onClick={onRemove}>
            <Trash2 data-icon="inline-start" /> Delete
          </Button>
        )}
      </div>
    </form>
  );
}
