import { cn } from "cn";
import { type ReactNode, useState } from "react";
import { Group, Panel, Separator, usePanelRef } from "react-resizable-panels";
import { remember, remembered } from "../lib/store";
import { sidebarWidth } from "./room";

/** The sidebar and the rest, with a handle between them. Its width is remembered, and stays when the window grows. */
export function Split({ side, children }: { side: ReactNode; children: ReactNode }) {
  const panel = usePanelRef();
  return (
    <Group className="size-full" onLayoutChanged={(_, { isUserInteraction }) => isUserInteraction && remember("sidebar width", `${Math.round(panel.current?.getSize().inPixels ?? sidebarWidth)}`)}>
      {side && (
        <>
          <Panel id="sidebar" panelRef={panel} defaultSize={Number(remembered("sidebar width")) || sidebarWidth} minSize={200} maxSize={400} groupResizeBehavior="preserve-pixel-size">
            {side}
          </Panel>
          <Handle
            label="Width of the sidebar"
            onReset={() => {
              panel.current?.resize(sidebarWidth);
              remember("sidebar width", `${sidebarWidth}`);
            }}
          />
        </>
      )}
      <Panel id="stage" minSize={400}>
        {children}
      </Panel>
    </Group>
  );
}

/** A line of one pixel that can be caught within ten, and that gets wide and dark once the pointer or the keyboard is at it. */
export function Handle({ label, down, onReset }: { label: string; down?: boolean; onReset: (handle: HTMLElement) => void }) {
  const [held, setHeld] = useState(false);
  return (
    <Separator
      aria-label={label}
      title=""
      onDoubleClick={(e) => onReset(e.currentTarget)}
      onPointerDown={() => {
        setHeld(true);
        addEventListener("pointerup", () => setHeld(false), { once: true });
      }}
      className={cn(
        "group/handle relative z-10 shrink-0 bg-border outline-none",
        down ? "h-px w-full cursor-row-resize after:inset-x-0 after:-top-[5px] after:h-[11px]" : "h-full w-px cursor-col-resize after:inset-y-0 after:-left-[5px] after:w-[11px]",
        "after:absolute after:content-['']",
      )}
    >
      <i
        className={cn(
          "pointer-events-none absolute z-10 rounded-full bg-ring opacity-0 transition-opacity delay-75 duration-150 group-hover/handle:opacity-100 group-focus-visible/handle:bg-foreground group-focus-visible/handle:opacity-100 group-focus-visible/handle:delay-0",
          held && "bg-foreground opacity-100",
          down ? "-top-px left-1/2 h-[3px] w-12 -translate-x-1/2" : "top-1/2 -left-px h-12 w-[3px] -translate-y-1/2",
        )}
      />
    </Separator>
  );
}
