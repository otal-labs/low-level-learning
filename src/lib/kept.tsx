import { createContext, type ReactNode, useContext, useState } from "react";

type Values = Map<string, unknown>;

const places = new Map<string, Values>();
const page: Values = new Map();
const Place = createContext<Values>(page);

/** Forgets what a part that stands in no place of its own kept. */
export const forgetKept = (name: string) => void page.delete(name);

/** What the parts inside keep with useKept is there again when they come back: another tab, a narrower window, another lesson. A
 * place is as long there as the app runs, or as the object that stands for it. */
export function Keep({ of, children }: { of: string | object; children: ReactNode }) {
  return <Place value={typeof of === "string" ? values(places, of) : values(passing, of)}>{children}</Place>;
}

const passing = new WeakMap<object, Values>();

function values<K>(all: { get(key: K): Values | undefined; set(key: K, value: Values): unknown }, key: K) {
  let found = all.get(key);
  if (!found) all.set(key, (found = new Map()));
  return found;
}

/** What is kept in a place, for somebody outside of it. */
export const keptIn = (place: string, name: string): unknown => places.get(place)?.get(name);

/** A state that outlives its component, by a name that nothing else in the same place has. */
export function useKept<T>(name: string, first: () => T): [T, (value: T) => void] {
  const kept = useContext(Place);
  const [now, setNow] = useState<T>(() => {
    if (!kept.has(name)) kept.set(name, first());
    return kept.get(name) as T;
  });
  return [
    now,
    (value) => {
      kept.set(name, value);
      setNow(() => value);
    },
  ];
}
