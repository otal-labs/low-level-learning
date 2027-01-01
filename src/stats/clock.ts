import { call } from "../call/call";
import { work } from "../editor/work";
import { app } from "../lib/app";
import { Stats } from "../mygo";

/** How often it looks, and how long somebody reads without touching anything. */
const every = 15;
const still = 120;

/** Counts the time at the open lesson, while the window has the focus and something happens in it. */
export function watchTime() {
  let last = Date.now();
  const here = () => void (last = Date.now());
  for (const sign of ["pointermove", "pointerdown", "keydown", "wheel"]) addEventListener(sign, here, { passive: true, capture: true });
  setInterval(() => {
    const { lessonId, language, open } = work.get();
    if (!open || app.get().view !== "chat" || !document.hasFocus()) return;
    if (Date.now() - last > still * 1000 && call.get().now.state === "off") return;
    Stats.spent(lessonId, language, every).catch(() => {}); // nobody did anything that failed
  }, every * 1000);
}
