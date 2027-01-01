import { cn } from "cn";
import { type CSSProperties, useState } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import type { Language } from "../mygo";
import { Hint } from "../shell/hint";

const encoder = new TextEncoder();
const hex = (letter: string) => [...encoder.encode(letter)].map((b) => b.toString(16).padStart(2, "0")).join(" ");

/** The title of a lesson in its two forms: as it is read, and below each letter the byte that stands for it in memory, with the zero at
 * the end. */
export function Title({ text, language }: { text: string; language: Language }) {
  const words = text.split(" ");
  const byte = cn("block text-[11px] leading-4 font-normal tracking-normal", language === "c" ? "text-c" : "text-cpp");
  const letter = (key: number, shown: string, value: string) => (
    <span key={key} className="block min-w-[17px] px-px text-center @max-[420px]:min-w-[16.5px] @max-[400px]:min-w-0 @max-[400px]:px-0">
      <span className="block">{shown}</span>
      <span className={cn(byte, "border-t pt-0.5 @max-[400px]:hidden", language === "c" ? "border-c/45" : "border-cpp/45")}>{value}</span>
    </span>
  );
  return (
    <h1 aria-label={text} className="font-mono text-[27px] leading-9 font-[680] @max-[420px]:text-[23px] @max-[420px]:leading-8 @max-[400px]:text-[21px] @max-[400px]:leading-7 tracking-[-0.01em]">
      <Hint side="bottom" label="The numbers are the title as the computer keeps it: one for each letter, and a 00 at the end">
      <span aria-hidden className="flex w-fit flex-wrap gap-y-2 @max-[400px]:gap-y-0">
        {words.map((word, w) => (
          <span key={w} className="flex">
            {[...word].map((l, i) => letter(i, l, hex(l)))}
            {w < words.length - 1 ? letter(-1, "\u00a0", "20") : letter(-1, "\u00a0", "00")}
          </span>
        ))}
      </span>
      </Hint>
    </h1>
  );
}

/** The same bytes as the foot of a card. Memory goes on after a short title. */
export function TitleBytes({ text, language }: { text: string; language: Language }) {
  const bytes = [...encoder.encode(text), 0];
  // What it says stands beside the card where there is room, and over the strip otherwise: never on something to press.
  const [beside, setBeside] = useState(true);
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <div
          aria-hidden
          onPointerEnter={(e) => setBeside(innerWidth - e.currentTarget.getBoundingClientRect().right > 240)}
          style={{ "--cell": `min(58px, round(down, 100cqi / ${bytes.length}, 1px))`, "--last": `clamp(0px, 100cqi - ${bytes.length * 58}px, 1px)` } as CSSProperties}
          className={cn("flex border-t font-mono [container-type:inline-size]", language === "c" ? "border-c/25 bg-c/8 text-[color-mix(in_srgb,var(--c)_62%,var(--foreground))]" : "border-cpp/25 bg-cpp/8 text-[color-mix(in_srgb,var(--cpp)_62%,var(--foreground))]")}
        >
          {bytes.map((b, i) => (
            // Where the title fills the strip the card closes the last one.
            <span key={i} className={cn("flex w-(--cell) shrink-0 flex-col items-center border-r py-1.5 last:[border-right-width:var(--last)]", language === "c" ? "border-c/25" : "border-cpp/25")}>
              <span className="h-5 text-[13px] leading-5">{b > 32 && b < 127 ? String.fromCharCode(b) : b ? "" : "\\0"}</span>
              <span className={cn("text-[11px] leading-3.5 text-[color-mix(in_srgb,var(--muted-foreground)_70%,var(--foreground))]", bytes.length > 30 && "text-[10px]")}>{b.toString(16).padStart(2, "0")}</span>
            </span>
          ))}
        </div>
      </TooltipTrigger>
      <TooltipContent side={beside ? "right" : "top"} align={beside ? "center" : "end"} alignOffset={beside ? 0 : 10} sideOffset={beside ? 8 : -38} className={beside ? "max-w-[210px]" : "max-w-none whitespace-nowrap [&>span]:hidden"}>
        How the computer keeps the title: a number for each letter, then 00
      </TooltipContent>
    </Tooltip>
  );
}
