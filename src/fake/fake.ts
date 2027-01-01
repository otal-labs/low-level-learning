// The Go services as the page sees them, made up, for working on the page in a browser: ?fake=full, long, empty or error.
// It is loaded in development only and is no part of the built app.
import type { Channel, Runtime, Source } from "mygo-runtime";
import type {
  DistroStatus,
  About,
  AnswerEvent,
  Block,
  Call,
  Check,
  Choice,
  Download,
  HistoryOf,
  Diagnostic,
  Draft,
  Language,
  Memory,
  Palette,
  Message,
  Name,
  OpenLesson,
  Place,
  Program,
  ProviderStatus,
  RunEvent,
  Settings,
  StageProgress,
  Status,
  Summary,
  Taking,
  Terminal,
  Thread,
  Work,
} from "../mygo";
import raw from "./data.json";
import { fakeComparison, fakeVersions } from "./history";
import { fakeStats } from "./stats";

const data = raw as unknown as {
  css: string;
  grammar: Record<Language, Record<string, { pattern: string; kinds: string[]; next: string }[]>>;
  stages: { id: string; title: string; summary: string; highlighted: boolean; lessons: OpenLesson["lesson"][] }[];
  lessons: Record<Language, OpenLesson>;
  steps: { from: number; blocks: Block[] }[];
  answer: string;
  answerBlocks: Block[];
  long: string;
  nowhere: Block[];
  longBlocks: Block[];
};

const kind = new URLSearchParams(location.search).get("fake");
/** With &system=no_wsl it is a Windows that has nothing yet. */
let system: DistroStatus = { state: (new URLSearchParams(location.search).get("system") ?? "ready") as DistroStatus["state"], step: "", done: 0, error: "", terminal: false };
const full = kind === "full" || kind === "long";
const sleep = (ms: number, signal?: AbortSignal) =>
  new Promise<void>((done, stop) => {
    const timer = setTimeout(done, ms);
    signal?.addEventListener("abort", () => {
      clearTimeout(timer);
      stop(signal.reason);
    });
  });

class FakeChannel<T> {
  onmessage: ((value: T) => void) | null;
  onclose: (() => void) | null = null;
  closed = false;
  constructor(onmessage?: (value: T) => void) {
    this.onmessage = onmessage ?? null;
  }
  push(value: T) {
    if (!this.closed) this.onmessage?.(value);
  }
  close() {
    this.closed = true;
    this.onclose?.();
  }
}

class FakeSource<T> {
  closed = false;
  taken: ((value: T) => void) | null = null;
  async send(value: T) {
    this.taken?.(value);
  }
  close() {
    this.closed = true;
  }
}

const listeners = new Map<string, Set<(payload: never) => void>>();
const emit = (name: string, payload: unknown = {}) => listeners.get(name)?.forEach((listener) => listener(payload as never));

const tick = (done: boolean) => ({ done, completedAt: done ? "2027-01-02T10:00:00Z" : null });
const finished = full ? { c: 7, cpp: 5 } : { c: 0, cpp: 0 };
const ticks: Record<string, Record<Language, boolean>> = {};
data.stages[0]!.lessons.forEach((lesson, i) => {
  ticks[lesson.id] = { c: i < finished.c, cpp: i < finished.cpp };
});

function overview(): StageProgress[] {
  return data.stages.map((stage) => {
    const lessons = stage.lessons.map((lesson) => {
      const t = ticks[lesson.id] ?? { c: false, cpp: false };
      return { lesson, ticks: { c: tick(t.c), cpp: tick(t.cpp) }, done: lesson.languages.every((l) => t[l]) };
    });
    const count = (l: Language) => {
      const offered = lessons.filter((x) => x.lesson.languages.includes(l));
      return { done: offered.filter((x) => x.ticks[l].done).length, total: offered.length };
    };
    return { ...stage, lessons, c: count("c"), cpp: count("cpp") };
  });
}

const saved: Record<string, Record<string, string>> = {};
function open(id: string, language: Language): OpenLesson {
  const lesson = data.stages.flatMap((s) => s.lessons).find((l) => l.id === id);
  if (!lesson) throw new Error(`there is no lesson "${id}"`);
  const from = data.lessons[language];
  const files = saved[`${id}.${language}`] ?? (id === "make" ? { "main.c": from.starter["main.c"]!, "greet.c": "#include \"greet.h\"\n", "greet.h": "void greet(void);\n", Makefile: "CC = gcc\n\n# the program\napp: main.o greet.o\n\t$(CC) -o $@ $^\n" } : from.starter);
  return { ...from, lesson, language, files };
}

