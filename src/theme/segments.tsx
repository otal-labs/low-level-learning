import { cn } from "cn";
import { arrows } from "../lib/arrows";

/** One of a few, beside each other. */
export function Segments<T extends string>({ label, all, value, onChange, className }: { label: string; all: readonly { id: T; name: string }[]; value: T; onChange: (id: T) => void; className?: string }) {
  return (
    <div role="radiogroup" onKeyDown={arrows} aria-label={label} className={cn("flex w-fit rounded-(--pill) bg-muted p-[3px]", className)}>
      {all.map(({ id, name }) => (
        <button key={id} type="button" role="radio" aria-checked={value === id} tabIndex={value === id ? 0 : -1} onClick={() => onChange(id)} className={cn("h-7 flex-auto rounded-(--pill) px-2.5 text-[13px] whitespace-nowrap text-muted-foreground transition-colors duration-100 hover:text-foreground", value === id && "bg-raised text-foreground")}>
          {name}
        </button>
      ))}
    </div>
  );
}
