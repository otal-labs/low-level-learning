import type { Choice, Effort, Message, ProviderID, ProviderStatus, Settings } from "../mygo";

/** Why a tutor cannot answer now, empty when it can or when that only shows once it is asked. Missing is what the local model is before it was downloaded. */
export const whyNot = (p: ProviderStatus, missing: string) =>
  p.unfit
    ? "This computer cannot run it"
    : p.id === "local" && missing && p.state !== "ready"
      ? `Its model ${missing}`
      : p.state === "failed"
        ? p.detail || "Not available"
        : p.id === "anthropic" && !p.keySaved
          ? "It needs an API key"
          : "";

type Efforts = Pick<Settings, "claudeEffort" | "localEffort">;
const efforts: [Effort, string][] = [["low", "Low"], ["medium", "Medium"], ["high", "High"], ["xhigh", "Extra High"], ["max", "Max"]];
const thinking: [Effort, string][] = [["off", "Off"], ["on", "On"]];
/** The levels of thinking that the learner's own model server says it has. */
type Levels = Effort[] | null | undefined;
/** How long a tutor can be asked to think. The local one thinks or does not, unless a server has levels for it. */
export const effortsOf = (id: ProviderID, levels: Levels) =>
  id !== "local" ? efforts : levels?.length ? [thinking[0]!, ...efforts.filter(([e]) => levels.includes(e))] : thinking;
/** What that is called for a tutor, and what nobody has to choose. */
export const effortWord = (id: ProviderID) => (id === "local" ? "Thinking" : "Effort");
export const usualEffort = (id: ProviderID, levels: Levels): Effort => (id !== "local" ? "medium" : !levels?.length ? "on" : levels.includes("high") ? "high" : levels[0]!);
/** An effort that a tutor has: the wanted one, or else the last one that was chosen for it. */
export const effortFor = (id: ProviderID, wanted: Effort, levels?: Levels, last?: Efforts) =>
  [wanted, id === "local" ? last?.localEffort : last?.claudeEffort].find((e) => effortsOf(id, levels).some(([it]) => it === e)) ?? usualEffort(id, levels);

/** What can be picked, in the order of the list. */
export const offered = (providers: ProviderStatus[], missing: string) => providers.flatMap((p) => (whyNot(p, missing) ? [] : (p.models ?? []).map((m): Choice => ({ provider: p.id, model: m.id, effort: "" }))));

/** What a key does in the open list, beside what every menu does: pick a model by its number, go a tutor on or back, or close it. */
export function pressed(e: { key: string; ctrlKey: boolean; metaKey: boolean; shiftKey: boolean }, choices: Choice[]): { pick: Choice } | { step: 1 | -1 } | "close" | null {
  if (!e.ctrlKey && !e.metaKey) return null;
  if (e.shiftKey) return e.key === "ArrowDown" ? { step: 1 } : e.key === "ArrowUp" ? { step: -1 } : e.key.toLowerCase() === "m" ? "close" : null;
  const pick = /^[1-9]$/.test(e.key) && choices[Number(e.key) - 1];
  return pick ? { pick } : null;
}

/** The questions that went to somebody else than the one before, by ID, and last who got the newest one. Whoever answered counts, since a
 * question can be answered again by another. */
export function changesOf(messages: Message[]) {
  const changes: Record<string, { from: string; to: string }> = {};
  let last = "";
  messages.forEach((m, i) => {
    if (m.role !== "learner") return;
    const next = messages[i + 1];
    const by = (next?.role === "tutor" && next.provider) || m.provider;
    if (last && by && by !== last) changes[m.id] = { from: last, to: by };
    last = by || last;
  });
  return { changes, last };
}

/** Two models of one tutor: nothing is handed over between them that somebody else would get to see. */
export const sameTutor = (providers: ProviderStatus[], a: string, b: string) => {
  const of = (by: string) => providers.find((p) => p.models?.some((m) => m.by === by))?.id;
  return of(a) === of(b);
};

/** True when the next question takes along what was only said on this computer so far. */
export function takesAlong(messages: Message[], tutor: ProviderStatus | undefined, providers: ProviderStatus[]) {
  const away = providers.filter((p) => p.leaves).flatMap((p) => p.models?.map((m) => m.by) ?? []);
  // What an answer from elsewhere came after was sent there with its question. Nobody knows who got a question without a name.
  const last = messages.findLast((m) => m.text && (m.role === "tutor" || !away.includes(m.provider)));
  return !!tutor?.leaves && !!last && !away.includes(last.provider);
}

/** The computer in the address of a model server, empty for this one. */
export function elsewhere(address: string) {
  const host = /^\s*(?:\w+:\/\/)?(?:[^/@]*@)?(\[[^\]]*\]|[^/:\s]*)/.exec(address)?.[1]?.toLowerCase() ?? "";
  return /^(localhost|127(\.\d+){3}|\[::1\]|)$/.test(host) ? "" : host;
}