const ago = (hours: number) => new Date(Date.now() - hours * 3600e3).toISOString();
const message = (id: string, role: Message["role"], text: string, blocks: Block[], more: Partial<Message> = {}): Message => ({
  id,
  role,
  text,
  at: ago(1),
  spoken: false,
  error: "",
  provider: role === "tutor" ? "Opus 5.6" : "",
  blocks,
  ...more,
});
const escape = (text: string) => text.replace(/&/g, "&amp;").replace(/</g, "&lt;");
const plain = (text: string): Block[] => [
  { kind: "text", html: `<p>${escape(text)}</p>`, code: "", language: "", expect: "", quiz: null, memory: null },
];
const said = (id: string, role: Message["role"], text: string, more: Partial<Message> = {}) => message(id, role, text, plain(text), more);

const threads: Thread[] = [];
function thread(id: string, title: string, lessonId: string, language: Language, hours: number, messages: Message[], who: Choice = { provider: "" as Choice["provider"], model: "", effort: "" }) {
  threads.push({ id, title, lessonId, language, updated: ago(hours), count: messages.length, first: "", messages, ...who });
}
if (full) {
  thread("t1", "Pointers and the ampersand", "", "" as Language, 0.2, [
    said("m1", "learner", "What is a pointer?"),
    message("m2", "tutor", data.answer, data.answerBlocks),
  ]);
  thread("t2", "The loop that reads too far", "arrays", "c", 5, [
    said("m3", "learner", "The sanitizer stopped my program. I think the loop is right, though. Can you look at it with me and tell me where to start?"),
    message("m4", "tutor", data.long, data.longBlocks),
    said("m5", "learner", "Is it the <= ?"),
    said("m6", "tutor", "Read it out loud: i is smaller than or equal to 5. Which value of i is the last one that enters the body?", { error: "The tutor stopped answering. Check that it is running." }),
  ]);
  thread("t4", "Where a local variable lives", "", "" as Language, 7, [
    said("s1", "learner", "Where does a local variable live?", { provider: "Local tutor" }),
    said("s2", "tutor", "On the stack. What happens to it when its function returns?", { provider: "Local tutor" }),
    said("s3", "learner", "It is gone?", { provider: "Opus 5.6" }),
    said("s4", "tutor", "Yes. So what would a pointer to it hold afterwards?"),
    said("s5", "learner", "An address where something else is now.", { provider: "Sonnet 5.6" }),
    said("s6", "tutor", "Right, and that is called a dangling pointer.", { provider: "Sonnet 5.6" }),
  ], { provider: "claude", model: "claude-sonnet-5-6", effort: "" });
  thread("t5", "A question for the local tutor", "", "" as Language, 8, [said("o1", "learner", "What is a byte?", { provider: "Local tutor" }), said("o2", "tutor", "Eight bits. How many different values is that?", { provider: "Local tutor" })], { provider: "local", model: "", effort: "" });
  thread("t3", "Why return 0", "first-program", "c", 26, [said("m7", "learner", "Why does main return 0?"), said("m8", "tutor", "What would the program that started yours want to know when it is over?")]);
}
if (kind === "long") {
  for (let i = 0; i < 40; i++) {
    thread(`l${i}`, i % 3 ? `A question about the ${i}th thing I did not understand in the lesson about recursion` : "Loops", "loops", i % 2 ? "c" : "cpp", 30 + i * 9, [
      said(`q${i}`, "learner", "Why?"),
      said(`a${i}`, "tutor", "What did you expect?"),
    ]);
  }
  const talk = threads[0]!.messages;
  for (let i = 0; i < 30; i++) talk.unshift(said(`x${i}`, i % 2 ? "learner" : "tutor", `Earlier message ${i}. `.repeat(1 + (i % 7) * 4), { spoken: i % 5 === 0 }));
}
const summary = ({ messages, ...rest }: Thread): Summary => ({ ...rest, count: messages.length, first: messages.find((m) => m.role === "learner")?.text ?? "" });
const find = (id: string) => {
  const found = threads.find((t) => t.id === id);
  if (!found) throw new Error("this conversation was deleted");
  return found;
};

