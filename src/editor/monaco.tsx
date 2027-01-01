import "monaco-editor/features/bracketMatching/register.js";
import "monaco-editor/features/caretOperations/register.js";
import "monaco-editor/features/clipboard/register.js";
import "monaco-editor/features/codeEditor/register.js";
import "monaco-editor/features/codicon/register.js";
import "monaco-editor/features/comment/register.js";
import "monaco-editor/features/cursorUndo/register.js";
import "monaco-editor/features/find/register.js";
import "monaco-editor/features/folding/register.js";
import "monaco-editor/features/gotoError/register.js";
import "monaco-editor/features/hover/register.js";
import "monaco-editor/features/indentation/register.js";
import "monaco-editor/features/linesOperations/register.js";
import "monaco-editor/features/multicursor/register.js";
import "monaco-editor/features/parameterHints/register.js";
import "monaco-editor/editor/contrib/suggest/browser/suggestController.js"; // features/suggest has only the part for inline suggestions
import "monaco-editor/features/wordHighlighter/register.js";
import "monaco-editor/features/wordOperations/register.js";
import * as monaco from "monaco-editor/editor/editor.api.js";
import EditorWorker from "monaco-editor/editor/editor.worker.js?worker&inline";
import { useEffect, useMemo, useRef } from "react";
import { app } from "../lib/app";
import { Course, type Diagnostic } from "../mygo";
import { codeColours, value } from "../theme/theme";
import { watchLive } from "./live";
import { checkWork, edit, runWork, work } from "./work";

self.MonacoEnvironment = { getWorker: () => new EditorWorker() };

// C and C++ have the grammar of the lessons, which comes from Go, so that a program looks the same where it is read and where it is written.
for (const id of ["c", "cpp"] as const) {
  monaco.languages.register({ id });
  monaco.languages.setLanguageConfiguration(id, {
    comments: { lineComment: "//", blockComment: ["/*", "*/"] },
    brackets: [["{", "}"], ["[", "]"], ["(", ")"]],
    autoClosingPairs: [
      { open: "{", close: "}" },
      { open: "[", close: "]" },
      { open: "(", close: ")" },
      { open: '"', close: '"', notIn: ["string", "comment"] },
      { open: "'", close: "'", notIn: ["string", "comment"] },
    ],
    surroundingPairs: [
      { open: "{", close: "}" },
      { open: "[", close: "]" },
      { open: "(", close: ")" },
      { open: '"', close: '"' },
      { open: "'", close: "'" },
    ],
  });
  monaco.languages.setMonarchTokensProvider(
    id,
    Course.grammar(id).then((states) => ({
      defaultToken: "text",
      tokenPostfix: "",
      start: "root",
      includeLF: true,
      tokenizer: Object.fromEntries(
        Object.entries(states ?? {}).map(([state, rules]) => [
          state,
          (rules ?? []).map(({ pattern, kinds, next }): monaco.languages.IMonarchLanguageRule => [new RegExp(pattern), (kinds ?? []).length > 1 ? kinds : { token: kinds[0]!, ...(next && { next: `@${next}` }) }]),
        ]),
      ),
    })),
  );
}

