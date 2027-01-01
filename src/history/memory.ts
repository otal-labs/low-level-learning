import { inOrder } from "../lib/store";
import { History, type HistoryOf, type Language, type Memory } from "../mygo";

export const memoryHistory = (memory: Memory): HistoryOf => ({ memoryId: memory.id, lessonId: "", language: "" as Language });

export const bringBackMemory = (version: number) => inOrder(() => History.bringBackMemory(version));

/** Takes back that a memory was deleted. */
export async function undelete(memory: Memory) {
  const [last] = (await History.list(memoryHistory(memory))) ?? [];
  if (last) await bringBackMemory(last.id);
}