async function answer(t: Thread, events: FakeChannel<AnswerEvent>, signal?: AbortSignal) {
  const empty = message("", "tutor", "", []);
  const reply = message(`a${Date.now()}`, "tutor", data.answer, data.answerBlocks, { provider: byOf(t) });
  await sleep(900, signal);
  if (kind === "error") throw new Error("the tutor is not running: start it in the settings");
  let blocks: Block[] = [];
  try {
    for (const step of data.steps) {
      await sleep(24, signal);
      blocks = [...blocks.slice(0, step.from), ...step.blocks];
      events.push({ kind: "text", from: step.from, blocks: step.blocks, message: empty });
    }
  } catch (err) {
    t.messages.push({ ...reply, blocks });
    throw err;
  }
  t.messages.push(reply);
  t.updated = new Date().toISOString();
  events.push({ kind: "done", from: 0, blocks: [], message: reply });
}

let settings: Settings = {
  provider: "claude",
  theme: "system",
  day: new URLSearchParams(location.search).get("day") ?? "paper",
  night: new URLSearchParams(location.search).get("night") ?? "charcoal",
  serverUrl: "",
  modelsDir: "",
  claudeModel: "claude-opus-5-6",
  claudeEffort: "medium",
  localEffort: "on",
  claudePath: "",
  showWork: true,
  microphone: "",
  speaker: "",
  speakSpeed: 1,
  lookAgain: true,
  headphones: true,
};
const claudes = (more: string) => ["Opus 5.6", "Sonnet 5.6", "Haiku 5.5"].map((name) => ({ id: `claude-${name.toLowerCase().replace(/\W/g, "-")}`, name, by: name + more }));
/** Who answers in a conversation, which from then on is its own. */
const byOf = (t: Thread) => {
  if (!t.provider) Object.assign(t, { provider: settings.provider, model: settings.provider === "local" ? "" : settings.claudeModel, effort: settings.provider === "local" ? settings.localEffort : settings.claudeEffort });
  return providers().find((p) => p.id === t.provider)!.models!.find((m) => m.id === t.model)!.by;
};
const providers = (): ProviderStatus[] => [
  {
    id: "local",
    name: "Qwen4 on this computer",
    state: kind === "error" ? "failed" : "off",
    detail: kind === "error" ? "This computer has no graphics card with 28 GB. Point the setting at a llama-server that runs somewhere else, or use Claude." : "",
    leaves: false,
    keySaved: false,
    unfit: kind === "error" || new URLSearchParams(location.search).has("unfit"),
    models: [{ id: "", name: "Qwen4 35B-A3B", by: "Local tutor" }],
    efforts: [],
  },
  {
    id: "claude",
    name: "Claude Code",
    state: kind === "error" ? "failed" : "ready",
    detail: kind === "error" ? "Claude Code is not signed in. Run claude in a terminal once and sign in." : "",
    leaves: true,
    keySaved: false,
    unfit: false,
    models: claudes(""),
    efforts: [],
  },
  { id: "anthropic", name: "Claude with an API key", state: key ? "ready" : "off", detail: "", leaves: true, keySaved: !!key, unfit: false, models: claudes(" (API)"), efforts: [] },
];
let key = "";

let themes: Palette[] = [];
let memories: Memory[] =
  kind === "empty"
    ? []
    : [
        { id: "a", title: "Assume nothing", body: "I have never programmed before. Use only what the lessons before this one taught.", category: "tutor", enabled: true },
        { id: "b", title: "Draw memory", body: "Explain pointers with a drawing of the boxes.", category: "tutor", enabled: true },
        { id: "c", title: "Ask me first", body: "Let me predict what a program prints before you tell me.", category: "tutor", enabled: false },
        { id: "d", title: "Calm pages", body: "One column, few lines, a lot of room.", category: "design", enabled: true },
        { id: "e", title: "Go does the work", body: "Neither Node nor Bun runs in the app. They are build-time only, for the React page. What Go can do, Go does.", category: "project", enabled: true },
      ];

let call: Call = { state: "off", threadId: "", muted: false, hearing: "", saying: "", writing: [], error: "", startedAt: 0 };
const setCall = (change: Partial<Call>) => emit("callChanged", (call = { ...call, ...change }));
let talking: ReturnType<typeof setInterval> | undefined;

