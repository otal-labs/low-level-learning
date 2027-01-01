import { cn } from "cn";
import { Check, MessageCircle, Search } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { goToLesson, openThread } from "../chat/threads";
import { chosen } from "../editor/work";
import { Line } from "../lesson/quiz";
import { goToSection } from "../lesson/place";
import { app, findLesson, leaveSidebar } from "../lib/app";
import { words } from "../lib/store";
import { Find as Service, type Hit } from "../mygo";
import { Cell } from "../progress/cells";

/** Finds lessons, their sections and conversations by the words that are in them. */
export function Find() {
  const shown = app.use((a) => a.finding);
  return (
    <Dialog open={shown} onOpenChange={(finding) => app.set({ finding })}>
      <DialogContent showCloseButton={false} className="top-[14vh] max-w-[620px] translate-y-0 gap-0 overflow-hidden rounded-3xl p-0 sm:max-w-[620px]">
        <DialogTitle className="sr-only">Find anything</DialogTitle>
        <DialogDescription className="sr-only">Type words. The arrow keys choose a place, and Enter goes there.</DialogDescription>
        <Body />
      </DialogContent>
    </Dialog>
  );
}

function Body() {
  const stages = app.use((a) => a.stages);
  // A lesson that is only in the other language is open now and then, and changes nothing about what they learn.
  const language = chosen();
  const [query, setQuery] = useState("");
  const [hits, setHits] = useState<Hit[]>([]);
  const [asked, setAsked] = useState("");
  const [error, setError] = useState("");
  const [at, setAt] = useState(0);
  const list = useRef<HTMLUListElement>(null);
  // Enter was pressed before the answer to what is written was there, and goes to the first place once it is.
  const early = useRef(false);

  useEffect(() => {
    let gone = false;
    early.current = false;
    Service.search(query, language).then(
      (found) => {
        if (gone) return;
        setHits(found ?? []);
        setAsked(query.trim());
        setError("");
        setAt(0);
        if (early.current) go(found?.[0]);
      },
      (err) => !gone && setError(words(err)),
    );
    return () => void (gone = true);
  }, [query, language]);
  useEffect(() => void list.current?.children[at]?.scrollIntoView({ block: "nearest" }), [at]);

  const go = (hit: Hit | undefined) => {
    if (!hit) return;
    app.set({ finding: false, settingsPart: null });
    leaveSidebar();
    if (hit.threadId) return void openThread(hit.threadId);
    void goToLesson(hit.lessonId, hit.language);
    goToSection(hit.lessonId, hit.section, hit.language);
  };

  return (
    <>
      <label className="flex h-[60px] items-center gap-3 px-6">
        <Search className="size-[18px] shrink-0 text-muted-foreground" />
        <input
          autoFocus
          value={query}
          role="combobox"
          aria-label="Find anything"
          aria-expanded={hits.length > 0}
          aria-controls="found"
          aria-activedescendant={hits.length ? `found ${at}` : undefined}
          placeholder="A word, a lesson, something you talked about"
          spellCheck={false}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
            if (step && hits.length) setAt((at + step + hits.length) % hits.length);
            else if (e.key === "Enter") asked === query.trim() ? go(hits[at]) : (early.current = true);
            else return;
            e.preventDefault();
          }}
          className="h-full min-w-0 flex-1 bg-transparent text-[17px] outline-none placeholder:text-muted-foreground"
        />
      </label>
      {error ? (
        <p role="alert" className="border-t px-6 py-5 text-sm text-destructive">{error}</p>
      ) : hits.length > 0 ? (
        <ul ref={list} id="found" role="listbox" aria-label="Places" className="fade-y max-h-[58vh] overflow-y-auto overscroll-contain border-t p-2">
          {hits.map((hit, i) => {
            const lesson = findLesson(stages, hit.lessonId);
            return (
              <li key={`${hit.threadId} ${hit.lessonId} ${hit.section}`} id={`found ${i}`} role="option" aria-selected={i === at} onPointerMove={() => at !== i && setAt(i)} onClick={() => go(hit)} className={cn("flex cursor-pointer items-start gap-3.5 rounded-2xl px-4 py-2.5", i === at && "chosen")}>
                <span className="flex h-5 w-4 shrink-0 items-center justify-center">{hit.threadId ? <MessageCircle className="size-4 text-muted-foreground" /> : lesson && <Cell progress={lesson} />}</span>
                <span className="min-w-0 flex-1">
                  <span className="flex items-baseline gap-4">
                    <span className="min-w-0 flex-1 truncate text-[15px] leading-5 font-[560]">
                      {hit.section || hit.title}
                    </span>
                    <span className="max-w-[45%] shrink-0 truncate text-[13px] text-muted-foreground">{hit.section ? hit.title : hit.stage}</span>
                    {lesson?.done && <Check role="img" aria-label="Done" strokeWidth={2.5} className="size-3.5 shrink-0 self-center text-good" />}
                  </span>
                  {hit.text && <span className="found mt-0.5 block truncate text-[13px] leading-5 text-muted-foreground"><Line html={hit.text} /></span>}
                </span>
              </li>
            );
          })}
        </ul>
      ) : (
        <p role="status" className="border-t px-6 py-5 text-sm leading-relaxed text-muted-foreground">
          {asked ? `No lesson and no conversation has “${asked}” in it.` : "Try pointer, malloc, off by one."}
        </p>
      )}
    </>
  );
}
