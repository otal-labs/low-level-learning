import { ChevronRight } from "lucide-react";
import { useEffect, useState } from "react";
import { complain } from "../lib/app";
import { History, type Memory } from "../mygo";
import { HistoryClock } from "./history";

/** Memories that were deleted, each with its history. The list is read again when the others change. */
export function DeletedMemories({ others, onHistory }: { others: Memory[]; onHistory: (memory: Memory) => void }) {
  const [list, setList] = useState<Memory[]>([]);
  useEffect(() => void History.deletedMemories().then((all) => setList(all ?? []), complain), [others]);
  if (!list.length) return null;
  return (
    <details className="group/deleted mt-7 border-t pt-4">
      <summary className="flex list-none items-center gap-2 rounded-md text-sm decoration-ring/60 underline-offset-4 hover:underline">
        Deleted
        <ChevronRight className="size-3.5 text-muted-foreground transition-transform duration-150 group-open/deleted:rotate-90" />
      </summary>
      <ul className="mt-2 divide-y">
        {list.map((m) => (
          <li key={m.id} className="flex items-center gap-4 py-2 text-muted-foreground">
            <span className="min-w-0 flex-1 truncate text-sm">{m.title}</span>
            <HistoryClock name={m.title} onClick={() => onHistory(m)} />
          </li>
        ))}
      </ul>
    </details>
  );
}