async function startCall(id: string) {
  const t = find(id);
  setCall({ state: "starting", threadId: id, muted: false, error: "", hearing: "", saying: "", startedAt: 0 });
  await sleep(700);
  if (kind === "error") return setCall({ state: "failed", error: "The microphone could not be opened. Pick another one in the voice settings." });
  setCall({ state: "listening", startedAt: Date.now() - 46 * 60e3 - 12e3 });
  let at = 0;
  talking = setInterval(() => emit("callLevel", call.state === "listening" && !call.muted ? Math.abs(Math.sin(at++ / 3)) * (0.35 + 0.6 * Math.abs(Math.sin(at / 11))) : 0), 66);
  const question = "Where does the arrow go when p is null";
  for (const part of question.split(" ").map((_, i, all) => all.slice(0, i + 1).join(" "))) {
    await sleep(260);
    if (call.state !== "listening") return;
    setCall({ hearing: part });
  }
  if (!t.messages.length) t.title = question;
  t.messages.push(said(`s${Date.now()}`, "learner", question + "?", { spoken: true }));
  setCall({ state: "thinking", hearing: "" });
  emit("threadChanged", id);
  await sleep(900);
  if (call.state !== "thinking") return;
  setCall({ state: "speaking", saying: "Nowhere. Null is the address that promises there is nothing there, and I have put a small program in the chat.", writing: data.nowhere });
}

const downloads: Download[] = [
  { id: "voice", name: "Speech for calls", bytes: 304_000_000, done: 0, busy: false, ready: kind !== "empty", error: "" },
  { id: "local", name: "Local tutor", bytes: 37_200_000_000, done: 0, busy: false, ready: false, error: "" },
  { id: "live", name: "Live help", bytes: 117_949_007, done: 0, busy: false, ready: full, error: "" },
];

const line = (text: string) => btoa(String.fromCharCode(...new TextEncoder().encode(text)));
const nowhere: Diagnostic = { file: "", line: 0, column: 0, severity: "", message: "", markLine: 0, markColumn: 0 };
const event = (change: Partial<RunEvent>): RunEvent => ({ kind: "output", ok: true, diagnostics: [], log: "", data: "", exitCode: 0, report: [], stopped: "", plain: "", at: nowhere, ...change });

const at = (file: string, line: number, column: number, severity: string, message: string): Diagnostic => ({ file, line, column, severity, message, markLine: 0, markColumn: 0 });

/** What GCC would say about the one mistake the fake knows: a line without its semicolon. */
function mistakes(files: Record<string, string>): Diagnostic[] {
  for (const [file, text] of Object.entries(files)) {
    const lines = text.split("\n");
    const i = lines.findIndex((l) => /(\)|=\s*\w+)\s*$/.test(l) && /printf|int \w+ =|cout/.test(l));
    if (i >= 0) return [at(file, i + 1, lines[i]!.trimEnd().length + 1, "error", `expected ‘;’ before ‘${/\w+/.exec(lines[i + 1] ?? "")?.[0] ?? "}"}’`)];
  }
  return [];
}
const plainly = ([d]: Diagnostic[]) => (d ? `Line ${d.line} has no \`;\` at its end.` : "");

/** What the simple programs of the fake print. */
function printed(code: string) {
  let text = "";
  for (const found of code.matchAll(/(?:printf\(|cout\s*<<\s*)"((?:[^"\\]|\\.)*)"([^;]*)/g)) {
    text += found[1]!.replace(/\\n/g, "\n").replace(/%d/g, "31") + (/\\n|endl/.test(found[2]!) ? "\n" : "");
  }
  return text;
}

