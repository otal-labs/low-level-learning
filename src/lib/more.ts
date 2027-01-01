import { useCallback, useRef, useState } from "react";

/** A ref for what scrolls, whether there is more of it below, and how to go there. Where a list ends between two rows nothing else would say so. */
export function useMore() {
  const [more, setMore] = useState(false);
  const box = useRef<HTMLElement | null>(null);
  const ref = useCallback((node: HTMLElement | null) => {
    box.current = node;
    if (!node) return;
    const look = () => setMore(node.scrollTop + node.clientHeight < node.scrollHeight - 2);
    look();
    const sized = new ResizeObserver(look);
    const changed = new MutationObserver(look);
    sized.observe(node);
    changed.observe(node, { childList: true, subtree: true, attributeFilter: ["open"] });
    node.addEventListener("scroll", look, { passive: true });
    return () => {
      sized.disconnect();
      changed.disconnect();
      node.removeEventListener("scroll", look);
    };
  }, []);
  const down = () => box.current?.scrollBy({ top: box.current.clientHeight * 0.8, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth" });
  return [ref, more, down] as const;
}
