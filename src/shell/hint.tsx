import type { ReactNode } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

/** The name of a control that shows only an icon, and its key. */
export function Hint({ label, keys, side, children }: { label: ReactNode; keys?: string; side?: "bottom" | "right"; children: ReactNode }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>{children}</TooltipTrigger>
      <TooltipContent side={side}>
        {label}
        {keys && <kbd className="font-sans opacity-60">{keys}</kbd>}
      </TooltipContent>
    </Tooltip>
  );
}