monaco.languages.register({ id: "make" });
monaco.languages.setLanguageConfiguration("make", {
  comments: { lineComment: "#" },
  brackets: [["(", ")"], ["{", "}"]],
  // An empty line ends a recipe. The rule after it would be a command of this one if the tab stayed.
  onEnterRules: [{ beforeText: /^\t+$/, action: { indentAction: monaco.languages.IndentAction.None, removeText: 1 } }],
});
monaco.languages.setMonarchTokensProvider("make", {
  tokenizer: {
    root: [
      [/#.*$/, "comment"],
      [/^(ifeq|ifneq|ifdef|ifndef|else|endif|include|-include|define|endef|export|unexport|override)\b/, "keyword"],
      [/\$[({][^)}]*[)}]|\$[@<^+?*%$]/, "keyword"],
      [/^[\w.-]+(?=\s*[:+?]?=)/, "keyword"],
      [/"[^"]*"|'[^']*'/, "string"],
    ],
  },
});
monaco.languages.register({ id: "cmake" });
monaco.languages.setLanguageConfiguration("cmake", { comments: { lineComment: "#" }, brackets: [["(", ")"]] });
monaco.languages.setMonarchTokensProvider("cmake", {
  tokenizer: {
    root: [
      [/#.*$/, "comment"],
      [/[a-zA-Z_]\w*(?=\s*\()/, "keyword"],
      [/\$\{[^}]*\}/, "keyword"],
      [/"[^"]*"/, "string"],
      [/\b\d+(\.\d+)*\b/, "number"],
    ],
  },
});

function setTheme() {
  const text = value("foreground");
  monaco.editor.defineTheme("page", {
    base: app.get().theme === "dark" ? "vs-dark" : "vs",
    inherit: true,
    rules: [...Object.entries(codeColours()).map(([token, colour]) => ({ token, foreground: colour.slice(1) })), { token: "", foreground: text.slice(1) }],
    colors: {
      "editor.foreground": text,
      "editor.background": value("background"),
      "editorGutter.background": value("background"),
      "editorIndentGuide.background1": value("border"),
      "editorLineNumber.foreground": value("ring"),
      "editorLineNumber.activeForeground": text,
      "editor.selectionBackground": `${text}26`,
      "editor.inactiveSelectionBackground": `${text}14`,
      "editorBracketMatch.background": `${text}1c`,
      "editorBracketMatch.border": "#00000000",
      "editorWidget.background": value("popover"),
      "editorWidget.border": value("border"),
      "editorHoverWidget.background": value("popover"),
      "editorHoverWidget.border": value("border"),
      "editorSuggestWidget.selectedBackground": value("accent"),
      "editorSuggestWidget.selectedForeground": text,
      "editorSuggestWidget.highlightForeground": text,
      "editorSuggestWidget.focusHighlightForeground": text,
      "editorError.foreground": value("destructive"),
      "editorWarning.foreground": value("warn"),
      "editorOverviewRuler.border": "#00000000",
      "scrollbar.shadow": "#00000000",
      focusBorder: "#00000000",
    },
  });
  monaco.editor.setTheme("page");
}

function languageOf(file: string) {
  if (/(^|\/)Makefile$|\.mk$/.test(file)) return "make";
  if (/CMakeLists\.txt$|\.cmake$/.test(file)) return "cmake";
  return /\.(c|h)$/.test(file) ? "c" : /\.(cpp|hpp)$/.test(file) ? "cpp" : "plaintext";
}

const severity = (d: Diagnostic) =>
  d.severity === "error" ? monaco.MarkerSeverity.Error : d.severity === "warning" ? monaco.MarkerSeverity.Warning : monaco.MarkerSeverity.Info;

// The texts outlive the editor, and with them what can be undone and where the cursor was: the editor goes with its tab. There is one for each
// file the learner opened. Those of an example go when it is closed.
const views = new Map<string, monaco.editor.ICodeEditorViewState>();
const uri = (name: string, file: string) => monaco.Uri.from({ scheme: "file", path: `/${name}/${file}` });

function leave(editor: monaco.editor.ICodeEditor) {
  const model = editor.getModel();
  const view = editor.saveViewState();
  if (model && view) views.set(model.uri.toString(), view);
}

function forget(model: monaco.editor.ITextModel) {
  views.delete(model.uri.toString());
  for (const owner of ["build", "live"]) monaco.editor.setModelMarkers(model, owner, []); // they would outlive it, and F8 would go there
  model.dispose();
}

const isExample = (model: monaco.editor.ITextModel) => model.uri.path.startsWith("/example ");

work.on(() => {
  const { scratch } = work.get();
  for (const model of monaco.editor.getModels()) if (isExample(model) && !model.uri.path.startsWith(`/example ${scratch?.id}/`)) forget(model);
});

const lineOf = (files: Record<string, string>, { file, line }: { file: string; line: number }) => files[file]?.split("\n")[line - 1]?.trimEnd();

function underline(model: monaco.editor.ITextModel, messages: Diagnostic[], owner = "build") {
  monaco.editor.setModelMarkers(
    model,
    owner,
    messages
      .filter((d) => d.line <= model.getLineCount())
      .map((d) => {
        // Column 0 is the whole line.
        if (!d.column) return { severity: severity(d), message: d.message, startLineNumber: d.line, startColumn: model.getLineFirstNonWhitespaceColumn(d.line) || 1, endLineNumber: d.line, endColumn: model.getLineMaxColumn(d.line) };
        const word = model.getWordAtPosition({ lineNumber: d.line, column: Math.max(1, d.column) });
        const last = model.getLineMaxColumn(d.line);
        const from = Math.min(Math.max(1, d.column), Math.max(1, last - 1));
        return { severity: severity(d), message: d.message, startLineNumber: d.line, startColumn: word?.startColumn ?? from, endLineNumber: d.line, endColumn: word?.endColumn ?? Math.max(from + 1, 2) };
      }),
  );
}

watchLive(underline);

/** The editor over one set of files, which name tells apart from the others. The messages are about the files in about. */
export default function Editor({ name, files, file, messages, about }: { name: string; files: Record<string, string>; file: string; messages: Diagnostic[]; about: Record<string, string> }) {
  const place = useRef<HTMLDivElement>(null);
  const editor = useRef<monaco.editor.IStandaloneCodeEditor | null>(null);
  // Where the mistake is counts here, and not where the compiler noticed it. A line that was changed since is another line.
  const marks = useMemo(() => {
    const now = Object.fromEntries(Object.keys(files).map((f) => [f, monaco.editor.getModel(uri(name, f))?.getValue() ?? files[f]!]));
    return messages.map((d) => (d.markLine ? { ...d, line: d.markLine, column: d.markColumn } : d)).filter((d) => d.line > 0 && lineOf(now, d) === lineOf(about, d));
    // What is typed takes its own marks away, below.
  }, [messages, about, name]);
  const look = app.use((a) => a.look);
  const goTo = work.use((w) => w.goTo);
  const names = Object.keys(files).sort().join("\n");

  useEffect(setTheme, [look]);

  useEffect(() => {
    const made = (editor.current = monaco.editor.create(place.current!, {
      model: null,
      automaticLayout: true,
      fontFamily: '"JetBrains Mono Variable", monospace',
      fontLigatures: false,
      fontSize: 13.5,
      lineHeight: 22,
      padding: { top: 12, bottom: 20 },
      // A line can be read as a whole. Its number stands once, and what goes on is a little further in.
      wordWrap: "on",
      wrappingIndent: "indent",
      minimap: { enabled: false },
      scrollBeyondLastLine: false,
      overviewRulerLanes: 0,
      hideCursorInOverviewRuler: true,
      overviewRulerBorder: false,
      renderLineHighlight: "none",
      lineNumbersMinChars: 3,
      lineDecorationsWidth: 17,
      glyphMargin: false,
      folding: false,
      guides: { indentation: true, highlightActiveIndentation: false },
      occurrencesHighlight: "off",
      selectionHighlight: false,
      stickyScroll: { enabled: false },
      fixedOverflowWidgets: true,
      // Names come with Ctrl+Space, and nothing writes code by itself.
      quickSuggestions: false,
      suggestOnTriggerCharacters: false,
      acceptSuggestionOnCommitCharacter: false,
      wordBasedSuggestions: "off",
      snippetSuggestions: "none",
      scrollbar: { verticalScrollbarSize: 9, horizontalScrollbarSize: 9, verticalSliderSize: 5, horizontalSliderSize: 5, useShadows: false },
      ariaLabel: "Your code. F6 leaves the editor.",
    }));
    // The last line fades where the code goes on, and is not cut in half.
    const more = () => place.current?.parentElement?.toggleAttribute("data-more", made.getScrollHeight() - made.getScrollTop() - made.getLayoutInfo().height > 4);
    made.onDidScrollChange(more);
    made.onDidLayoutChange(more);
    // The page listens for these too, but the editor would add a line first.
    made.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter, runWork);
    made.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyK, () => app.set({ finding: true }));
    made.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyMod.Shift | monaco.KeyCode.Enter, () => void checkWork());
    void document.fonts.load('13.5px "JetBrains Mono Variable"').then(() => monaco.editor.remeasureFonts());
    return () => {
      leave(made);
      made.dispose();
    };
  }, []);

  // Also changes the text that something else than typing changed, such as starting over, in a way that can be undone.
  useEffect(() => {
    for (const [f, text] of Object.entries(files)) {
      const at = uri(name, f);
      const model = monaco.editor.getModel(at);
      if (!model) {
        const made = monaco.editor.createModel(text, languageOf(f), at);
        made.updateOptions({ tabSize: 4, insertSpaces: languageOf(f) !== "make", bracketColorizationOptions: { enabled: false, independentColorPoolPerBracketType: false } });
        made.onDidChangeContent(() => edit(f, made.getValue()));
      } else if (model.getValue() !== text) {
        model.pushStackElement();
        model.pushEditOperations([], [{ range: model.getFullModelRange(), text }], () => null);
        model.pushStackElement();
      }
    }
  }, [name, files]);

  useEffect(() => {
    const model = monaco.editor.getModel(uri(name, file));
    const shown = editor.current!;
    shown.setModel(model);
    // The longest number begins at the edge that the task and the terminal have.
    const numbers = () => shown.updateOptions({ lineNumbersMinChars: String(model?.getLineCount() ?? 1).length + 2 });
    numbers();
    // Make wants a tab where a space looks the same.
    shown.updateOptions({ renderWhitespace: languageOf(file) === "make" ? "boundary" : "selection" });
    const watch = model?.onDidChangeContent(numbers);
    const view = model && views.get(model.uri.toString());
    if (view) shown.restoreViewState(view);
    return () => {
      watch?.dispose();
      leave(shown);
    };
  }, [name, names, file]);

  useEffect(() => {
    for (const f of Object.keys(files)) {
      const model = monaco.editor.getModel(uri(name, f));
      if (model) underline(model, marks.filter((d) => d.file === f));
    }
    const shown = editor.current!;
    const model = shown.getModel();
    if (!model) return;
    const mistake = marks.find((d) => d.file === file && d.severity === "error" && d.line <= model.getLineCount()) ?? marks.find((d) => d.file === file && d.line <= model.getLineCount());
    // The cursor stays where somebody types.
    if (mistake) shown.revealLineInCenterIfOutsideViewport(mistake.line);
    const own = marks.filter((d) => d.file === file && d.line <= model.getLineCount());
    let lines = own.map((d, i) => {
      // One for a line, since two would be twice as dark.
      const red = d.severity === "error" && own.findIndex((o) => o.severity === "error" && o.line === d.line) === i;
      const look = red ? { className: "line-error", marginClassName: "line-error", lineNumberClassName: "line-error-number" } : {};
      const range = new monaco.Range(d.line, 1, d.line, 1);
      return { d, text: model.getLineContent(d.line), at: shown.createDecorationsCollection([{ range, options: { isWholeLine: true, ...look, stickiness: monaco.editor.TrackedRangeStickiness.NeverGrowsWhenTypingAtEdges } }]) };
    });
    // A mark goes with the first change of its line. It would stay on what is written anew there.
    const watch = model.onDidChangeContent(() => {
      const now = lines.filter(({ text, at }) => model.getLineContent(at.getRange(0)!.startLineNumber) === text);
      if (now.length === lines.length) return;
      for (const line of lines) if (!now.includes(line)) line.at.clear();
      lines = now;
      underline(model, now.map(({ d, at }) => ({ ...d, line: at.getRange(0)!.startLineNumber })));
    });
    return () => {
      watch.dispose();
      for (const { at } of lines) at.clear();
    };
  }, [marks, name, names, file]);

  useEffect(() => {
    if (!goTo || goTo.file !== file) return;
    if (goTo.line > 0) {
      const at = { lineNumber: goTo.line, column: Math.max(1, goTo.column) };
      editor.current?.setPosition(at);
      editor.current?.revealPositionInCenterIfOutsideViewport(at);
    }
    editor.current?.focus();
    work.set({ goTo: null });
  }, [goTo, file]);

  // The editor takes whole pixels only and would stop short of the edge.
  return (
    <div className="code-foot relative h-full min-h-0 min-w-0 overflow-hidden">
      <div ref={place} className="-mr-px h-full" />
    </div>
  );
}
