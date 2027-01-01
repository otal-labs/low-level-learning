import { cn } from "cn";
import { ArrowRight, Check, ChevronRight, X } from "lucide-react";
import { Fragment, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { goToLesson } from "../chat/threads";
import { app, findLesson, languageNames } from "../lib/app";
import { Keep, keptIn, useKept } from "../lib/kept";
import { whatNext } from "../lib/next";
import type { CheckReport, CheckResult, Diagnostic, Language, OpenLesson } from "../mygo";
import { goToSection, quiz } from "../lesson/place";
import { Line } from "../lesson/quiz";
import { differences, headline, matter, linesOf, type Piece, type Row, rows } from "./outputs";
import { Messages } from "./status";
import { NoProgram, Verdict } from "./verdict";
import { Programs, useNoPrograms } from "../system/system";
import { chosen, openLesson, placeOf, work } from "./work";

export function Checks({ open }: { open: OpenLesson }) {
  const { checking, report, checkError, file } = work.use((w) => w);
  const none = useNoPrograms();
  const go = (d: { file: string; line: number; column: number }) => work.set({ file: d.file || file, goTo: { file: d.file || file, line: d.line, column: d.column } });
  if (checking)
    return (
      <p role="status" className="px-5 py-3 text-[13px] text-muted-foreground">
        Checking…
      </p>
    );
  if (none && (checkError || !report)) return <Programs className="px-5 py-3" />;
  if (checkError)
    return (
      <p role="alert" className="px-5 py-3 text-[13px] text-destructive select-text">
        {checkError}
      </p>
    );
  if (!report) return <p className="px-5 py-3 text-[13px] text-muted-foreground">Check runs your program and compares what it prints with the task.</p>;
  if (!report.built)
    return (
      <NoProgram plain={report.plain} at={report.at} list={report.diagnostics} log={report.log} then="There is no program yet, so there is nothing to check." onPick={go} />
    );
  // The compiler's messages come before those of a crash.
  const crash = report.diagnostics.findIndex((d) => d.severity === "error");
  const compiler = report.diagnostics.slice(0, crash < 0 ? undefined : crash);
  // What the crash is put down to is said above already.
  const said = report.results.some((r) => r.at.severity === "warning");
  const warned = compiler.some((d) => d.severity === "warning") && <Warned plain={said ? "" : report.plain} said={said} list={compiler} onPick={go} passed={report.passed} />;
  return (
    <Keep of={report}>
      {report.passed ? (
        <Passed open={open} results={report.results}>{warned}</Passed>
      ) : (
        <Results report={report} all={open.exercise.checks.length} onPick={go}>
          {warned}
        </Results>
      )}
    </Keep>
  );
}

/** Said beside the tab, where it takes no height from the result while somebody writes. */
export function Older() {
  const { checking, report, files, checked } = work.use((w) => w);
  return report && !checking && checked && Object.keys({ ...files, ...checked }).some((f) => files[f] !== checked[f]) ? <span role="status" className="truncate pr-2 text-[13px] text-muted-foreground">Before your last change</span> : null;
}

/** A warning is often the reason why a check fails, and stands above them then. */
function Warned({ plain, said, list, onPick, passed }: { plain: string; said: boolean; list: Diagnostic[]; onPick: (d: Diagnostic) => void; passed: boolean }) {
  return (
    <section aria-label="Warnings of the compiler" className={passed ? "mt-6" : "mb-3"}>
      <p className="text-[13px] text-muted-foreground">{passed ? "It works, and the compiler still warns" : said ? "What the compiler had warned about" : "The compiler warns, and that may be the reason"}</p>
      {plain && (
        <p className={cn("mt-1 leading-relaxed select-text", passed ? "text-sm" : "text-[15px] font-[520]")}>
          <Line html={plain} />
        </p>
      )}
      <Messages list={list} onPick={onPick} className="mt-1.5" />
    </section>
  );
}

/** One story: quietly which check it is, what is wrong in a sentence, the two outputs that show it, and how the others did. */
function Results({ report, all, onPick, children }: { report: CheckReport; all: number; onPick: (d: Diagnostic) => void; children: ReactNode }) {
  const at = report.results.findIndex((r) => !r.passed);
  const first = report.results[at]!;
  const rest = report.results.filter((r) => r !== first);
  const left = all - report.results.length;
  return (
    <div role="status" className="px-5 pt-3 pb-4 [@container_(max-height:150px)]:pt-2">
      {all > 1 && (
        <p className="mb-0.5 text-[13px] leading-5 text-muted-foreground [@container_(max-height:150px)]:hidden">
          Check {at + 1} of {all}, <Line html={first.check.name} />
        </p>
      )}
      <Evidence result={first} onPick={onPick} />
      {left > 0 && <p className="mt-3 text-[13px] leading-snug text-muted-foreground">It was stopped, so {left === 1 ? "the check after it" : `the ${left} checks after it`} did not run.</p>}
      {children && <div className="mt-4">{children}</div>}
      {rest.length > 0 && (
        <ul className="mt-3 border-t pt-2">
          {rest.map((r, i) => (
            <Result key={i} name={`${i}`} result={r} onPick={onPick} />
          ))}
        </ul>
      )}
    </div>
  );
}

/** One of the other checks, which opens. */
function Result({ result, name, onPick }: { result: CheckResult; name: string; onPick?: (d: Diagnostic) => void }) {
  const [open, setOpen] = useKept(name, () => false);
  return (
    <li>
      <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="-mx-2 flex w-[calc(100%+16px)] items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm transition-colors duration-100 hover:bg-accent">
        {result.passed ? <Check aria-label="Passed" className="-ml-0.5 size-4 text-good" /> : <X aria-label="Failed" className="-ml-0.5 size-4 text-destructive" />}
        <Line html={result.check.name} className="flex-1" />
        <ChevronRight className={cn("-mr-0.5 size-3.5 text-muted-foreground transition-transform duration-150", open && "rotate-90")} />
      </button>
      {open && (
        <div className="pt-1 pb-3">
          <Evidence result={result} onPick={onPick} />
        </div>
      )}
    </li>
  );
}

function Evidence({ result, onPick }: { result: CheckResult; onPick?: (d: Diagnostic) => void }) {
  const { check, passed, outcome } = result;
  const crash = result.report ?? [];
  const said = headline(result.plain, check.stdout, outcome.stdout);
  const typed = check.stdin || (check.args ?? []).join(" ");
  const short = typed.trimEnd().split("\n");
  const shows = (
    <>
      {crash.length > 0 && <Messages list={crash} onPick={onPick} className="mb-2.5" />}
      <Compare expected={check.stdout} actual={outcome.stdout} passed={passed} line={Number(/^Line (\d+)/.exec(said)?.[1]) || undefined} />
      {typed && (
        <p className="mt-2.5 text-[13px] leading-snug text-muted-foreground">
          {check.stdin ? "Typed in: " : "Started with: "}
          {short.length <= 6 && typed.length < 120 ? (
            short.map((line, i) => <span key={i}>{i > 0 && " ⏎ "}<code className="code text-foreground">{line}</code></span>)
          ) : (
            <span className="code mt-1 block max-h-28 overflow-auto whitespace-pre text-foreground">{typed}</span>
          )}
        </p>
      )}
      {outcome.stderr && <Stderr text={outcome.stderr} folded={crash.length > 0} />}
    </>
  );
  if (passed) return shows;
  return (
    <Verdict html={said || "This check fails."} at={result.at} onPick={onPick} topic={matter(said)} question={`The check “${words(check.name)}” fails.${said ? ` It says: ${words(said)}` : ""} What should I look at?`}>
      {shows}
    </Verdict>
  );
}

/** What a program printed as an error. The report of a sanitizer is long, and its lines that matter stand above. */
function Stderr({ text, folded }: { text: string; folded: boolean }) {
  const all = <pre className="code mt-2.5 rounded-lg bg-background p-3 whitespace-pre-wrap text-muted-foreground">{text}</pre>;
  if (!folded) return all;
  return (
    <details className="group/whole mt-2.5">
      <summary className="flex w-fit list-none items-center gap-1.5 rounded-md text-[13px] text-muted-foreground hover:text-foreground">
        The whole report <ChevronRight className="size-3.5 transition-transform duration-150 group-open/whole:rotate-90" />
      </summary>
      {all}
    </details>
  );
}

/** A line of HTML as it reads. */
const words = (html: string) => new DOMParser().parseFromString(html, "text/html").body.textContent ?? "";
/** Both outputs beside each other, line across from line, also where one of them wraps. In a line that differs the words are marked, a space among
 * them is a dot, and a space that is missing in the learner's own is an empty cell of its width. What is expected never has anything that is not to be
 * printed. The line that the headline is about is tinted more than the others. */
function Compare({ expected, actual, passed, line }: { expected: string; actual: string; passed: boolean; line?: number }) {
  const [want, got] = [linesOf(expected), linesOf(actual)];
  const empty = (lines: string[]) => lines.length === 1 && !lines[0];
  const plain = passed || empty(got) || empty(want);
  const all = plain ? Array.from({ length: Math.max(want.length, got.length) }, (_, i): Row => ({ want: want[i], got: got[i], line: i + 1 })) : rows(want, got);
  const looks = [
    { piece: "bg-good/30", faint: "bg-good/16" },
    { piece: "bg-destructive/28", faint: "bg-destructive/16" },
  ] as const;
  const tint = (row: Row, side: 0 | 1) => (!plain && row.want !== row.got && (side || row.want !== undefined) ? { backgroundImage: `linear-gradient(color-mix(in srgb, var(--${side ? "destructive" : "good"}) ${line === undefined || row.line === line ? 13 : 5}%, transparent) 0 0)` } : undefined);
  const cell = (row: Row, side: 0 | 1, pieces: [Piece[], Piece[]] | null, i: number, room = "") => {
    const text = side ? row.got : row.want;
    const named = line === undefined || row.line === line;
    return (
      <span
        className={cn(
          "block min-w-0 bg-background px-3 break-words whitespace-pre-wrap",
          i >= 0 && "border-x border-border",
          i === 0 && "rounded-t-lg border-t pt-2",
          i === all.length - 1 && "rounded-b-lg border-b pb-2",
          room,
        )}
        style={tint(row, side)}
      >
        {text === undefined ? (
          <span className={cn("block font-sans text-[12px] text-muted-foreground", plain && "invisible")}>{side ? `no line ${row.line}` : "nothing here"}</span>
        ) : plain && !text && i === 0 ? (
          <span className="font-sans text-[13px] text-muted-foreground">{side ? "Nothing was printed" : "Nothing"}</span>
        ) : (
          (pieces?.[side].map((p, k) =>
            p.differs ? (
              <Fragment key={k}>
                {p.text && <mark className={cn("rounded-[2px] text-foreground", named ? looks[side].piece : looks[side].faint)}>{p.text.replaceAll(" ", "·")}</mark>}
                {Array.from({ length: side ? p.lacks : 0 }, (_, n) => (
                  <mark key={n} aria-hidden className={cn("rounded-[2px] select-none", named ? "bg-destructive/40" : "bg-destructive/25")}>{"\u00a0"}</mark>
                ))}
              </Fragment>
            ) : (
              p.text
            ),
          ) ?? (text || "\u00a0"))
        )}
      </span>
    );
  };
  const both = all.map((row) => ({ row, pieces: !plain && row.want !== undefined && row.got !== undefined && row.want !== row.got ? differences(row.want, row.got) : null }));
  // Without two of them to hold against each other, all of one comes before all of the other.
  const order: [(typeof both)[number], 0 | 1][] = plain && !passed ? [...both.filter((b) => b.row.want !== undefined).map((b) => [b, 0] as [typeof b, 0]), ...both.filter((b) => b.row.got !== undefined).map((b) => [b, 1] as [typeof b, 1])] : both.flatMap((b) => (b.row.want === b.row.got ? [[b, 1]] : [[b, 0], [b, 1]]) as [typeof b, 0 | 1][]);
  return (
    <div className="code max-h-80 overflow-y-auto">
      {/* Narrow or low, each line of the learner's own stands below the expected one. */}
      <div className="hidden grid-cols-[auto_1fr] overflow-hidden rounded-lg border bg-background @max-[400px]:grid [@container_(max-height:150px)]:grid">
        {order.map(([{ row, pieces }, side], i) => (
          <Fragment key={i}>
            <span className={cn("pl-3 font-sans text-[12px] text-muted-foreground", i === 0 && "pt-1", i === order.length - 1 && "pb-1")} style={tint(row, side)}>
              {row.want === row.got ? "Both" : side ? "Yours" : "Expected"}
            </span>
            {cell(row, side, pieces, -1, cn(i === 0 && "pt-1", i === order.length - 1 && "pb-1"))}
          </Fragment>
        ))}
      </div>
      <div className="grid grid-cols-2 gap-x-2.5 @max-[400px]:hidden [@container_(max-height:150px)]:hidden">
        <h4 className="mb-1 font-sans text-[13px] text-muted-foreground">Expected</h4>
        <h4 className="mb-1 font-sans text-[13px] text-muted-foreground">Yours</h4>
        {both.map(({ row, pieces }, i) => (
          <Fragment key={i}>
            {cell(row, 0, pieces, i)}
            {cell(row, 1, pieces, i)}
          </Fragment>
        ))}
      </div>
    </div>
  );
}

/** The lesson's two halves as they stand on Home. The one that was just earned fills up, and its tick is drawn. */
function Earned({ lesson, language, both }: { lesson: OpenLesson["lesson"]; language: Language; both: boolean }) {
  return (
    <span aria-hidden className={cn("flex w-[104px] shrink-0 flex-col gap-0.5 text-[17px] font-semibold", "[--half:58px] [@container_(max-width:420px)]:w-[72px] [@container_(max-width:420px)]:text-sm [@container_(max-width:420px)]:[--half:41px] [@container_(max-height:150px)]:w-[72px] [@container_(max-height:150px)]:text-sm [@container_(max-height:150px)]:[--half:35px]", "[@container_(max-width:420px)_and_(max-height:150px)]:w-14 [@container_(max-width:420px)_and_(max-height:150px)]:text-[12px] [@container_(max-width:420px)_and_(max-height:150px)]:[--half:20px]")}>
      {lesson.languages.map((l, i, all) => {
        const now = l === language;
        return (
          <span key={l} className={cn("relative grid h-(--half) place-items-center overflow-hidden rounded-[calc(5px*var(--corner))]", l === "c" ? "bg-c/12" : "bg-cpp/12", i === 0 && "rounded-t-[min(calc(22px*var(--corner)),calc(var(--half)*0.45))]", i === all.length - 1 && "rounded-b-[min(calc(22px*var(--corner)),calc(var(--half)*0.45))]", all.length === 1 && "h-[calc(var(--half)*2+2px)]")}>
            {(now || both) && <i className={cn("absolute inset-0", l === "c" ? "bg-c" : "bg-cpp", now && "fill")} />}
            <span className={cn("relative flex items-center gap-1.5", now || both ? "text-white dark:text-background" : "text-muted-foreground")}>
              {(now || both) && (
                <svg viewBox="0 0 16 16" className="size-[1em] fill-none stroke-current stroke-[2.6]" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M2.5 8.5 6.2 12.2 13.5 4" pathLength={1} className={cn(now && "draw")} />
                </svg>
              )}
              {languageNames[l]}
            </span>
          </span>
        );
      })}
    </span>
  );
}

/** The moment a version is done. */
function Passed({ open, results, children }: { open: OpenLesson; results: CheckResult[]; children: ReactNode }) {
  const stages = app.use((a) => a.stages);
  const { lesson, language } = open;
  const other = lesson.languages.find((l) => l !== language);
  const otherDone = other && findLesson(stages, lesson.id)?.ticks[other].done;
  const next = whatNext(stages, other ? language : chosen(), lesson.id);
  const nextIsOther = next?.progress.lesson.id === lesson.id;
  const asked = open.quiz.some((q, i) => !(keptIn(placeOf(open), `quiz ${i}`) as number[] | undefined)?.includes(q.answer));
  const toQuiz = () => goToSection(lesson.id, quiz);
  const toOther = () => {
    void openLesson(lesson.id, other);
  };
  const ways = [
    asked && { name: "Take the short quiz", go: toQuiz },
    other && !otherDone && !nextIsOther && { name: `Do it in ${languageNames[other]}`, go: toOther },
  ].filter((way) => !!way);
  const [listed, setListed] = useKept("what was checked", () => false);
  return (
    <div role="status" className="px-5 py-5 [@container_(max-height:150px)]:py-2.5">
      <div className="grid grid-cols-[auto_1fr] gap-x-5 [@container_(max-width:420px)]:gap-x-4">
        <div className="row-span-2 [@container_(max-width:420px)]:row-span-1">
          <Earned lesson={lesson} language={language} both={!!otherDone} />
        </div>
        <div className="min-w-0 [@container_(max-width:420px)]:self-center">
          <p className="earned text-[28px] leading-9 font-[640] tracking-[-0.022em] [@container_(max-width:420px)]:text-[24px] [@container_(max-width:420px)]:leading-8 [@container_(max-height:150px)]:text-[18px]! [@container_(max-height:150px)]:leading-6!">That is right</p>
          {/* Where there is no room for the sentence the mark says it. */}
          <p className="earned max-w-[46ch] text-[15px] leading-relaxed [--after:60ms] text-pretty [@container_(max-width:420px)]:text-sm [@container_(max-width:420px)]:leading-5 [@container_(max-height:150px)]:text-sm [@container_(max-height:150px)]:leading-5 [@container_(max-width:420px)_and_(max-height:150px)]:sr-only">
            “{lesson.title}” is yours now, in {otherDone ? "C and C++" : languageNames[language]}.
          </p>
        </div>
        <div className="earned mt-3.5 flex flex-wrap items-center gap-x-5 gap-y-2 [--after:120ms] [@container_(max-width:420px)]:col-span-2 [@container_(max-height:150px)]:mt-2 [@container_(max-height:150px)]:gap-y-1.5">
          {next && (
            <Button size="pill-sm" onClick={() => (nextIsOther ? toOther() : void goToLesson(next.progress.lesson.id, next.language))}>
              {nextIsOther ? `Next: the same in ${languageNames[next.language]}` : `Next: ${next.progress.lesson.title}${next.language !== language ? ` in ${languageNames[next.language]}` : ""}`}
              <ArrowRight data-icon="inline-end" />
            </Button>
          )}
          {/* In a narrow panel the two quiet ways share a row. */}
          <i className="hidden basis-full [@container_(max-width:560px)]:block" />
          {ways.map(({ name, go }) => (
            <button key={name} type="button" onClick={go} className="rounded-md text-[13px] underline decoration-ring/60 underline-offset-4 hover:decoration-foreground">
              {name}
            </button>
          ))}
          <button type="button" aria-expanded={listed} onClick={() => setListed(!listed)} className="flex items-center gap-1.5 rounded-md text-[13px] leading-5 text-muted-foreground hover:text-foreground">
            What was checked <ChevronRight className={cn("size-3.5 transition-transform duration-150", listed && "rotate-90")} />
          </button>
        </div>
      </div>
      {listed && (
        <ul className="arrive mt-4 border-t pt-2">
          {results.map((r, i) => (
            <Result key={i} name={`${i}`} result={r} />
          ))}
        </ul>
      )}
      {children}
    </div>
  );
}
