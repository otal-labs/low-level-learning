import { cn } from "cn";
import type { ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { chats, send } from "../chat/threads";
import { Line } from "../lesson/quiz";
import type { Diagnostic } from "../mygo";
import { show } from "../shell/layout";
import { OfferLive } from "./offer";
import { Messages } from "./status";

type Pick = (d: Diagnostic) => void;

/** What went wrong, in the one form it has everywhere: a sentence that the app is sure of, where it is, a question for the tutor that is ready to send,
 * and below them what shows it. In a narrow panel what shows it comes first. */
export function Verdict({ html, at, question, topic, onPick, children }: { html: string; at?: Diagnostic | null; question: string; /** What a conversation that begins with it is about. */ topic: string; onPick?: Pick; children: ReactNode }) {
  const busy = chats.use((c) => !!c.answering[c.current]);
  const ask = (
    <Button size="pill-sm" variant="outline" className="shrink-0" disabled={busy} aria-label="Ask the tutor" onClick={() => (show("chat"), void send(question, topic))}>
      Ask<span className="-ml-0.5 @max-[400px]:hidden">the tutor</span>
    </Button>
  );
  const place = (className: string) =>
    at && at.line > 0 && onPick && (
      <button type="button" onClick={() => onPick(at)} className={cn("shrink-0 rounded-md font-mono text-[13px] text-muted-foreground underline decoration-ring/60 underline-offset-4 hover:text-foreground", className)}>
        {at.file}, line {at.line}
      </button>
    );
  return (
    <>
      <div className="mb-2 flex min-h-8 items-center gap-4 @max-[400px]:items-start @max-[400px]:gap-3">
        <p className="min-w-0 flex-1 text-[17px] leading-snug font-[620] tracking-[-0.01em] select-text @max-[400px]:text-[16px]">
          <Line html={html} />
        </p>
        {place("@max-[400px]:hidden")}
        {ask}
      </div>
      {children}
      {place("mt-3 hidden @max-[400px]:block")}
    </>
  );
}

/** A program that could not be made: the same for Run and for Check, but for what could not happen then. */
export function NoProgram({ plain, at, list, log, then, onPick }: { plain: string; at: Diagnostic | null; list: Diagnostic[]; log: string; then: string; onPick: Pick }) {
  const first = plain && at?.line ? at : list.find((d) => d.severity === "error");
  return (
    <div role="status" className="px-5 pt-3 pb-4">
      <Verdict html={plain || "There is no program yet."} at={plain && !at?.line ? null : first} topic="a mistake the compiler found" question={about("My program could not be made", first, log)} onPick={onPick}>
        <Messages list={list} log={log} onPick={onPick} />
        <p className="mt-2 text-[13px] leading-5 text-muted-foreground">{then}</p>
      </Verdict>
      <OfferLive />
    </div>
  );
}

/** A question about one message, or about all that was said when there is none. */
export function about(what: string, d: Diagnostic | undefined, log: string) {
  const message = d ? `${d.line ? `${d.file}:${d.line}:${d.column}: ` : ""}${d.severity}: ${d.message}` : log.trim();
  return `${what}. What does this message tell me?\n\n\`\`\`\n${message}\n\`\`\``;
}
