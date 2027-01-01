import { cn } from "cn";
import { X } from "lucide-react";
import { useEffect, useLayoutEffect, useMemo, useRef } from "react";
import { type TabNode, type TabRenderProps, type TabsetNode, TabCloseButton, useWorkspaceRef, Workspace, type WorkspaceChangedMeta, type WorkspaceModel, type WorkspaceNode } from "react-resizable-panels";
import { Button } from "@/components/ui/button";
import { Chat } from "../chat/chat";
import { Checks, Older } from "../editor/checks";
import { Code, CodeTools } from "../editor/code";
import { Output } from "../editor/output";
import { Ending } from "../editor/status";
import { openLesson, placeOf, run, work } from "../editor/work";
import { Lesson } from "../lesson/lesson";
import { app } from "../lib/app";
import { Keep } from "../lib/kept";
import { firstSizes, type Node, paneOf, type PanelId, panelsOf } from "./arrangement";
import { giveBack } from "./focus";
import { close, fitResult, keepHeight, layout, shown, take, touched, useVisible } from "./layout";
import { fromModel, names, print, toModel } from "./model";
import { Moved, sayMoved } from "./moved";
import { Safe } from "./safe";
import { Seen } from "./seen";
import { Handle } from "./split";

/** The smallest sizes, in pixels. */
const least: Record<PanelId, [width: number, height: number]> = { lesson: [380, 200], code: [400, 180], terminal: [280, 90], checks: [280, 90], chat: [340, 200] };

/** Whether only a width was changed. */
const sameHeights = (a: Node, b: Node): boolean => !("children" in a && "children" in b) || ((!a.down || a.children.every((c, i) => Math.abs(c.size - (b.children[i]?.size ?? 0)) < 0.5)) && a.children.every((c, i) => !b.children[i] || sameHeights(c, b.children[i]!)));

/** A pane that the library made for a dropped tab has no smallest size yet, and could be dragged or squeezed to nothing. */
const limits = (n: WorkspaceNode<null>): string => (n.type === "split" ? n.children.map(limits).join() : `${n.minWidth} ${n.minHeight}`);

const classNames = {
  tabset: "flex h-full min-h-0 min-w-0 flex-col",
  header: "@container flex h-10 shrink-0 items-stretch border-b bg-frame pr-2",
  tabList: "-mb-px flex min-w-0 shrink overflow-x-auto overflow-y-hidden [scrollbar-width:none]",
  toolbar: "flex min-w-0 flex-1 items-center justify-end gap-1 pl-3",
  tabPanels: "relative min-h-0 flex-1",
  tabContent: "h-full min-h-0 min-w-0",
  dropIndicator: "pointer-events-none z-30 rounded-xl border-2 border-primary bg-primary/12 transition-[inset,opacity] duration-150 ease-out",
  dragPreview: "z-50 rounded-lg border bg-popover px-3.5 py-2 text-[13px] font-[560] shadow-lg",
};

/** A drag that begins beside a tab would mark the text of the panels on its way. */
function keepUnmarked(e: React.MouseEvent) {
  const on = e.target as Element;
  if (on.closest("[data-tabset-header]") && !on.closest("button, [role=tab], [role=separator]")) e.preventDefault();
}

/** The pane a panel is in, to tell which one was moved. */
const home = (n: Node, id: PanelId) => paneOf(n, id)?.id;

/** The panels of a lesson: lesson, code, terminal, checks and chat. Each has a tab, which goes wherever it is dragged. A panel that is moved
 * goes on with what it does. Without a lesson the chat has the whole place, and no tab. */
