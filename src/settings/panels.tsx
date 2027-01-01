import { cn } from "cn";
import { ChevronRight } from "lucide-react";
import { useLayoutEffect, useMemo } from "react";
import { useWorkspaceRef, Workspace, type WorkspaceModel } from "react-resizable-panels";
import { Button } from "@/components/ui/button";
import { arrows } from "../lib/arrows";
import { named, type Node, type PanelId, panels, type Place, shape } from "../shell/arrangement";
import { arrange, close, layout, nameOf, open, place, placeNow, startOver, takeWide, undo } from "../shell/layout";
import { fromModel, print, toModel } from "../shell/model";
import { Handle } from "../shell/split";
import { Pick } from "./settings";

const edges: { id: Place; name: string }[] = [
  { id: "left", name: "On the left" },
  { id: "right", name: "On the right" },
  { id: "above", name: "At the top" },
  { id: "below", name: "At the bottom" },
];

/** Where the panels of a lesson stand, for whoever does not want to drag them. */
export function PanelsPart() {
  const all = layout.use((l) => l);
  const { wide, closed, before } = all;
  const now = nameOf(wide);
  return (
    <>
      <div role="radiogroup" onKeyDown={arrows} aria-label="Arrangement" className="grid grid-cols-2 gap-2 min-[760px]:grid-cols-4">
        {named.map(({ id, name, tree }) => (
          <button key={id} type="button" role="radio" aria-checked={now?.id === id} onClick={() => arrange(tree)} className="group rounded-xl text-left">
            <span className={cn("block h-[74px] overflow-hidden rounded-xl border border-input bg-frame p-[3px] transition-colors duration-150 group-hover:border-ring", now?.id === id && "border-primary ring-1 ring-primary group-hover:border-primary")}>
              <Drawing node={tree} />
            </span>
            <span className="mt-1.5 block text-[13px] leading-snug">{name}</span>
          </button>
        ))}
      </div>
      <Room />
      <p className="mt-2 text-[13px] leading-snug text-muted-foreground">Drag a name to another place, or a line between two panels. With the keyboard, Ctrl M on a name and then the arrow keys. Terminal and Checks open when a program runs.</p>
      {/* Each is there when it does something, so that none looks switched off. */}
      {(before || shape(wide) !== shape(named[0]!.tree)) && <div className="mt-4 flex gap-2">
        {shape(wide) !== shape(named[0]!.tree) && (
          <Button size="pill-sm" variant="secondary" onClick={startOver}>
            Put all panels back as they were at first
          </Button>
        )}
        {before && (
          <Button size="pill-sm" variant="ghost" onClick={undo}>
            Undo the last move
          </Button>
        )}
      </div>}
      <details className="group/places mt-5 border-t pt-3">
        <summary className="flex w-fit list-none items-center gap-1.5 rounded-md py-1 text-sm decoration-ring/60 underline-offset-4 hover:underline">
          Place each panel <ChevronRight className="size-3.5 text-muted-foreground transition-transform duration-150 group-open/places:rotate-90" />
        </summary>
      <div className="divide-y">
        {panels.map(({ id, name }) => {
          const at = closed.includes(id) ? "closed" : placeNow(all, id) || "between";
          return (
            <Pick
              key={id}
              label={name}
              value={at}
              options={[
                ...(at === "between" ? [{ id: "between", name: "Where you put it" }] : []),
                ...edges,
                ...panels.filter((p) => p.id !== id).map((p) => ({ id: `with ${p.id}`, name: `A tab with ${p.name}` })),
                { id: "closed", name: "Closed" },
              ]}
              onPick={(to) => put(id, to)}
            />
          );
        })}
      </div>
      </details>
    </>
  );
}

function put(id: PanelId, to: string) {
  if (to === "closed") return close(id);
  if (to === "between") return;
  // One that was only closed stays where it was.
  if (placeNow(layout.get(), id) !== to) place(id, to as Place);
  open(id);
}

