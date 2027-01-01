import { type ReactNode, useRef } from "react";

/** The editor takes longer to make than a lesson. Behind another tab it waits until somebody looks at the code of this lesson, and stays from then on. */
export function Seen({ of, visible, children }: { of: string; visible: boolean; children: ReactNode }) {
  const seen = useRef("");
  if (visible) seen.current = of;
  return seen.current === of && children;
}
