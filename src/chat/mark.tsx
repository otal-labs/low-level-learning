import { Cpu, KeyRound, SquareTerminal } from "lucide-react";
import { cn } from "cn";
import type { ProviderID } from "../mygo";

const marks = { local: Cpu, claude: SquareTerminal, anthropic: KeyRound };

/** How a tutor runs: on this computer, as a program, or with a key. The makers' logos are theirs, so none is here. Its name always stands beside it or is its label. */
export const TutorMark = ({ id, className }: { id: ProviderID; className?: string }) => {
  const Icon = marks[id];
  return <Icon aria-hidden className={cn("shrink-0", className)} />;
};
