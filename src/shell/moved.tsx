import { useEffect, useLayoutEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { store } from "../lib/store";
import { undo, visible } from "./layout";

const moved = store<{ name: string; at: number }>({ name: "", at: 0 });

/** Says for some seconds that a panel was moved, and how to take it back. */
export const sayMoved = (name: string) => moved.set({ name, at: Date.now() });

const size = { width: 190, height: 42 };

/** The foot of the editor, where only code is, or else of the first panel that has nothing to press there. */
function freePlace() {
  const press = [...document.querySelectorAll("button, a, input, textarea, summary, [role=separator]")].map((e) => e.getBoundingClientRect());
  const places = ["[data-part] .monaco-editor", "[role=tabpanel]"].flatMap((s) => [...document.querySelectorAll(s)]);
  const spots = places.map((p) => p.getBoundingClientRect()).filter((r) => r.width > size.width && r.height > 2 * size.height).map((r) => ({ left: r.left + (r.width - size.width) / 2, top: r.bottom - size.height - 14 }));
  return spots.find(({ left, top }) => !press.some((r) => r.left < left + size.width && r.right > left && r.top < top + size.height && r.bottom > top)) ?? spots[0];
}

export function Moved() {
  const { name, at } = moved.use((m) => m);
  const [spot, setSpot] = useState<{ left: number; top: number }>();
  const gone = () => moved.set({ name: "" });
  useLayoutEffect(() => {
    setSpot(undefined);
    if (!name) return;
    // The panels find their places in the steps after this one, and the editor is made only now when nobody has looked at the code before.
    let tries = 0;
    const timer = setInterval(() => {
      if (visible("code") && !document.querySelector(".monaco-editor") && ++tries < 8) return;
      clearInterval(timer);
      setSpot(freePlace());
    }, 150);
    return () => clearInterval(timer);
  }, [name, at]);
  useEffect(() => {
    if (!name) return;
    const timer = setTimeout(gone, 5000);
    addEventListener("resize", gone);
    return () => (clearTimeout(timer), removeEventListener("resize", gone));
  }, [name, at]);
  return (
    <div role="status" className="contents">
      {name && spot && (
        <div style={{ ...spot, ...size }} data-moved className="arrive fixed z-30 flex items-center justify-between rounded-(--pill) border bg-popover pr-1.5 pl-4 text-[13px] shadow-md">
          <span className="truncate">{name} moved</span>
          <Button size="pill-sm" variant="secondary" className="h-7" onClick={() => (undo(), gone())}>
            Undo
          </Button>
        </div>
      )}
    </div>
  );
}
