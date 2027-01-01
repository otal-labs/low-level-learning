import { useEffect, useRef } from "react";

/** A place that scrolls sideways can be reached with the Tab key, and one that shows everything is no stop on the way. It also knows
 * at which end there is more. */
export function useScrollKeys() {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const node = ref.current!;
    const look = () => {
      const more = node.scrollWidth - node.clientWidth;
      if (more > 1) node.tabIndex = 0;
      else node.removeAttribute("tabindex");
      node.toggleAttribute("data-before", node.scrollLeft > 1);
      node.toggleAttribute("data-after", more - node.scrollLeft > 1);
      node.style.setProperty("--along", `${more > 1 ? (node.scrollLeft / more) * 100 : 0}%`);
      node.style.setProperty("--part", `${(node.clientWidth / node.scrollWidth) * 100}%`);
    };
    const watch = new ResizeObserver(look);
    watch.observe(node);
    if (node.firstElementChild) watch.observe(node.firstElementChild);
    node.addEventListener("scroll", look, { passive: true });
    return () => {
      watch.disconnect();
      node.removeEventListener("scroll", look);
    };
  }, []);
  return ref;
}
