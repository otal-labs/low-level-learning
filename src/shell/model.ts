import type { WorkspaceNode } from "react-resizable-panels";
import { type Node, type PanelId, panels } from "./arrangement";

export const names = Object.fromEntries(panels.map((p) => [p.id, p.name])) as Record<PanelId, string>;

/** An arrangement as the library has it. Least are the smallest sizes of a panel in pixels. */
export const toModel = (n: Node, least: (id: PanelId) => [width: number, height: number]): WorkspaceNode<null> =>
  "children" in n
    ? { type: "split", id: n.id, size: n.size, orientation: n.down ? "vertical" : "horizontal", children: n.children.map((c) => toModel(c, least)) }
    : {
        type: "tabset",
        id: n.id,
        size: n.size,
        selectedId: n.front,
        minWidth: `${Math.max(...n.tabs.map((id) => least(id)[0]))}px`,
        minHeight: `${Math.max(...n.tabs.map((id) => least(id)[1]))}px`,
        tabs: n.tabs.map((id) => ({ id, title: names[id], data: null })),
      };

export const fromModel = (n: WorkspaceNode<null>): Node =>
  n.type === "split"
    ? { id: n.id, size: Number(n.size) || 50, down: n.orientation === "vertical", children: n.children.map(fromModel) }
    : { id: n.id, size: Number(n.size) || 50, tabs: n.tabs.map((t) => t.id as PanelId), front: n.selectedId as PanelId };

/** Everything that tells two models apart, with sizes that are the same to the eye. */
export const print = (n: Node): string => ("children" in n ? `${n.id}:${Math.round(n.size * 4)}${n.down}(${n.children.map(print).join()})` : `${n.id}:${Math.round(n.size * 4)}[${n.tabs.join()}]${n.front}`);
