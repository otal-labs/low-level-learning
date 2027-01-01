import { cn } from "cn";
import { ArrowLeft, LayoutPanelLeft, MessageCircle, PanelLeft, SlidersHorizontal, SquareCode, SquareTerminal, ListChecks, BookOpen, Undo2, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { chooseLanguage, closePanel, work } from "../editor/work";
import { Place } from "../lesson/place";
import { app, findLesson, languageNames, languages } from "../lib/app";
import { UpdateReady } from "../settings/updates";
import { named, type PanelId, panels } from "./arrangement";
import { onCloseAutoFocus } from "./focus";
import { Hint } from "./hint";
import { arrange, close, layout, nameOf, open, undo, useClosed } from "./layout";
import { toggleSidebar, useSidebar } from "./room";
import { Mark } from "./sidebar";
import { ctrl } from "../lib/keys";

export const icons: Record<PanelId, typeof X> = { lesson: BookOpen, code: SquareCode, terminal: SquareTerminal, checks: ListChecks, chat: MessageCircle };

/** What is open, and what could be. */
export function Bar() {
  const sidebar = useSidebar();
  const closed = useClosed();
  return (
    <header onMouseDown={(e) => !(e.target as Element).closest("button") && e.preventDefault()} className="@container flex h-12 shrink-0 items-center gap-2 bg-frame pr-2 pl-3">
      {!sidebar && (
        <>
          <SidebarButton />
          <Mark className="mr-2 size-6" />
          <UpdateReady short />
        </>
      )}
      <Hint label="Close the lesson">
        <Button variant="ghost" size="icon-pill" aria-label="Close the lesson" className={cn("text-muted-foreground", sidebar && "-ml-1")} onClick={closePanel}>
          <ArrowLeft />
        </Button>
      </Hint>
      <LanguageSwitch />
      <span className="flex min-w-0 flex-1">
        <Place />
      </span>
      <span role="group" aria-label="Closed panels" className="flex shrink-0 gap-0.5">
        {closed.map((id) => {
          const Icon = icons[id];
          const { name } = panels.find((p) => p.id === id)!;
          return (
            <Hint key={id} label={`Open ${name}`}>
              <button type="button" aria-label={`Open ${name}`} onClick={() => open(id)} className="flex h-8 items-center gap-2 rounded-(--pill) px-2.5 text-[13px] text-muted-foreground transition-colors duration-100 hover:bg-accent hover:text-foreground">
                <Icon className="size-[15px]" /> <span className="@max-[720px]:hidden">{name}</span>
              </button>
            </Hint>
          );
        })}
      </span>
      <Arrangements />
    </header>
  );
}

function Arrangements() {
  const { wide, before } = layout.use((l) => l);
  const closed = useClosed();
  const scratch = work.use((w) => !!w.scratch);
  const lesson = work.use((w) => !!w.lessonId);
  return (
    <DropdownMenu>
      <Hint label="Panels">
        <DropdownMenuTrigger asChild>
          <Button variant="ghost" size="icon-pill" aria-label="Panels" className="text-muted-foreground">
            <LayoutPanelLeft />
          </Button>
        </DropdownMenuTrigger>
      </Hint>
      <DropdownMenuContent align="end" className="w-60" onCloseAutoFocus={onCloseAutoFocus}>
        <DropdownMenuLabel>Open</DropdownMenuLabel>
        {panels
          .filter(({ id }) => (id !== "lesson" || lesson) && (id !== "checks" || !scratch))
          .map(({ id, name }) => (
            <DropdownMenuCheckboxItem key={id} checked={!closed.includes(id)} onCheckedChange={(on) => (on ? open(id) : close(id))} onSelect={(e) => e.preventDefault()}>
              {name}
            </DropdownMenuCheckboxItem>
          ))}
        <DropdownMenuSeparator />
        <DropdownMenuLabel>Arrangement</DropdownMenuLabel>
        <DropdownMenuRadioGroup value={nameOf(wide)?.id ?? ""} onValueChange={(id) => arrange(named.find((n) => n.id === id)!.tree)}>
          {named.map(({ id, name }) => (
            <DropdownMenuRadioItem key={id} value={id}>
              {name}
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem disabled={!before} onSelect={undo}>
          <Undo2 /> Undo the last move
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={() => setTimeout(() => app.set({ settingsPart: "panels" }))}>
          <SlidersHorizontal /> Place of each panel…
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function SidebarButton() {
  return (
    <Hint label="Show the sidebar" keys={`${ctrl} B`}>
      <Button variant="ghost" size="icon-pill" aria-label="Show the sidebar" className="text-muted-foreground" onClick={() => toggleSidebar(true)}>
        <PanelLeft />
      </Button>
    </Hint>
  );
}

function LanguageSwitch() {
  const lessonId = work.use((w) => w.lessonId);
  const language = work.use((w) => w.language);
  const lesson = app.use((a) => findLesson(a.stages, lessonId));
  if (!lesson) return null;
  const only = lesson.lesson.languages.length === 1;
  return (
    <div role="group" aria-label="Language" className="flex items-center gap-1">
      {languages.map((l) => {
        const offered = lesson.lesson.languages.includes(l);
        const button = (
          <button
            key={l}
            type="button"
            aria-pressed={l === language}
            aria-disabled={!offered}
            onClick={() => offered && l !== language && chooseLanguage(l)}
            className={cn(
              "flex h-8 items-center gap-1.5 rounded-(--pill) px-3 text-sm text-muted-foreground transition-colors duration-100",
              offered ? "hover:text-foreground" : "cursor-default line-through",
              l === language && "chosen text-foreground",
            )}
          >
            {/* A ring is not done yet, and full is done. */}
            <i className={cn("size-2 rounded-full border-[1.5px]", l === "c" ? "border-c" : "border-cpp", lesson.ticks[l].done && (l === "c" ? "bg-c" : "bg-cpp"))} />
            {languageNames[l]}
          </button>
        );
        return offered ? (
          button
        ) : (
          <Hint key={l} label={`This lesson is only in ${languageNames[lesson.lesson.languages[0]!]}`}>
            {button}
          </Hint>
        );
      })}
      {only && <span className="sr-only">Only in {languageNames[language]}</span>}
    </div>
  );
}