async function run(program: Program, source: FakeSource<Terminal>, events: FakeChannel<RunEvent>, signal?: AbortSignal) {
  const code = Object.values(program.files).join("\n");
  await sleep(450, signal);
  if (kind === "error") throw new Error("There is no compiler on this computer yet, and your programs need one. Open a terminal, type “sudo apt install build-essential” and press Enter. Then try again");
  const diagnostics = mistakes(program.files);
  if (diagnostics.length) {
    events.push(event({ kind: "built", ok: false, diagnostics, at: diagnostics[0]!, plain: plainly(diagnostics).replace(/`(.*?)`/g, "<code>$1</code>") }));
    const [d] = diagnostics;
    return events.push(event({ data: line(`\x1b[1m${d!.file}:${d!.line}:${d!.column}:\x1b[0m \x1b[1;31merror:\x1b[0m ${d!.message}\r\n`) }));
  }
  const unused = /int unused/.test(code) ? [at("main.c", 4, 9, "warning", "unused variable 'unused' [-Wunused-variable]")] : [];
  events.push(event({ kind: "built", diagnostics: unused }));
  if (code.includes("i <= 5")) {
    const file = Object.keys(program.files)[0]!;
    events.push(event({ data: line("=================================================================\r\n==1==ERROR: AddressSanitizer: stack-buffer-overflow\r\n    #0 in main " + file + ":7\r\n") }));
    return events.push(event({ kind: "ended", exitCode: 1, report: [at(file, 7, 16, "error", "stack-buffer-overflow: this is outside of the local array or variable")] }));
  }
  if (/scanf|cin/.test(code)) {
    events.push(event({ data: line("Your name: ") }));
    events.push(event({ kind: "waits" }));
    const typed = await new Promise<string>((done, stop) => {
      let text = "";
      signal?.addEventListener("abort", () => stop(signal.reason));
      source.taken = ({ data: keys }) => {
        if (!keys) return;
        if (keys === "\r") return done(text);
        text += keys;
        events.push(event({ data: line(keys) }));
      };
    });
    events.push(event({ data: line(`\r\nHello, ${typed}\r\n`) }));
  } else {
    const text = printed(code);
    events.push(event({ data: line(text.replace(/\n/g, "\r\n")) }));
  }
  await sleep(120, signal);
  events.push(event({ kind: "ended" }));
}

/** A little of what Go says about two outputs, and only what is so. */
function missed(want: string, got: string) {
  if (want === got) return { miss: "", plain: "" };
  if (!got) return { miss: "silent", plain: "Your program printed nothing." };
  const [a, b] = [want.split("\n"), got.split("\n")];
  const at = a.findIndex((line, i) => line !== b[i]);
  const bare = (text: string) => text.replaceAll(" ", "");
  if (bare(want) === bare(got)) return { miss: "spaces", plain: `Line ${at + 1} of the output is missing ${a[at]!.length - b[at]!.length === 2 ? "two spaces" : "a space"}.` };
  return { miss: "far", plain: `Line ${at + 1} of the output says <code>${b[at] ?? ""}</code>, and it should say <code>${a[at] ?? ""}</code>.` };
}

async function check(id: string, language: Language, files: Record<string, string>, signal?: AbortSignal) {
  await sleep(/while \(1\)/.test(Object.values(files).join()) ? 10_000 : 700, signal);
  if (kind === "error") throw new Error("There is no compiler on this computer yet, and your programs need one. Open a terminal, type “sudo apt install build-essential” and press Enter. Then try again");
  const diagnostics = mistakes(files);
  if (diagnostics.length) return { built: false, diagnostics, at: diagnostics[0]!, log: "", plain: plainly(diagnostics).replace(/`(.*?)`/g, "<code>$1</code>"), results: [], passed: false };
  const stdout = printed(Object.values(files).join("\n"));
  // As the page sees the lesson, which a test page may have replaced.
  const lesson = (await (window as unknown as { mygo: { callWith(name: string, args: unknown[], options: object): Promise<unknown> } }).mygo.callWith("Course.Open", [id, language], {})) as OpenLesson;
  const checks: Check[] = lesson.exercise.checks.map((c) => ({ ...c, args: c.args ?? [], stdin: c.stdin ?? "" }));
  const results = checks.map((c) => ({ check: c, passed: c.stdout.trimEnd() === stdout.trimEnd(), outcome: { stdout, stderr: "", exitCode: 0, timedOut: false, cut: false }, at: nowhere, ...missed(c.stdout.trimEnd(), stdout.trimEnd()) }));
  const unused = /int unused/.test(Object.values(files).join("\n")) ? [at("main.c", 4, 9, "warning", "unused variable 'unused' [-Wunused-variable]")] : [];
  const good = results.every((r) => r.passed);
  if (good) {
    ticks[id] = { ...(ticks[id] ?? { c: false, cpp: false }), [language]: true };
    emit("progressChanged");
  }
  return { built: true, diagnostics: unused, log: "", at: unused[0] ?? nowhere, plain: unused.length ? "<code>unused</code> is made here and never used." : "", results, passed: good };
}

