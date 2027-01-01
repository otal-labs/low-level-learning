import { cn } from "cn";
import { Check, ChevronDown, ChevronRight, Ellipsis, Home, PanelLeft, Pencil, Search, Settings, SquarePen, Trash2 } from "lucide-react";
import { type ReactNode, useEffect, useRef, useState } from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { chats, goToLesson, newThread, openThread, remove, rename } from "../chat/threads";
import { work } from "../editor/work";
import { app, languageNames, leaveSidebar } from "../lib/app";
import { toggleSidebar } from "./room";
import { useKept } from "../lib/kept";
import { useMore } from "../lib/more";
import type { StageProgress, Summary } from "../mygo";
import { Cell } from "../progress/cells";
import { UpdateReady } from "../settings/updates";
import { ProgramsSoon } from "../system/system";
import { onCloseAutoFocus } from "./focus";
import { Hint } from "./hint";
import { ctrl } from "../lib/keys";

const row =
  "flex h-9 w-full min-w-0 items-center gap-2.5 rounded-lg px-2.5 text-left text-sm transition-colors duration-100 hover:bg-accent";

export function Sidebar() {
  const stages = app.use((a) => a.stages);
  const view = app.use((a) => a.view);
  const { current, list: threads } = chats.use((c) => c);
  const [list, more, down] = useMore();
  // One row says where one is: the open lesson, or else the conversation.
  const lesson = work.use((w) => !!w.lessonId);
  const chat = view === "chat" && !lesson;
  const go = (to: () => void) => () => {
    to();
    leaveSidebar();
  };
  return (
    <nav aria-label="Conversations and lessons" data-part="sidebar" className="flex h-full min-w-0 flex-col bg-frame">
      <div className="flex h-14 shrink-0 items-center justify-between pr-2.5 pl-4">
        <Mark className="size-6" />
        <Hint label="Hide the sidebar" keys={`${ctrl} B`}>
          <Button variant="ghost" size="icon-pill" aria-label="Hide the sidebar" onClick={() => toggleSidebar(false)} className="text-muted-foreground">
            <PanelLeft />
          </Button>
        </Hint>
      </div>
      <div className="px-2.5">
        <button type="button" aria-current={chat && !current ? "page" : undefined} className={cn(row, "font-medium", chat && !current && "chosen")} onClick={go(newThread)}>
          <SquarePen className="size-4" /> New conversation
        </button>
        <button type="button" aria-current={view !== "chat" ? "page" : undefined} className={cn(row, "font-medium", view !== "chat" && "chosen")} onClick={go(() => app.set({ view: "home" }))}>
          <Home className="size-4" /> Home
        </button>
        <button type="button" className={cn(row, "font-medium")} onClick={() => app.set({ finding: true })}>
          <Search className="size-4" /> <span className="flex-1">Find</span>
          <kbd className="font-sans text-[12px] font-normal text-muted-foreground">{ctrl} K</kbd>
        </button>
      </div>
      <div ref={list} className="fade-y mt-3 min-h-0 flex-1 overflow-y-auto overscroll-contain px-2.5 pb-1 [--fade-end:56px]">
        <Conversations list={threads} current={chat ? current : ""} go={go} />
        {stages && (
          <>
            <Heading>Lessons</Heading>
            {stages.filter((s) => !s.highlighted).map((stage) => <Stage key={stage.id} stage={stage} go={go} />)}
            <div className="mt-1.5 border-t pt-1.5">{stages.filter((s) => s.highlighted).map((stage) => <Stage key={stage.id} stage={stage} go={go} />)}</div>
          </>
        )}
      </div>
      {/* Its room is always there, so that the list does not move when it goes. */}
      <button type="button" aria-label="More below" tabIndex={-1} onClick={down} className={cn("mx-2.5 flex h-6 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors duration-100 hover:bg-accent hover:text-foreground", !more && "invisible")}>
        <ChevronDown className="size-4" />
      </button>
      <div className="shrink-0 px-2.5 pt-1 pb-2.5">
        <ProgramsSoon onClick={go(() => app.set({ view: "home" }))} />
        <UpdateReady />
        <button type="button" className={cn(row, "font-medium")} onClick={go(() => app.set({ settingsPart: "tutor" }))}>
          <Settings className="size-4" /> Settings
        </button>
      </div>
    </nav>
  );
}

/** The tutor: a cell of memory that looks at you. */
export function Mark({ className, blink }: { className?: string; blink?: boolean }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden className={cn("shrink-0", className)}>
      <rect x="1" y="1" width="22" height="22" rx="7.5" className="fill-foreground" />
      <g className={cn("fill-background", blink && "waiting")}>
        <rect x="7" y="8" width="3" height="7" rx="1.5" />
        <rect x="14" y="8" width="3" height="7" rx="1.5" />
      </g>
    </svg>
  );
}

const Heading = ({ children }: { children: ReactNode }) => <h2 className="px-2.5 pt-4 pb-1.5 text-[13px] font-medium text-muted-foreground">{children}</h2>;

