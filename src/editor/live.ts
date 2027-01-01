import * as monaco from "monaco-editor/editor/editor.api.js";
import { app } from "../lib/app";
import { type Diagnostic, type Draft, Live } from "../mygo";
import { work } from "./work";

// What Go says about the code while it is being written. Without the download nothing here does anything, and what fails is not told:
// the editor is then what it is without it.

/** How long typing has to pause before the code is looked at, and how long before a mistake is shown in or after the line that is being written. */
const pause = 600;
const thought = 2000;

const ready = () => app.get().downloads.some((d) => d.id === "live" && d.ready);

let edit = 0;
let seen: Record<string, string> | null = null;

/** The code as it is now, under the name that the editor's texts have. */
function draft(): Draft | null {
  const { open, files, scratch } = work.get();
  if (!scratch && !open) return null;
  const now = scratch?.files ?? files;
  // It goes on growing after the page was loaded again, and Go has not.
  if (now !== seen) edit = Math.max(edit + 1, Date.now());
  seen = now;
  return {
    name: scratch ? `example ${scratch.id}` : `${open!.lesson.id}.${open!.language}`,
    edit,
    language: scratch?.language ?? open!.language,
    files: now,
    build: scratch ? "" : open!.exercise.build,
  };
}

/** Asks Go about a place, and about nothing when the text is not the one that is worked on. */
async function ask<T>(model: monaco.editor.ITextModel, at: monaco.IPosition, token: monaco.CancellationToken, call: (d: Draft, place: { file: string; line: number; column: number }, signal: AbortSignal) => Promise<T>) {
  const now = draft();
  const file = model.uri.path.slice((now?.name.length ?? 0) + 2);
  if (!now || now.files[file] !== model.getValue()) return null;
  const stop = new AbortController();
  token.onCancellationRequested(() => stop.abort());
  return call(now, { file, line: at.lineNumber, column: at.column }, stop.signal).catch(() => null);
}

const { CompletionItemKind: Kind } = monaco.languages;
/** The protocol's numbers. */
const kinds: Record<number, monaco.languages.CompletionItemKind> = { 2: Kind.Method, 3: Kind.Function, 4: Kind.Constructor, 5: Kind.Field, 6: Kind.Variable, 7: Kind.Class, 8: Kind.Interface, 9: Kind.Module, 10: Kind.Property, 13: Kind.Enum, 20: Kind.EnumMember, 21: Kind.Constant, 22: Kind.Struct, 25: Kind.TypeParameter };

