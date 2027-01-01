import type { Comparison, HistoryOf, How, Version } from "../mygo";
import raw from "./data.json";

interface Kept extends Comparison {
  how: How;
  passed: boolean;
  added: number;
  removed: number;
  name: string;
}
const made = (raw as unknown as { history: { code: Kept[]; memory: Record<string, Kept[]> } }).history;
const of = (memory: string) => (memory ? (made.memory[memory] ?? []) : made.code);

/** Minutes ago, the newest first. */
const ages = [1, 24, 31, 1500, 1508];

export const fakeVersions = (memory: string, none: boolean): Version[] =>
  none ? [] : of(memory).map((v, i) => ({ ...v, id: i + 1 })).reverse().map(({ id, how, passed, added, removed, name }, i) => ({ id, at: new Date(Date.now() - ages[i]! * 60e3).toISOString(), how, passed, now: i === 0, added, removed, name }));

export const fakeComparison = ({ memoryId }: HistoryOf, id: number): Comparison => of(memoryId)[id - 1]!;