/** The window, large enough to put its panels where one wants them. It is the arrangement of the page, with the panels that are closed now too. */
function Room() {
  const { wide: tree } = layout.use((l) => l);
  const ref = useWorkspaceRef<null, unknown>();
  const model = useMemo((): WorkspaceModel<null> => ({ version: 1, root: toModel(tree, () => [70, 50]) }), [print(tree)]);
  useLayoutEffect(() => {
    const now = ref.current;
    if (now && print(fromModel(now.getModel().root)) !== print(tree)) now.setModel(model);
  }, [model]);
  return (
    <div className="mt-4 h-[220px] overflow-hidden rounded-xl border border-input bg-background" role="group" aria-label="The window with its panels">
      <Workspace
        id="room"
        workspaceRef={ref}
        defaultModel={model}
        onModelChanged={({ root }, { reason }) => (reason === "move" || reason === "resize" || reason === "select") && takeWide(fromModel(root), reason === "move")}
        className="size-full"
        classNames={classNames}
        renderTab={({ id, title }, { className, ...props }) => (
          <div {...props} className={cn(className, "flex shrink-0 cursor-grab items-center rounded-t-lg px-3 text-[13px] text-muted-foreground select-none -outline-offset-4! hover:text-foreground aria-selected:text-foreground", id === "terminal" || id === "checks" ? "aria-selected:bg-sunken" : "aria-selected:bg-background")}>
            {title}
          </div>
        )}
        renderTabContent={({ id }) => <div className="h-full"><Drawing large node={{ id, size: 100, tabs: [id as PanelId], front: id as PanelId }} /></div>}
        renderSeparator={(orientation) => <Handle label={orientation === "horizontal" ? "Width of the panels" : "Height of the panels"} down={orientation === "vertical"} onReset={() => {}} />}
      />
    </div>
  );
}

const classNames = {
  tabset: "flex h-full min-h-0 min-w-0 flex-col",
  header: "flex h-8 shrink-0 items-stretch border-b bg-frame",
  tabList: "-mb-px flex min-w-0 overflow-hidden",
  tabPanels: "relative min-h-0 flex-1",
  tabContent: "h-full min-h-0 min-w-0",
  dropIndicator: "pointer-events-none z-30 rounded-lg border-2 border-primary bg-primary/12 transition-[inset,opacity] duration-150 ease-out",
  dragPreview: "z-50 rounded-lg border bg-popover px-3 py-1.5 text-[13px] font-[560] shadow-lg",
};

/** An arrangement as a small drawing: a lesson has lines, code has colours, and the chat has the tutor. */
function Drawing({ node, large }: { node: Node; large?: boolean }) {
  if ("children" in node)
    return (
      <span className={cn("flex h-full gap-[3px]", node.down && "flex-col")}>
        {node.children.map((c) => (
          <span key={c.id} className="min-h-0 min-w-0" style={{ flex: `${c.size} 1 0` }}>
            <Drawing node={c} />
          </span>
        ))}
      </span>
    );
  const bar = (width: string, colour = "bg-line/70") => <i className={cn("block rounded-full", large ? "h-[5px] max-w-[190px]" : "h-[3px]", width, colour)} />;
  return (
    <span className={cn("flex h-full flex-col overflow-hidden", node.front === "terminal" || node.front === "checks" ? "bg-sunken" : "bg-background", large ? "gap-2 p-3.5" : "gap-[3px] rounded-[calc(7px*var(--corner))] p-1.5", node.front === "chat" && "items-end justify-end")}>
      {node.front === "lesson" && [bar("w-1/2", "bg-foreground/70"), bar("w-full"), bar("w-4/5")]}
      {node.front === "code" && [bar("w-1/3", "bg-(--code-keyword)"), bar("w-2/3", "bg-(--code-function)"), bar("w-1/2", "bg-(--code-string)")]}
      {node.front === "terminal" && bar("w-1/4", "bg-good")}
      {node.front === "checks" && [bar("w-1/2", "bg-good"), bar("w-1/3", "bg-destructive")]}
      {node.front === "chat" && [bar("w-1/2"), bar("w-full", "bg-primary")]}
    </span>
  );
}
