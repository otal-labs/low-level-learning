import { app, complain } from "../lib/app";
import { remember, remembered, store } from "../lib/store";
import { type Palette, Themes } from "../mygo";
import { codeKinds, variables } from "./colours";
import { finished } from "./finished";

/** The learner's own themes, the one that is being changed, which the page shows at once, and the one picked last: with a theme for the day and
 * one for the night it need not be the one in use. */
export const themes = store<{ own: Palette[] | null; trying: Palette | null; picked: string }>({ own: null, trying: null, picked: "" });

export async function loadThemes() {
  try {
    themes.set({ own: (await Themes.list()) ?? [] });
  } catch (err) {
    themes.set({ own: themes.get().own ?? [] });
    complain(err);
  }
}

const night = matchMedia("(prefers-color-scheme: dark)");

/** The theme for a part of the day. One that was deleted makes room for the first. */
export function themeFor(dark: boolean): Palette {
  const { day, night } = app.get().settings ?? {};
  const wanted = [...finished, ...(themes.get().own ?? [])].find((p) => p.dark === dark && p.id === (dark ? night : day));
  return wanted ?? finished.find((p) => p.dark === dark)!;
}

const style = (p: Palette) =>
  Object.entries(variables(p))
    .map(([name, value]) => `--${name}:${value}`)
    .join(";");

let shown = "";

/** Paints the page with the theme in use, and keeps it for the first paint of the next start, which index.html does. */
function paint() {
  const { settings } = app.get();
  const { own, trying } = themes.get();
  if (!settings || !own) return;
  const chosen = settings.theme;
  const now = trying ?? themeFor(chosen === "system" ? night.matches : chosen === "dark");
  const look = style(now);
  if (!trying) {
    remember("theme", chosen);
    remember("light", style(themeFor(false)));
    remember("dark", style(themeFor(true)));
  }
  if (look === shown) return;
  shown = look;
  document.documentElement.dataset.theme = now.dark ? "dark" : "light";
  document.documentElement.style.cssText = look;
  // The editor and the terminal take their colours from the page when this changes.
  app.set({ theme: now.dark ? "dark" : "light", look });
}

export function startThemes() {
  void loadThemes();
  app.on(paint);
  themes.on(paint);
  night.addEventListener("change", paint);
}

/** A variable of the page, such as "code-keyword". */
export const value = (name: string) => getComputedStyle(document.documentElement).getPropertyValue(`--${name}`).trim();

/** The colours of code by kind. */
export const codeColours = () => Object.fromEntries(["text", ...codeKinds].map((kind) => [kind, value(`code-${kind}`)]));
