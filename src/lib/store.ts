import { useSyncExternalStore } from "react";

export interface Store<T extends object> {
  get(): T;
  set(change: Partial<T> | ((now: T) => Partial<T>)): void;
  /** Reads a part of it in a component. The part has to be the same object while it did not change. */
  use<P>(pick: (now: T) => P): P;
  on(listener: () => void): () => void;
}

/** A value outside React, for what outlives a component: an answer that goes on while another conversation is open. */
export function store<T extends object>(now: T): Store<T> {
  const listeners = new Set<() => void>();
  const on = (listener: () => void) => {
    listeners.add(listener);
    return () => void listeners.delete(listener);
  };
  return {
    get: () => now,
    set(change) {
      now = { ...now, ...(typeof change === "function" ? change(now) : change) };
      for (const listener of [...listeners]) listener();
    },
    use: (pick) => useSyncExternalStore(on, () => pick(now)),
    on,
  };
}

let last: Promise<unknown> = Promise.resolve();

/** Everything that is saved goes through here. Go takes up calls side by side, so of two the older one could be saved last. */
export function inOrder<T>(save: () => Promise<T>): Promise<T> {
  const mine = last.then(save);
  last = mine.catch(() => {}); // told to whoever saved it
  return mine;
}

/** Choices about the view, which are nice to find again and no loss when they are gone. */
export function remembered(key: string): string {
  try {
    return localStorage.getItem(key) ?? "";
  } catch {
    return "";
  }
}

export function remember(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch {
    // A page without storage only forgets the view.
  }
}

export function forget(key: string) {
  try {
    localStorage.removeItem(key);
  } catch {
    // Likewise.
  }
}

export const words = (err: unknown) => {
  const text = err instanceof Error ? err.message : String(err);
  // A file name at the beginning keeps its spelling.
  const first = /^\S*[./]\w/.test(text) ? text.charAt(0) : text.charAt(0).toUpperCase();
  return first + text.slice(1) + (/[.!?]$/.test(text) ? "" : ".");
};