const update = (): Status => {
  const state = kind === "long" ? "ready" : kind === "error" ? "failed" : "up_to_date";
  return { state, current: "0.1.0", version: state === "ready" ? "0.2.0" : "", percent: 0, page: "", reason: kind === "error" ? "GitHub cannot be reached. Is this computer online?" : "" };
};

const services: Record<string, (signal: AbortSignal | undefined, ...args: any[]) => unknown> = {
  "Course.CSS": () => data.css,
  "Course.Grammar": (_, language: Language) => data.grammar[language],
  "Course.Overview": () => {
    if (kind === "error") throw new Error("read progress.json: permission denied");
    return kind === "empty" ? data.stages.map((s, i) => ({ ...overview()[i]!, lessons: i ? [] : overview()[0]!.lessons.slice(0, 1), c: { done: 0, total: i ? 0 : 1 }, cpp: { done: 0, total: i ? 0 : 1 }, title: s.title })) : overview();
  },
  "Course.Open": (_, id: string, language: Language) => open(id, language),
  "Course.SaveFiles": (_, id: string, language: Language, files: Record<string, string>) => {
    if (kind === "error") throw new Error("the disk is full");
    saved[`${id}.${language}`] = files;
  },
  "Course.SetDone": (_, id: string, language: Language, done: boolean) => {
    ticks[id] = { ...(ticks[id] ?? { c: false, cpp: false }), [language]: done };
    emit("progressChanged");
  },
  "Downloads.List": () => downloads,
  "Downloads.Start": (_, id: string) => {
    const d = downloads.find((x) => x.id === id)!;
    Object.assign(d, { busy: true, error: "", done: 0 });
    const timer = setInterval(() => {
      d.done = Math.min(d.bytes, d.done + d.bytes / 25);
      if (d.done === d.bytes) Object.assign(d, { busy: false, ready: true });
      if (kind === "error" && d.done > d.bytes / 3) Object.assign(d, { busy: false, error: "The connection broke off. What came is kept, so try again." });
      if (!d.busy) clearInterval(timer);
      emit("downloadsChanged");
    }, 500);
    emit("downloadsChanged");
  },
  "Downloads.Stop": (_, id: string) => {
    downloads.find((x) => x.id === id)!.busy = false;
    emit("downloadsChanged");
  },
  "Live.Mistakes": async (signal, { files }: Draft) => (await sleep(60, signal), mistakes(files)),
  "Live.About": (_, { files }: Draft, at: Place): About => {
    const line = files[at.file]!.split("\n")[at.line - 1]!;
    return /\w*$/.exec(line.slice(0, at.column - 1))![0] + /^\w*/.exec(line.slice(at.column - 1))![0] === "printf" ? { code: "int printf(const char *format, ...)", from: "<stdio.h>", says: "Write formatted output to stdout." } : { code: "", from: "", says: "" };
  },
  "Live.Takes": (): Taking => ({ ways: [{ label: "int printf(const char *format, ...)", parameters: [[11, 29], [31, 34]] }], way: 0, parameter: 0 }),
  "Live.Names": (): Name[] => [{ text: "total", kind: 6, is: "int" }, { text: "printf", kind: 3, is: "int" }],
  "System.Status": (): DistroStatus => system,
  "System.Install": () => {
    const then = system.state === "no_wsl" ? "restart" : "ready";
    const steps = then === "restart" ? ["Windows asks for your permission, and then installs its part. This takes a few minutes"] : ["Downloading Linux", "Starting Linux", "Downloading the compiler and its tools", "Installing the compiler and its tools", "Almost done"];
    let at = 0;
    const go = setInterval(() => {
      system = at < steps.length * 4 ? { state: "working", step: steps[Math.floor(at / 4)]!, done: then === "restart" ? -1 : at / steps.length / 4, error: "", terminal: false } : { state: then, step: "", done: 0, error: "", terminal: then === "ready" };
      if (at++ >= steps.length * 4) clearInterval(go);
      emit("systemChanged");
    }, 400);
  },
  "System.Restart": () => {
    system = { ...system, state: "no_linux" };
    emit("systemChanged");
  },
  "System.Terminal": () => {},
  "Runner.Missing": () => (kind === "error" ? "There is no compiler on this computer yet, and your programs need one. Open a terminal, type “sudo apt install build-essential” and press Enter. Then try again" : ""),
  "Runner.Run": (signal, program: Program, source: FakeSource<Terminal>, events: FakeChannel<RunEvent>) => run(program, source, events, signal),
  "Runner.Check": (signal, id: string, language: Language, files: Record<string, string>) => check(id, language, files, signal),
  "Tutor.Threads": (_, id: string) => threads.filter((t) => !id || t.lessonId === id).map(summary).sort((a, b) => b.updated.localeCompare(a.updated)),
  "Tutor.Thread": (_, id: string) => structuredClone(find(id)),
  "Tutor.NewThread": (_, lessonId: string, language: Language) => {
    thread(`n${Date.now()}`, "New conversation", lessonId, language, 0, []);
    return structuredClone(threads.at(-1)!);
  },
  "Tutor.RenameThread": (_, id: string, title: string) => void (find(id).title = title),
  "Tutor.DeleteThread": (_, id: string) => void threads.splice(threads.indexOf(find(id)), 1),
  "Tutor.ShowWork": (_, work: Work) => void ((window as unknown as { shown: Work }).shown = work),
  "Tutor.Send": async (signal, id: string, text: string, _who: Choice, events: FakeChannel<AnswerEvent>) => {
    const t = find(id);
    const asked = said(`q${Date.now()}`, "learner", text, { provider: byOf(t) });
    if (!t.messages.length && t.title === "New conversation") t.title = text.slice(0, 40);
    t.messages.push(asked);
    await sleep(60);
    events.push({ kind: "asked", from: 0, blocks: [], message: asked });
    await answer(t, events, signal);
  },
  "Tutor.Retry": async (signal, id: string, _who: Choice, events: FakeChannel<AnswerEvent>) => {
    const t = find(id);
    if (t.messages.at(-1)?.role === "tutor") t.messages.pop();
    await answer(t, events, signal);
  },
  "Find.Search": (_, query: string) => {
    const words = query.toLowerCase().split(/\s+/).filter(Boolean);
    const marked = (text: string) => words.reduce((t, w) => t.replace(new RegExp(`\\b${w.replace(/\W/g, "\\$&")}`, "gi"), "<mark>$&</mark>"), text);
    const has = (text: string) => words.every((w) => text.toLowerCase().includes(w));
    if (!words.length) return [];
    const inLessons = data.stages.flatMap((s) =>
      s.lessons.filter((l) => has(`${l.title} ${l.summary}`)).map((l) => ({ lessonId: l.id, language: l.languages[0], section: "", threadId: "", title: l.title, stage: s.title, text: marked(l.summary) })),
    );
    const inTalks = threads.filter((t) => has(`${t.title} ${t.messages.map((m) => m.text).join(" ")}`)).map((t) => ({ lessonId: t.lessonId, language: t.language, section: "", threadId: t.id, title: t.title, stage: "Conversation", text: marked(t.messages[0]?.text.slice(0, 120) ?? "") }));
    return [...inLessons, ...inTalks].slice(0, 12);
  },
  "Tutor.Providers": providers,
  "Tutor.SaveKey": (_, value: string) => {
    if (value && !value.startsWith("sk-")) throw new Error("this does not look like a key of Anthropic's API");
    key = value;
  },
  "Tutor.Start": () => undefined,
  "Tutor.Look": () => undefined,
  "Tutor.Choose": (_, id: string, who: Choice) => {
    if (kind === "error") throw new Error("the disk is full");
    settings = { ...settings, provider: who.provider, ...(who.provider === "local" ? { localEffort: who.effort } : { claudeModel: who.model, claudeEffort: who.effort }) };
    const t = threads.find((t) => t.id === id);
    if (t?.messages.length) Object.assign(t, who);
  },
  "Settings.Get": () => settings,
  "Settings.Damaged": () => (kind === "long" ? ["Your ticks could not be read, so the course begins with none. The damaged file is kept as progress.damaged-2027-01-02-150405.json in ~/.config/low-level."] : []),
  "Settings.Save": (_, v: Settings) => {
    if (kind === "error") throw new Error("the settings could not be saved: the disk is full");
    settings = v;
    emit("tutorChanged");
  },
  "Updates.Status": () => update(),
  "Updates.Check": () => emit("updateChanged", update()),
  "Updates.Restart": () => {
    throw new Error("Your program is running. Stop it, then restart.");
  },
  "History.List": (_, of: HistoryOf) => fakeVersions(of.memoryId, kind === "empty"),
  "History.Compare": (_, of: HistoryOf, id: number) => fakeComparison(of, id),
  "History.BringBackCode": (_, id: string, language: Language) => open(id, language).starter,
  "History.StartOver": (_, id: string, language: Language) => (saved[`${id}.${language}`] = open(id, language).starter),
  "History.BringBackMemory": () => memories[0],
  "History.DeletedMemories": () => [],
  "Stats.Overview": () => fakeStats(kind ?? ""),
  "Stats.Spent": () => {},
  // ?again=10 has as many.
  "Again.Due": () =>
    Array.from({ length: Number(new URLSearchParams(location.search).get("again") ?? (full ? 5 : 0)) }, (_, i) => {
      const { id, title } = data.stages[0]!.lessons[i % 7]!;
      const language: Language = i % 3 ? "c" : "cpp";
      const card = data.lessons[language].quiz[i % 3]!;
      return { lessonId: id, title, language, key: `${i}`, text: card.question, card };
    }),
  "Again.Answer": (_, __, key: string, right: boolean) => {
    if (kind === "error") throw new Error("the disk is full");
    return right ? [2, 7, 21, 60][Number(key) % 4]! : 1;
  },
  "Again.NotNow": () => {},
  "Memories.List": () => memories,
  "Memories.Save": (_, v: Memory) => {
    if (!v.title.trim()) throw new Error("a memory needs a title");
    const next = v.id ? v : { ...v, id: String(Date.now()) };
    memories = v.id ? memories.map((m) => (m.id === v.id ? next : m)) : [...memories, next];
    return next;
  },
  "Memories.Delete": (_, id: string) => void (memories = memories.filter((m) => m.id !== id)),
  "Themes.List": () => themes,
  "Themes.Save": (_, v: Palette) => {
    if (!v.name.trim()) throw new Error("a theme needs a name");
    const next = v.id ? v : { ...v, id: `own-${Date.now()}` };
    themes = v.id ? themes.map((t) => (t.id === v.id ? next : t)) : [...themes, next];
    return next;
  },
  "Themes.Delete": (_, id: string) => void (themes = themes.filter((t) => t.id !== id)),
  "Voice.Blocker": () => (downloads[0]!.ready ? "" : "Calls need the speech models, which are not on this computer yet."),
  "Voice.Devices": () => ({ microphones: [{ id: "1", name: "Built-in microphone" }, { id: "2", name: "USB headset with a rather long name from its maker" }], speakers: [{ id: "3", name: "Headphones" }] }),
  "Voice.Now": () => call,
  "Voice.Start": (_, id: string) => void startCall(id),
  "Voice.End": () => {
    clearInterval(talking);
    setCall({ state: "off", hearing: "", saying: "", writing: [] });
  },
  "Voice.Mute": (_, muted: boolean) => setCall({ muted }),
  "Voice.Hush": () => {
    setCall({ state: "listening", saying: "", writing: [] });
  },
};

export function install() {
  const callWith = async (method: string, args: unknown[], options?: { signal?: AbortSignal }) => {
    const service = services[method];
    if (!service) throw new Error(`the fake has no ${method}`);
    await sleep(15);
    const channels = args.filter((a) => a instanceof FakeChannel);
    try {
      return structuredClone(await service(options?.signal, ...args));
    } finally {
      for (const channel of channels) channel.close();
    }
  };
  const on = (name: string, listener: (payload: never) => void) => {
    const set = listeners.get(name) ?? new Set();
    listeners.set(name, set.add(listener));
    return () => void set.delete(listener);
  };
  const runtime = {
    call: (method: string, ...args: unknown[]) => callWith(method, args),
    callWith,
    channel: <T>(onmessage?: (value: T) => void) => new FakeChannel(onmessage) as unknown as Channel<T>,
    source: <T>() => new FakeSource<T>() as unknown as Source<T>,
    on,
    once: on,
  };
  window.mygo = runtime as unknown as Runtime;
}
