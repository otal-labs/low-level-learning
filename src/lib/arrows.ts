import type { KeyboardEvent } from "react";

/** The arrow keys go through the choices of a group, as they do in one of the system. */
export function arrows(e: KeyboardEvent<HTMLElement>) {
  const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
  if (!step || !(e.target as HTMLElement).matches("[role=radio],[role=tab]")) return;
  const all = [...e.currentTarget.querySelectorAll<HTMLElement>("[role=radio],[role=tab]")];
  all[(all.indexOf(e.target as HTMLElement) + step + all.length) % all.length]?.focus();
  e.preventDefault();
}