export function Dock() {
  const ref = useWorkspaceRef<null, unknown>();
  const room = useRef<HTMLDivElement>(null);
  // Anything of this can change what is on the page.
  layout.use((l) => l);
  const { lessonId, scratch, error } = work.use((w) => w);
  const view = app.use((a) => a.view);
  run.now.use((r) => r.state);
  const tree = shown();
  const model = useMemo((): WorkspaceModel<null> => ({ version: 1, root: toModel(tree, (id) => least[id]) }), [print(tree)]);
  const alone = view !== "chat" || !(lessonId || scratch || error);

  useLayoutEffect(() => {
    const node = room.current!;
    const look = () => (layout.get().room !== node.clientWidth || layout.get().height !== node.clientHeight) && layout.set({ room: node.clientWidth, height: node.clientHeight });
    look();
    const watch = new ResizeObserver(look);
    watch.observe(node);
    return () => watch.disconnect();
  }, []);

  useLayoutEffect(() => {
    const now = ref.current;
    const root = now?.getModel().root;
    if (root && (print(fromModel(root)) !== print(tree) || limits(root) !== limits(model.root))) now!.setModel(model);
  }, [model]);

  // The pane that was used last is marked, and there is always one.
  const inUse = (to?: EventTarget | null) => {
    const all = [...room.current!.querySelectorAll("[data-tabset]")];
    const pane = (to instanceof Element && to.closest("[data-tabset]")) || all.find((p) => p.hasAttribute("data-active")) || all.find((p) => p.contains(document.activeElement)) || all[0];
    for (const p of all) p.toggleAttribute("data-active", p === pane);
  };
  // After the library has put its panes where they belong, which takes it another step.
  useEffect(() => {
    const frame = requestAnimationFrame(() => inUse());
    return () => cancelAnimationFrame(frame);
  });

  // Once a result is all there its panel gets the height it needs, and not while a program prints.
  const turn = run.now.use((r) => (r.state === "ended" ? r.turn : 0));
  const report = work.use((w) => w.report);
  useEffect(() => {
    if (!turn && !report) return;
    const fit = (least = 0) => {
      const held = [...(room.current?.querySelectorAll<HTMLElement>("[data-result]") ?? [])].find((e) => e.offsetHeight > 0);
      // Its tab is above it.
      if (held) fitResult(Math.max(least, 40 + [...held.children].reduce((sum, c) => sum + (Number((c as HTMLElement).dataset.used) || c.getBoundingClientRect().height), 0)));
    };
    // A passed check has a small form for a low panel. It gets room for the large one first, and then that one is measured.
    const timers = [setTimeout(() => fit(report?.passed ? 200 : 0), 200), ...(report?.passed ? [setTimeout(fit, 280)] : [])];
    return () => timers.forEach(clearTimeout);
  }, [turn, report]);

  const changed = ({ root }: WorkspaceModel<null>, { reason }: WorkspaceChangedMeta) => {
    if (reason === "set-model" || reason === "update") return;
    if (reason === "move" || reason === "close") setTimeout(giveBack);
    const next = fromModel(root);
    const gone = panelsOf(shown()).filter((id) => !panelsOf(next).includes(id));
    if (reason === "close") return gone.forEach(close);
    const before = shown();
    if (reason === "resize" && !sameHeights(before, next)) keepHeight(true);
    take(next, reason === "move");
    const front = (n: Node): PanelId[] => ("children" in n ? n.children.flatMap(front) : [n.front]);
    const now = front(next).find((id) => !front(before).includes(id));
    if (reason === "select" && (now === "lesson" || now === "code")) work.set({ tab: now });
    if (reason === "select" && (now === "terminal" || now === "checks")) work.set({ below: now });
    if (reason === "select" && now) touched(now);
    if (reason === "move") sayMoved(names[panelsOf(next).find((id) => home(next, id) !== home(before, id)) ?? "lesson"]);
  };

  return (
    <div ref={room} onFocusCapture={(e) => inUse(e.target)} onPointerDownCapture={(e) => inUse(e.target)} onMouseDown={keepUnmarked} data-alone={alone || undefined} className="dock h-full">
      <Workspace
        id="panels"
        workspaceRef={ref}
        defaultModel={model}
        onModelChanged={changed}
        className="size-full"
        classNames={classNames}
        renderTab={tab}
        renderTabContent={content}
        renderTabsetToolbar={toolbar}
        renderSeparator={separator}
        tabRemovalSelectionBehavior="recent"
      />
      <Moved />
    </div>
  );
}