function Conversations({ list, current, go }: { list: Summary[] | null; current: string; go: (to: () => void) => () => void }) {
  const [all, setAll] = useKept("all conversations", () => false);
  const [removing, setRemoving] = useState<Summary | null>(null);
  if (!list?.length) return null;
  const shown = all ? list : list.slice(0, 6);
  return (
    <>
      <Heading>Conversations</Heading>
      <ul>
        {shown.map((t) => (
          <Conversation key={t.id} thread={t} current={t.id === current} open={go(() => void openThread(t.id))} onRemove={() => setRemoving(t)} />
        ))}
      </ul>
      {list.length > 6 && (
        <button type="button" className={cn(row, "text-muted-foreground")} onClick={() => setAll(!all)}>
          {all ? "Show fewer" : `Show all ${list.length}`}
        </button>
      )}
      <AlertDialog open={!!removing} onOpenChange={(open) => !open && setRemoving(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete “{removing?.title}”?</AlertDialogTitle>
            <AlertDialogDescription>It goes from this computer, also from the app’s older copies. You cannot bring it back.</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Keep it</AlertDialogCancel>
            <AlertDialogAction variant="destructive" onClick={() => removing && void remove(removing.id)}>
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}

function Conversation({ thread, current, open, onRemove }: { thread: Summary; current: boolean; open: () => void; onRemove: () => void }) {
  const [renaming, setRenaming] = useState(false);
  const answering = chats.use((c) => !!c.answering[thread.id]);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (renaming) input.current?.select();
  }, [renaming]);
  if (renaming) {
    const finish = (save: boolean) => {
      const title = input.current?.value.trim();
      setRenaming(false);
      if (save && title && title !== thread.title) void rename(thread.id, title);
    };
    return (
      <li>
        <input
          ref={input}
          aria-label="Title of the conversation"
          defaultValue={thread.title}
          onBlur={() => finish(true)}
          onKeyDown={(e) => {
            if (e.key === "Enter") finish(true);
            if (e.key === "Escape") finish(false);
          }}
          className="h-9 w-full rounded-lg bg-accent px-2.5 text-sm"
        />
      </li>
    );
  }
  const question = thread.first.split("\n\n```")[0]!;
  const name = (
    <button type="button" aria-current={current ? "page" : undefined} onClick={open} className={cn(row, "group-focus-within:pr-9 group-hover:pr-9", current && "chosen")}>
      <span className="truncate">{thread.title}</span>
      {answering && <i aria-label="An answer is arriving" className="size-1.5 shrink-0 animate-pulse rounded-full bg-good" />}
    </button>
  );
  return (
    <li className="group relative">
      {/* The whole first question, without what the app put below it. */}
      {question && (question !== thread.title || question.length > 24) ? <Hint side="right" label={<span className="max-h-80 overflow-hidden whitespace-pre-wrap">{question}</span>}>{name}</Hint> : name}
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <button
            type="button"
            aria-label={`More for ${thread.title}`}
            className="absolute top-1 right-1 grid size-7 place-items-center rounded-md text-muted-foreground opacity-0 transition-opacity duration-100 group-hover:opacity-100 hover:text-foreground focus-visible:opacity-100 data-open:opacity-100"
          >
            <Ellipsis className="size-4" />
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-40" onCloseAutoFocus={onCloseAutoFocus}>
          <DropdownMenuItem onSelect={() => setTimeout(() => setRenaming(true))}>
            <Pencil /> Rename
          </DropdownMenuItem>
          <DropdownMenuItem variant="destructive" onSelect={onRemove}>
            <Trash2 /> Delete…
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </li>
  );
}

function Stage({ stage, go }: { stage: StageProgress; go: (to: () => void) => () => void }) {
  const lessonId = work.use((w) => w.lessonId);
  const here = stage.lessons.some((l) => l.lesson.id === lessonId);
  const view = app.use((a) => a.view);
  const [open, setOpen] = useKept(`stage ${stage.id}`, () => here);
  const working = work.use((w) => w.language);
  useEffect(() => {
    if (here) setOpen(true);
  }, [here]);
  // In the language they work in: somebody who does only C is through with a stage when C is.
  const language = stage[working].total ? working : working === "c" ? "cpp" : "c";
  const { done, total } = stage[language];
  if (!total) return <div className={cn(row, "text-muted-foreground hover:bg-transparent")}>{stage.title}</div>;
  return (
    <div>
      <button type="button" aria-expanded={open} className={cn(row, "group")} onClick={() => setOpen(!open)}>
        <span className="flex-1 truncate">{stage.title}</span>
        {done > 0 && <span className="sr-only">{`${done} of ${total} in ${languageNames[language]}`}</span>}
        <ChevronRight className={cn("size-3.5 text-muted-foreground transition-transform duration-150", open && "rotate-90")} />
      </button>
      {open && (
        <ul className="mb-1">
          {stage.lessons.map((l) => (
            <li key={l.lesson.id}>
              <button
                type="button"
                aria-current={l.lesson.id === lessonId ? "true" : undefined}
                onClick={go(() => void goToLesson(l.lesson.id))}
                className={cn(row, "h-8 pl-3 text-[13px]", l.lesson.id === lessonId ? cn("font-medium", view === "chat" && "chosen") : "text-muted-foreground hover:text-foreground")}
              >
                <Cell progress={l} className="h-3.5 w-2" />
                <span className="flex-1 truncate">{l.lesson.title}</span>
                {l.done && <Check role="img" aria-label="Done" strokeWidth={2.5} className="size-3.5 shrink-0 text-good" />}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
