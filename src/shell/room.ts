import { work } from "../editor/work";
import { app, toggleSidebar as keepSidebar } from "../lib/app";
import { themes } from "../theme/theme";
import { layout, tight } from "./layout";

/** How wide the sidebar is at first. */
export const sidebarWidth = 252;

const shown = () => (app.get().crowded ? app.get().sidebarAnyway : app.get().sidebar);

export const useSidebar = () => app.use((a) => (a.crowded ? a.sidebarAnyway : a.sidebar));

export function toggleSidebar(open = !shown()) {
  if (app.get().crowded) app.set({ sidebarAnyway: open });
  else keepSidebar(open);
}

/** The sidebar makes room for the panels where the window has not enough for all. It comes back by itself, and makes room again the next time. */
export function watchRoom() {
  const look = () => {
    const { crowded, sidebarAnyway, narrow } = app.get();
    const now = !narrow && tight(innerWidth - sidebarWidth - (themes.get().trying ? 392 : 0));
    if (now !== crowded || (!now && sidebarAnyway)) app.set({ crowded: now, sidebarAnyway: now && sidebarAnyway });
  };
  app.on(look);
  work.on(look);
  layout.on(look);
  themes.on(look);
  addEventListener("resize", look);
}
