import { cn } from "cn";
import { ChevronDown } from "lucide-react";
import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { DropdownMenu, DropdownMenuContent, DropdownMenuRadioGroup, DropdownMenuRadioItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";

/** A row of files that goes on sideways where it does not fit. It fades there, goes along with the wheel, brings what is chosen into view,
 * and has a menu with all of them at its end. */
export function Strip({ chosen, all, name, onPick, onClosed, children, className }: { chosen: string; all: { id: string; label: ReactNode }[]; name: string; onPick: (id: string) => void; /** The menu is gone, and the keys have no place. */ onClosed: () => void; children: ReactNode; className?: string }) {
  const row = useRef<HTMLDivElement>(null);
  const [more, setMore] = useState({ before: false, after: false });
  useLayoutEffect(() => {
    const node = row.current!;
    const look = () => setMore({ before: node.scrollLeft > 1, after: node.scrollLeft + node.clientWidth < node.scrollWidth - 1 });
    // React listens to the wheel without the right to stop it, and the page below would scroll too.
    const wheel = (e: WheelEvent) => {
      if (Math.abs(e.deltaY) <= Math.abs(e.deltaX) || node.scrollWidth <= node.clientWidth) return;
      node.scrollLeft += e.deltaY;
      e.preventDefault();
    };
    look();
    const watch = new ResizeObserver(look);
    watch.observe(node);
    node.addEventListener("scroll", look, { passive: true });
    node.addEventListener("wheel", wheel, { passive: false });
    return () => {
      watch.disconnect();
      node.removeEventListener("scroll", look);
      node.removeEventListener("wheel", wheel);
    };
  }, [all.map((a) => a.id).join("\n")]);
  useLayoutEffect(() => {
    const node = row.current!;
    const tab = node.querySelector<HTMLElement>("[aria-selected=true]");
    if (!tab) return;
    const [left, right] = [tab.offsetLeft - 48, tab.offsetLeft + tab.offsetWidth + 48];
    if (left < node.scrollLeft) node.scrollLeft = left;
    else if (right > node.scrollLeft + node.clientWidth) node.scrollLeft = right - node.clientWidth;
  }, [chosen]);
  return (
    <div className={cn("flex shrink-0 items-center", className)}>
      <div ref={row} data-before={more.before || undefined} data-after={more.after || undefined} className="fade-x relative flex h-full min-w-0 flex-1 overflow-x-auto [scrollbar-width:none]">
        {children}
      </div>
      {(more.before || more.after) && (
        <DropdownMenu>
          <DropdownMenuTrigger className="mr-2 flex h-7 shrink-0 items-center gap-1.5 rounded-(--pill) px-2.5 text-[13px] text-muted-foreground transition-colors duration-100 hover:bg-accent hover:text-foreground data-open:chosen">
            {all.length} {name} <ChevronDown className="size-3.5" />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="max-h-[60vh] min-w-52 overflow-y-auto" onCloseAutoFocus={(e) => (e.preventDefault(), onClosed())}>
            <DropdownMenuRadioGroup value={chosen} onValueChange={onPick}>
              {all.map(({ id, label }) => (
                <DropdownMenuRadioItem key={id} value={id}>
                  {label}
                </DropdownMenuRadioItem>
              ))}
            </DropdownMenuRadioGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      )}
    </div>
  );
}