function answer() {
  const languages = ["c", "cpp"];
  monaco.languages.registerHoverProvider(languages, {
    async provideHover(model, at, token) {
      const about = model.getWordAtPosition(at) && (await ask(model, at, token, (d, place, signal) => Live.about.with({ signal })(d, place)));
      if (!about?.code) return null;
      const says = [about.says.replace(/[\\`*_{}[\]()#+\-.!<>|~&]/g, "\\$&"), about.from && `From \`${about.from}\``].filter(Boolean).join("  \n");
      return { contents: [{ value: `\`\`\`${model.getLanguageId()}\n${about.code}\n\`\`\`` }, ...(says ? [{ value: says }] : [])] };
    },
  });
  monaco.languages.registerSignatureHelpProvider(languages, {
    signatureHelpTriggerCharacters: ["(", ","],
    signatureHelpRetriggerCharacters: [")"],
    async provideSignatureHelp(model, at, token) {
      const taking = await ask(model, at, token, (d, place, signal) => Live.takes.with({ signal })(d, place));
      if (!taking?.ways?.length) return null;
      const signatures = taking.ways.map(({ label, parameters }) => ({ label, parameters: (parameters ?? []).map(([from, to]) => ({ label: [from!, to!] as [number, number] })) }));
      return { value: { signatures, activeSignature: taking.way, activeParameter: taking.parameter }, dispose() {} };
    },
  });
  // Without characters that trigger it, and with quickSuggestions off, it comes with Ctrl+Space only.
  monaco.languages.registerCompletionItemProvider(languages, {
    async provideCompletionItems(model, at, _, token) {
      const names = await ask(model, at, token, (d, place, signal) => Live.names.with({ signal })(d, place));
      const word = model.getWordUntilPosition(at);
      const range = new monaco.Range(at.lineNumber, word.startColumn, at.lineNumber, word.endColumn);
      return { suggestions: (names ?? []).map(({ text, kind, is }, i) => ({ label: { label: text, description: is }, kind: kinds[kind] ?? Kind.Text, insertText: text, sortText: String(i).padStart(4, "0"), range })) };
    },
  });
}

type Underline = (model: monaco.editor.ITextModel, messages: Diagnostic[], owner: string) => void;

/** Begins to underline what Run would complain about. */
export function watchLive(underline: Underline) {
  let answers = false;
  let name = "";
  let files: Record<string, string> | null = null;
  let [ran, checked] = [work.get().ran, work.get().checked];
  let marks: Diagnostic[] = [];
  /** Found, and not shown yet because the line is still being written. */
  let waiting: { found: Diagnostic[]; line: number } | null = null;
  let typed = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let stop: AbortController | undefined;

  const modelOf = (file: string) => monaco.editor.getModel(monaco.Uri.from({ scheme: "file", path: `/${name}/${file}` }));
  const paint = (file: string) => {
    const model = modelOf(file);
    if (!model) return;
    // What the last Run or Check said about a line counts more.
    const said = new Set(monaco.editor.getModelMarkers({ owner: "build", resource: model.uri }).map((m) => m.startLineNumber));
    underline(model, marks.filter((d) => d.file === file && !said.has(d.line)), "live");
  };
  const show = (found: Diagnostic[]) => {
    waiting = null;
    marks = found;
    Object.keys(files ?? {}).forEach(paint);
  };
  const cursor = () => monaco.editor.getEditors().find((e) => e.hasTextFocus() && e.getModel()?.uri.path.startsWith(`/${name}/`));

  const look = async () => {
    const now = draft();
    if (!now) return;
    const mine = (stop = new AbortController());
    const found = await Live.mistakes.with({ signal: mine.signal })(now).catch(() => null);
    if (!found || mine.signal.aborted) return;
    // Nothing is marked before the first key. Until then it has only read the headers.
    if (!typed) return;
    const at = cursor();
    const line = at?.getPosition()?.lineNumber ?? 0;
    const left = typed + thought - Date.now();
    // A line without its end is often noticed only in the next one.
    if (left > 0 && line && found.some((d) => d.line >= line && modelOf(d.file) === at?.getModel())) {
      waiting = { found, line };
      timer = setTimeout(() => show(found), left);
    } else show(found);
  };
  const cease = () => {
    clearTimeout(timer);
    stop?.abort();
    waiting = null;
  };
  const later = (wait: number) => {
    cease();
    if (ready()) timer = setTimeout(() => void look(), wait);
  };

  const changed = () => {
    if (ready() && !answers) {
      answers = true;
      answer();
      files = null;
    }
    const now = work.get();
    const shown = now.scratch?.files ?? now.files;
    const is = now.scratch ? `example ${now.scratch.id}` : now.open ? `${now.open.lesson.id}.${now.open.language}` : "";
    if (is !== name) {
      show([]);
      typed = 0;
      name = is;
      files = shown;
      if (is) later(0);
      else cease();
    } else if (shown !== files) {
      // The first time it is here to be read, later it was typed.
      if (files) typed = Date.now();
      files = shown;
      later(typed ? pause : 0);
    }
    if (now.ran !== ran || now.checked !== checked) {
      [ran, checked] = [now.ran, now.checked];
      cease();
      show([]); // the compiler itself speaks now
    }
  };
  work.on(changed);
  app.on(changed);
  changed();

  monaco.editor.onDidCreateEditor((editor) => {
    (editor as monaco.editor.ICodeEditor).onDidChangeCursorPosition(({ position }) => {
      // Still in or below the line that is written, such as the end of a function that has no return yet.
      if (waiting && position.lineNumber !== waiting.line && !waiting.found.some((d) => d.line >= position.lineNumber)) {
        clearTimeout(timer);
        show(waiting.found);
      }
    });
    // A mark goes with a change of its line, and moves with changes above it.
    (editor as monaco.editor.ICodeEditor).onDidChangeModelContent(({ changes }) => {
      const model = editor.getModel() as monaco.editor.ITextModel | null;
      if (!model || !marks.length || !model.uri.path.startsWith(`/${name}/`)) return;
      const file = model.uri.path.slice(name.length + 2);
      for (const { range, text } of changes) {
        const moved = text.split("\n").length - 1 - (range.endLineNumber - range.startLineNumber);
        // One that says the number of a line would say the old one.
        const stays = (d: Diagnostic) => d.line < range.startLineNumber || (d.line > range.endLineNumber && !(moved && /\bline \d/i.test(d.message)));
        marks = marks.filter((d) => d.file !== file || stays(d)).map((d) => (d.file === file && d.line > range.endLineNumber ? { ...d, line: d.line + moved } : d));
      }
      paint(file);
    });
  });
}
