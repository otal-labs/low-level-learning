import type { CSSProperties } from "react";

/** Coloured code line by line. A piece that goes over several lines, such as a long comment, has its colour in each of them. */
export function linesOfHtml(html: string): string[] {
  const open: string[] = [];
  return html
    .replace(/\n$/, "")
    .split("\n")
    .map((line) => {
      const before = open.join("");
      for (const [tag] of line.matchAll(/<\/?span[^>]*>/g)) tag[1] === "/" ? open.pop() : open.push(tag);
      return before + line + "</span>".repeat(open.length);
    });
}

/** A line that wraps goes on a little further in than it begins, as in the editor. */
export function hanging(html: string): CSSProperties {
  const spaces = /^ */.exec(html.replace(/<[^>]*>/g, "").replaceAll("\t", "    "))![0].length;
  // A line that begins far to the right still needs room for what wraps. Not in percent: of a padding and of an indent they mean two widths,
  // and the line would begin somewhere else.
  const inset = `min(${spaces + 4}ch, 35cqi)`;
  return { paddingLeft: inset, textIndent: `calc(-1 * ${inset})` };
}