const tab = ({ id, title }: TabNode<null>, { className, ...props }: TabRenderProps) => (
  <div
    {...props}
    data-low={id === "terminal" || id === "checks" || undefined}
    // Dragging it would mark the text on the way. This also keeps the keys from coming along, so they are brought.
    onMouseDown={(e) => {
      e.preventDefault();
      e.currentTarget.focus({ preventScroll: true, focusVisible: false } as FocusOptions);
    }}
    // Ctrl and Enter runs the program from here too, and is not a press on the tab.
    onKeyDown={(e) => (e.key === "Enter" && (e.ctrlKey || e.metaKey) ? undefined : props.onKeyDown?.(e))}
    className={cn(
      className,
      "group/tab relative flex shrink-0 cursor-pointer items-center gap-1.5 rounded-t-lg px-5 text-[13px] aria-selected:pr-2.5 text-muted-foreground transition-colors duration-100 select-none hover:text-foreground",
      "border-t-2 border-transparent -outline-offset-4! aria-selected:border-primary aria-selected:text-foreground",
      // A tab has the ground of its panel.
      id === "terminal" || id === "checks" ? "aria-selected:bg-sunken" : "aria-selected:bg-background",
    )}
  >
    {title}
    <TabCloseButton
      aria-label={`Close ${names[id as PanelId]}`}
      tabIndex={-1}
      className="hidden size-4 place-items-center rounded-[4px] text-muted-foreground opacity-70 transition-opacity duration-100 group-hover/tab:opacity-100 group-aria-selected/tab:grid hover:bg-accent hover:text-foreground group-focus-visible/tab:opacity-100"
    >
      <X className="size-3" strokeWidth={2.6} />
    </TabCloseButton>
  </div>
);

const toolbar = ({ selectedId }: TabsetNode<null>) => (selectedId === "code" ? <CodeTools /> : selectedId === "terminal" ? <Ended /> : selectedId === "checks" ? <Older /> : null);

function Ended() {
  const state = run.now.use((r) => r);
  // A program that could not be made is told of in the panel.
  return state.state === "ended" && !state.built ? null : <Ending run={state} className="truncate pr-2" />;
}

const separator = (orientation: "horizontal" | "vertical") => <Handle label={orientation === "horizontal" ? "Width of the panels" : "Height of the panels"} down={orientation === "vertical"} onReset={reset} />;

/** Pressing a handle twice brings back the sizes that the panels had at first. */
function reset(handle: HTMLElement) {
  const id = handle.closest("[data-split-id]")?.getAttribute("data-split-id");
  const find = (n: Node): Node | undefined => (n.id === id ? n : "children" in n ? n.children.map(find).find(Boolean) : undefined);
  const resize = (n: Node): Node => {
    if (!("children" in n)) return n;
    const sizes = n.id === id ? firstSizes(n) : {};
    return { ...n, children: n.children.map((c) => ({ ...resize(c), size: sizes[c.id] ?? c.size })) };
  };
  const tree = shown();
  if (!id || !find(tree)) return;
  keepHeight(false);
  take(resize(tree), false);
}

const content = ({ id }: TabNode<null>) => (
  <Safe>
    <Panel id={id as PanelId} />
  </Safe>
);

/** What is in a panel, whatever it is in. */
export function Panel({ id }: { id: PanelId }) {
  const { open, scratch, error, lessonId } = work.use((w) => w);
  // It asks by itself: the library does not draw a panel again that was put beside another.
  const code = useVisible("code");
  if (id === "chat") return <Chat />;
  if (id === "lesson" && error)
    return (
      <div role="alert" className="px-8 pt-12">
        <h2 className="text-[19px] font-[620]">This lesson could not be opened</h2>
        <p className="mt-2 mb-5 text-[15px] text-muted-foreground select-text">{error}</p>
        <Button size="pill-sm" onClick={() => void openLesson(lessonId)}>
          Try again
        </Button>
      </div>
    );
  if (!open && !scratch) return null;
  const at = (what: React.ReactNode) => <Keep of={open ? placeOf(open) : "example"}>{what}</Keep>;
  if (id === "code") return at(<Seen of={scratch ? `example ${scratch.id}` : placeOf(open!)} visible={code}><Code /></Seen>);
  if (id === "terminal") return at(<Output />);
  if (!open) return null;
  return at(
    id === "lesson" ? (
      <Lesson open={open} />
    ) : (
      <section aria-label="Checks" data-part="checks" className="h-full bg-sunken [container-type:size]">
        <div data-result className="fade-y h-full overflow-y-auto overscroll-contain [@container_(max-height:150px)]:[--fade-end:16px]">
          <div>
            <Checks open={open} />
          </div>
        </div>
      </section>
    ),
  );
}
