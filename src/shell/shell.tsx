import { cn } from "cn";
import { useEffect } from "react";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { watchAgain } from "../again/state";
import { call, hush, watchCall } from "../call/call";
import { chats, newThread, stop, watchOpen, watchThreads } from "../chat/threads";
import { picker, think } from "../chat/tutors";
import { checkWork, runWork, watchWork, work } from "../editor/work";
import { app, startApp } from "../lib/app";
import { ThemeEditor } from "../theme/editor";
import { startThemes, themes } from "../theme/theme";
import { Find } from "../find/find";
import { Settings } from "../settings/settings";
import { UpdateReady, watchUpdates } from "../settings/updates";
import { watchTime } from "../stats/clock";
import { watchSystem } from "../system/system";
import { Bar, SidebarButton } from "./bar";
import { Dock } from "./dock";
import { watchFocus } from "./focus";
import { show } from "./layout";
import { Split } from "./split";
import { Mark, Sidebar } from "./sidebar";
import { toggleSidebar, useSidebar, watchRoom } from "./room";

export function start() {
  startThemes();
  startApp();
  watchThreads();
  watchOpen();
  watchCall();
  watchWork();
  watchRoom();
  watchUpdates();
  watchFocus();
  watchTime();
  watchAgain();
  watchSystem();
}

/** Where the keys go in each part of the window. */
const parts: Record<string, string> = { sidebar: "button", lesson: "[role=region]", code: ".monaco-editor textarea, .monaco-editor .native-edit-context", terminal: "textarea", checks: "button", chat: "#message" };

/** The parts of the window in order, for somebody who does not want to press Tab through all of them. */
function nextPart(back: boolean) {
  const all = [...document.querySelectorAll<HTMLElement>("[data-part]")].filter((part) => part.offsetParent);
  const here = all.findIndex((part) => part.contains(document.activeElement));
  const part = all.at((here + (back ? -1 : 1) + (back && here < 0 ? 1 : 0)) % all.length);
  part?.querySelector<HTMLElement>(parts[part.dataset.part!]!)?.focus();
}

function keys(e: KeyboardEvent) {
  const ctrl = e.ctrlKey || e.metaKey;
  if (e.defaultPrevented || document.querySelector("[role=alertdialog]")) return;
  if (ctrl && !e.shiftKey && e.key === ",") app.set({ settingsPart: "tutor", finding: false });
  else if (ctrl && e.key.toLowerCase() === "k") app.set({ finding: true });
  // The rest is for the page, which nobody sees behind a dialog.
  else if (document.querySelector("[role=dialog]:not([aria-modal=false])")) return;
  else if (ctrl && e.key === "Enter") {
    if (e.shiftKey) void checkWork();
    else runWork();
  } else if (ctrl && e.key.toLowerCase() === "b") toggleSidebar();
  else if (ctrl && e.key.toLowerCase() === "n") newThread();
  else if (ctrl && e.shiftKey && /^[me]$/i.test(e.key)) {
    show("chat"); // it can be a tab behind the code
    picker.set({ open: true, effort: e.key.toLowerCase() === "e" });
  } else if (ctrl && e.shiftKey && (e.code === "Comma" || e.code === "Period")) think(e.code === "Period" ? 1 : -1);
  else if (e.key === "F6") nextPart(e.shiftKey);
  else if (ctrl && e.key === "/") document.getElementById("message")?.focus();
  else if (e.key === "Escape" && !document.querySelector("[role=dialog],[role=alertdialog],[role=menu],[data-drag-preview]")) {
    if (call.get().now.state === "speaking") hush();
    else if (chats.get().answering[chats.get().current]) stop(chats.get().current);
    else return;
  } else return;
  e.preventDefault();
}

export function Shell() {
  const sidebar = useSidebar();
  const trying = themes.use((t) => !!t.trying);
  const { narrow, theme, view } = app.use((a) => a);
  const working = work.use((w) => !!w.lessonId || !!w.scratch) && view === "chat";
  useEffect(() => {
    addEventListener("keydown", keys);
    return () => removeEventListener("keydown", keys);
  }, []);
  return (
    <TooltipProvider delayDuration={400}>
      {/* The page goes on beside the editor of a theme, and nothing of it is covered. */}
      <div className={cn("flex h-full", trying && "pr-[392px]")}>
        {sidebar && narrow && (
          <div className="fixed inset-0 z-40 flex">
            <div className="z-10 w-[252px] border-r shadow-xl">
              <Sidebar />
            </div>
            <button type="button" aria-label="Close the sidebar" onClick={() => toggleSidebar(false)} className="absolute inset-0 cursor-default bg-black/25" />
          </div>
        )}
        <Split side={sidebar && !narrow && <Sidebar />}>
          <div className="relative flex h-full flex-col">
            {working && <Bar />}
            {!working && (!sidebar || narrow) && (
              <span className="absolute top-3 left-3 z-20 flex items-center gap-2">
                <SidebarButton />
                <Mark className="size-6" />
                <UpdateReady short />
              </span>
            )}
            <div className="min-h-0 flex-1">
              <Dock />
            </div>
          </div>
        </Split>
      </div>
      <Settings />
      <ThemeEditor />
      <Find />
      <Toaster theme={theme} position="top-center" />
    </TooltipProvider>
  );
}
