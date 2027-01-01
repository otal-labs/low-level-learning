import { cn } from "cn";
import { AppWindow, ArrowDownToLine, AudioLines, BookOpen, ChevronRight, GraduationCap, LayoutPanelLeft, Palette } from "lucide-react";
import { type ComponentProps, Fragment, type ReactNode, useEffect, useId, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Slider } from "@/components/ui/slider";
import { Switch } from "@/components/ui/switch";
import { call } from "../call/call";
import { Light, stateWords } from "../chat/composer";
import { effortFor, effortsOf, effortWord } from "../chat/switching";
import { useElsewhere, useMissing } from "../chat/tutors";
import { app, complain, saveSettings, type SettingsPart } from "../lib/app";
import { arrows } from "../lib/arrows";
import { words } from "../lib/store";
import { type Devices, Downloads, type Effort, type Memory, type Part, type ProviderStatus, type Settings as Choices, Tutor, Voice } from "../mygo";
import { Versions } from "../history/history";
import { OwnTerminal, Programs } from "../system/system";
import { bringBackMemory, memoryHistory } from "../history/memory";
import { Memories } from "./memories";
import { PanelsPart } from "./panels";
import { ThemesPart } from "./themes";
import { Updates } from "./updates";
import { ctrl } from "../lib/keys";

const parts: { id: SettingsPart; name: string; icon: typeof Palette }[] = [
  { id: "tutor", name: "Tutor", icon: GraduationCap },
  { id: "voice", name: "Voice", icon: AudioLines },
  { id: "memories", name: "Memories", icon: BookOpen },
  { id: "themes", name: "Themes", icon: Palette },
  { id: "panels", name: "Panels", icon: LayoutPanelLeft },
  { id: "app", name: "This app", icon: AppWindow },
];

export function Settings() {
  const part = app.use((a) => a.settingsPart);
  const settings = app.use((a) => a.settings);
  // It stays on its part while the dialog fades out.
  const [last, setLast] = useState<SettingsPart>("tutor");
  useEffect(() => {
    if (part) setLast(part);
  }, [part]);
  const now = part ?? last;
  /** The memory whose history is looked at, in the place of the list. */
  const [past, setPast] = useState<Memory | null>(null);
  useEffect(() => setPast(null), [part]);
  const leave = () => {
    setPast(null);
    // The list is read again first.
    setTimeout(() => document.querySelector<HTMLElement>(`[aria-label="History of ${CSS.escape(past!.title)}"]`)?.focus(), 150);
  };
  return (
    <Dialog open={!!part} onOpenChange={(open) => !open && app.set({ settingsPart: null })}>
      <DialogContent
        onEscapeKeyDown={(e) => past && (e.preventDefault(), leave())}
        onOpenAutoFocus={(e) => {
          e.preventDefault();
          (e.currentTarget as HTMLElement).querySelector<HTMLElement>("[aria-current]")?.focus({ preventScroll: true });
        }}
        className="top-[max(24px,calc(50vh-280px))] flex h-[min(560px,calc(100vh-48px))] translate-y-0 w-[min(820px,calc(100vw-32px))] max-w-none gap-0 overflow-hidden rounded-3xl p-0 sm:max-w-none [&>[data-slot=dialog-close]]:top-[17px] [&>[data-slot=dialog-close]]:right-[14px]"
      >
        <DialogDescription className="sr-only">Changes are saved at once.</DialogDescription>
        <nav aria-label="Parts of the settings" className="w-[196px] shrink-0 px-3 pt-5">
          <DialogTitle className="px-2.5 pb-4 text-[17px] font-[620] tracking-[-0.01em]">Settings</DialogTitle>
          {parts.map(({ id, name, icon: Icon }) => (
            <button
              key={id}
              type="button"
              aria-current={id === now ? "page" : undefined}
              onClick={() => app.set({ settingsPart: id })}
              className={cn("flex h-9 w-full items-center gap-2.5 rounded-lg px-2.5 text-left text-sm transition-colors duration-100 hover:bg-accent", id === now && "chosen font-[560]")}
            >
              <Icon className="size-4" /> {name}
            </button>
          ))}
        </nav>
        {now === "memories" && past ? (
          <div key={past.id} className="flex min-w-0 flex-1 flex-col">
            <Versions of={memoryHistory(past)} name={past.title} onBack={async (v) => void (await bringBackMemory(v.id))} onClose={leave} inside />
          </div>
        ) : (
        <div key={now} className="flex min-w-0 flex-1 flex-col">
          <h2 className="shrink-0 px-6 pt-5 pb-3 text-[17px] font-[620] tracking-[-0.01em]">{parts.find((p) => p.id === now)?.name}</h2>
          <div className="fade-y relative min-h-0 flex-1 overflow-y-auto overscroll-contain px-6 pt-1 pb-5">
          {now === "memories" ? <Memories onHistory={setPast} /> : settings && { tutor: <TutorPart settings={settings} />, voice: <VoicePart settings={settings} />, themes: <ThemesPart settings={settings} />, panels: <PanelsPart />, app: <ThisApp settings={settings} /> }[now]}
          </div>
        </div>
        )}
      </DialogContent>
    </Dialog>
  );
}

function Row({ label, note, htmlFor, children }: { label: string; note?: ReactNode; htmlFor?: string; children: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-6 py-3">
      <label htmlFor={htmlFor} className="min-w-0 text-sm">
        <span className="font-[560]">{label}</span>
        {note && <span className="mt-0.5 block text-[13px] leading-snug text-muted-foreground">{note}</span>}
      </label>
      {children}
    </div>
  );
}

/** A text that is saved when it is left, or with Enter. */
function Field({ label, note, value, onSave, ...props }: { label: string; note?: string; value: string; onSave: (value: string) => void } & Omit<ComponentProps<typeof Input>, "value">) {
  const id = useId();
  const [text, setText] = useState(value);
  useEffect(() => setText(value), [value]);
  const save = () => text.trim() !== value && onSave(text.trim());
  return (
    <div className="py-3">
      <label htmlFor={id} className="text-sm font-[560]">
        {label}
      </label>
      <Input id={id} value={text} spellCheck={false} aria-describedby={note && `${id}n`} onChange={(e) => setText(e.target.value)} onBlur={save} onKeyDown={(e) => e.key === "Enter" && save()} className="mt-1.5 h-9 font-mono text-[13px] placeholder:font-sans" {...props} />
      {note && (
        <p id={`${id}n`} className="mt-1.5 text-[13px] leading-snug text-muted-foreground">
          {note}
        </p>
      )}
    </div>
  );
}

function TutorPart({ settings }: { settings: Choices }) {
  const providers = app.use((a) => a.providers);
  const id = useId();
  return (
    <>
      <p className="mb-3 text-[13px] leading-snug text-muted-foreground">New conversations begin with this one, or with what you last picked at the message box. One that has begun keeps its own.</p>
      <div role="radiogroup" onKeyDown={arrows} aria-label="Tutor of new conversations" className="space-y-2">
        {providers.map((p) => (
          <Provider key={p.id} provider={p} chosen={p.id === settings.provider} settings={settings} />
        ))}
      </div>
      <div className="mt-4 border-t pt-1">
        <Row label="Show the tutor my work" note="Your code, the compiler's messages, the terminal and the lesson go along with a question." htmlFor={id}>
          <Switch id={id} checked={settings.showWork} onCheckedChange={(showWork) => void saveSettings({ showWork })} />
        </Row>
      </div>
    </>
  );
}

const about: Record<ProviderStatus["id"], string> = {
  local: "Needs an NVIDIA graphics card, or a Mac with 36 GB of memory. Nothing leaves this computer.",
  claude: "Uses the Claude Code on this computer and your sign-in there. What the tutor sees goes to Anthropic.",
  anthropic: "Billed to your own key. Goes to Anthropic.",
};

function Provider({ provider: p, chosen, settings }: { provider: ProviderStatus; chosen: boolean; settings: Choices }) {
  const { id } = p;
  const host = useElsewhere();
  const built = app.use((a) => a.downloads.some((d) => d.id === "local"));
  const missing = useMissing() && id === "local" && p.state !== "ready";
  return (
    <section className={cn("rounded-2xl border transition-colors duration-150", chosen ? "border-primary bg-primary/5" : "border-input")}>
      <button type="button" role="radio" aria-checked={chosen} onClick={() => !chosen && void saveSettings({ provider: p.id })} className={cn("flex w-full items-start gap-3 rounded-2xl px-4 py-3.5 text-left", !chosen && "hover:bg-accent")}>
        <span className={cn("mt-0.5 grid size-4 shrink-0 place-items-center rounded-full border", chosen ? "border-primary" : "border-field")}>{chosen && <i className="size-2 rounded-full bg-primary" />}</span>
        <span className="min-w-0 flex-1">
          <span className="flex items-center justify-between gap-3 text-sm font-[560]">
            {p.name}
            <span className="flex items-center gap-1.5 text-[13px] font-normal text-muted-foreground">
              <Light state={p.unfit || missing ? "off" : p.state} />
              {p.unfit ? "Not on this computer" : missing ? "Not downloaded" : { off: id === "anthropic" && !p.keySaved ? "No key" : "Off", starting: "Getting ready", ready: "Ready", failed: "Not available" }[p.state]}
            </span>
          </span>
          <span className="mt-0.5 block text-[13px] leading-snug text-muted-foreground">{p.unfit ? (built ? "It needs an NVIDIA graphics card with 26 GB, or a Mac with an Apple processor and 36 GB. This computer is neither." : "It does not run on this kind of computer yet. With its address under Advanced, one on another computer can answer here.") : id === "local" && host ? `Runs on ${host}. What the tutor sees goes there.` : id === "local" && settings.serverUrl ? "Answers at the address under Advanced." : about[id]}</span>
        </span>
      </button>
      {!p.unfit && !missing && p.detail && p.state !== "ready" && (chosen || p.state === "failed") && (
        <p role="status" className={cn("px-4 pb-3 pl-11 text-[13px] leading-snug select-text", p.state === "failed" ? "text-destructive" : "text-muted-foreground")}>
          {stateWords(p).split(/(claude\.com\/claude-code)/).map((part, i) => (i % 2 ? <a key={i} href={`https://${part}`} className="underline underline-offset-4">{part}</a> : part))}
        </p>
      )}
      {chosen && (
        <div className="px-4 pb-2 pl-11">
          {id === "local" &&
            (p.unfit ? (
              <Button size="pill-sm" className="mb-2" onClick={() => void saveSettings({ provider: "claude" })}>
                Use Claude Code
              </Button>
            ) : (
              !settings.serverUrl && <Get part="local" />
            ))}
          {(id === "claude" || id === "anthropic") && <Pick label="Model" value={settings.claudeModel} options={p.models ?? []} onPick={(claudeModel) => void saveSettings({ claudeModel })} />}
          {!p.unfit && <Pick label={effortWord(id)} value={effortFor(id, "", p.efforts, settings)} options={effortsOf(id, p.efforts).map(([id, name]) => ({ id, name }))} onPick={(effort) => void saveSettings({ [id === "local" ? "localEffort" : "claudeEffort"]: effort as Effort })} />}
          {id === "local" && (
            <details open={!!settings.serverUrl} className="group/more pb-1">
              <summary className="flex w-fit list-none items-center gap-1.5 rounded-md py-1.5 text-[13px] text-muted-foreground hover:text-foreground">
                Advanced <ChevronRight className="size-3.5 transition-transform duration-150 group-open/more:rotate-90" />
              </summary>
              <Field label="Address of a model server" placeholder="Empty starts its own" note="A llama-server, or a program that answers like one. Here or on another computer." value={settings.serverUrl} onSave={(serverUrl) => void saveSettings({ serverUrl })} />
            </details>
          )}
          {id === "anthropic" && <Key saved={p.keySaved} />}
        </div>
      )}
    </section>
  );
}

/** The key goes to Go and does not come back, so a saved one can only be replaced or deleted. */
function Key({ saved }: { saved: boolean }) {
  const id = useId();
  const [key, setKey] = useState("");
  const [error, setError] = useState("");
  const save = async (value: string) => {
    try {
      await Tutor.saveKey(value);
      setKey("");
      setError("");
      app.set({ providers: await Tutor.providers() });
    } catch (err) {
      setError(words(err));
    }
  };
  return (
    <form
      className="pb-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (key.trim()) void save(key.trim());
      }}
    >
      <label htmlFor={id} className="text-sm">
        {saved ? "Replace the saved key" : "API key"}
      </label>
      <div className="mt-1.5 flex gap-2">
        <Input id={id} type="password" autoComplete="off" value={key} onChange={(e) => setKey(e.target.value)} placeholder="sk-ant-…" aria-invalid={!!error} className="h-9 flex-1 font-mono text-[13px]" />
        <Button type="submit" size="pill" variant="secondary" className="h-9" disabled={!key.trim()}>
          Save
        </Button>
        {saved && (
          <Button type="button" size="pill" variant="destructive" className="h-9" onClick={() => void save("")}>
            Delete key
          </Button>
        )}
      </div>
      {error && (
        <p role="alert" className="mt-1.5 text-[13px] text-destructive">
          {error}
        </p>
      )}
    </form>
  );
}

const link = "rounded-sm underline decoration-ring/60 underline-offset-4 hover:text-foreground";

/** Who made what a download brings. NVIDIA wants its agreement to be seen before its files come. */
const makers: Record<Part, ReactNode> = {
  voice: (
    <>
      Freya STT, Kokoro and audio.cpp (Apache 2.0) and <a href="https://github.com/espeak-ng/espeak-ng/tree/1.52.0" className={link}>eSpeak NG</a> (GPL 3). They are free, and made by others.
    </>
  ),
  local: (
    <>
      Qwen4 (Apache 2.0) and llama.cpp (MIT) are free, and made by others. Three files of NVIDIA come with them. If you download, you accept <a href="https://docs.nvidia.com/cuda/eula/index.html" className={link}>NVIDIA's agreement</a>, which only an adult can do.
    </>
  ),
  live: "clangd (Apache 2.0 with LLVM exceptions). It is free, and made by others.",
};

/** A download, until its files are here. */
function Get({ part }: { part: Part }) {
  const d = app.use((a) => a.downloads.find((x) => x.id === part));
  if (!d || d.ready) return null;
  const size = d.bytes >= 1e9 ? { unit: "GB", of: 1e9, digits: 1 } : { unit: "MB", of: 1e6, digits: 0 };
  const amount = (n: number) => (n / size.of).toFixed(size.digits);
  return (
    <div className="mt-2 mb-4">
      {d.busy ? (
        <div className="flex items-center gap-3">
          <div role="progressbar" aria-label={d.name} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.floor((d.done / d.bytes) * 100)} className="h-1.5 flex-1 overflow-hidden rounded-full bg-well">
            <div className="h-full origin-left bg-foreground transition-transform duration-500 ease-linear" style={{ transform: `scaleX(${d.done / d.bytes})` }} />
          </div>
          <span className="shrink-0 text-[13px] text-muted-foreground tabular-nums">
            {amount(d.done)} of {amount(d.bytes)} {size.unit}
          </span>
          <Button size="pill-sm" variant="ghost" onClick={() => void Downloads.stop(part).catch(complain)}>
            Cancel
          </Button>
        </div>
      ) : (
        <Button size="pill-sm" variant="secondary" onClick={() => void Downloads.start(part).catch(complain)}>
          <ArrowDownToLine data-icon="inline-start" /> {d.error ? "Try again" : "Download"}, {amount(d.bytes)} {size.unit}
        </Button>
      )}
      <p className="mt-2 max-w-[62ch] text-[13px] leading-snug text-muted-foreground">{makers[part]}</p>
      {d.error && !d.busy && (
        <p role="alert" className="mt-2 text-[13px] leading-snug text-destructive select-text">
          {d.error}
        </p>
      )}
    </div>
  );
}

/** Radix has no empty value, which is the system's own choice here. */
const own = "system";

export function Pick({ label, value, options, onPick, system, note }: { label: string; note?: string; value: string; options: { id: string; name: string }[]; onPick: (id: string) => void; system?: string }) {
  const id = useId();
  const gone = value && !options.some((o) => o.id === value);
  return (
    <Row label={label} note={note} htmlFor={id}>
      <Select value={value || own} onValueChange={(v) => onPick(v === own ? "" : v)}>
        <SelectTrigger id={id} className="w-60 *:data-[slot=select-value]:block *:data-[slot=select-value]:truncate">
          <SelectValue />
        </SelectTrigger>
        <SelectContent position="popper" align="end" className="max-w-80">
          {system && <SelectItem value={own}>{system}</SelectItem>}
          {options.map((o) => (
            <SelectItem key={o.id} value={o.id}>
              {o.name}
            </SelectItem>
          ))}
          {gone && <SelectItem value={value}>{system ? "Not connected" : value}</SelectItem>}
        </SelectContent>
      </Select>
    </Row>
  );
}

function VoicePart({ settings }: { settings: Choices }) {
  const [devices, setDevices] = useState<Devices>({ microphones: [], speakers: [] });
  const blocker = call.use((c) => c.blocker);
  const [speed, setSpeed] = useState(settings.speakSpeed);
  const [phones, rate] = [useId(), useId()];
  useEffect(() => {
    Voice.devices().then((d) => setDevices({ microphones: d.microphones ?? [], speakers: d.speakers ?? [] }), complain);
  }, []);
  return (
    <>
      {blocker && <p className="mb-1 text-sm leading-relaxed select-text">{blocker}</p>}
      <Get part="voice" />
      <p className="text-[13px] leading-snug text-muted-foreground">Your voice is turned into text on this computer. Only the text goes to the tutor.</p>
      <div className="mt-2 divide-y [&>*]:py-5">
        <Row
          label="I wear headphones"
          note={settings.headphones ? "Talk over the tutor to stop it." : "The microphone waits while the tutor speaks. Press Esc to stop it."}
          htmlFor={phones}
        >
          <Switch id={phones} checked={settings.headphones} onCheckedChange={(headphones) => void saveSettings({ headphones })} />
        </Row>
        <Pick label="Microphone" note="The bars in a call move when it hears you." system="The system's choice" value={settings.microphone} options={devices.microphones} onPick={(microphone) => void saveSettings({ microphone })} />
        <Pick label="Speaker" system="The system's choice" value={settings.speaker} options={devices.speakers} onPick={(speaker) => void saveSettings({ speaker })} />
        <Row label="Speaking speed" htmlFor={rate}>
          <span className="flex w-60 items-center gap-3">
            <Slider id={rate} aria-label="Speaking speed" min={0.5} max={2} step={0.1} value={[speed]} onValueChange={([v]) => setSpeed(v!)} onValueCommit={([v]) => void saveSettings({ speakSpeed: v! })} />
            <output className="w-9 text-right text-[13px] text-muted-foreground tabular-nums">{speed.toFixed(1)}×</output>
          </span>
        </Row>
      </div>
    </>
  );
}

const keys = [
  [`${ctrl} Enter`, "Run"],
  [`${ctrl} Shift Enter`, "Check"],
  [`${ctrl} K`, "Find anything"],
  [`${ctrl} N`, "New conversation"],
  [`${ctrl} /`, "Write to the tutor"],
  [`${ctrl} Shift M`, "Choose the tutor"],
  [`${ctrl} Shift E`, "Choose how long it thinks"],
  [`${ctrl} Shift . ,`, "More or less thinking"],
  ["Esc", "Stop the tutor"],
  [`${ctrl} B`, "Sidebar"],
  ["F6", "Next panel"],
] as const;

const windows = navigator.userAgent.includes("Windows");

const title = "mb-1 text-[15px] font-[600] tracking-[-0.006em]";
const part = "mt-6 border-t pt-5 first:mt-2 first:border-0 first:pt-0";

/** The file is made by scripts/notices.ts when the app is built, so there is none while it is being worked on. */
function MadeByOthers() {
  const [text, setText] = useState("");
  const show = async () => {
    const file = await fetch("/THIRD-PARTY-NOTICES.txt").catch(() => null);
    setText(file?.ok && !file.headers.get("content-type")?.includes("html") ? await file.text() : "The list is not in this copy of the app.");
  };
  return (
    <section aria-labelledby="others" className={part}>
      <h3 id="others" className={title}>
        Made by others
      </h3>
      <p className="text-[13px] leading-snug text-muted-foreground">This app is free software under the AGPL-3.0: anybody may use, change and share it. Many parts of it are the work of other people.</p>
      <details onToggle={(e) => e.currentTarget.open && !text && void show()} className="group/more mt-1">
        <summary className="flex w-fit list-none items-center gap-1.5 rounded-md py-1.5 text-[13px] text-muted-foreground hover:text-foreground">
          Their names and licences <ChevronRight className="size-3.5 transition-transform duration-150 group-open/more:rotate-90" />
        </summary>
        <pre tabIndex={0} aria-label="Names and licences" className="mt-1 h-72 overflow-auto rounded-lg border p-3 font-mono text-[12px] leading-snug whitespace-pre-wrap break-words select-text">
          {text}
        </pre>
      </details>
    </section>
  );
}

function ThisApp({ settings }: { settings: Choices }) {
  const again = useId();
  const live = app.use((a) => a.downloads.find((d) => d.id === "live"));
  return (
    <>
      <section aria-labelledby="live" className={part}>
        <div className="flex items-center justify-between gap-6">
          <h3 id="live" className={title}>
            Live help
          </h3>
          <span role="status" className="flex items-center gap-1.5 text-[13px] text-muted-foreground">
            <Light state={live?.ready ? "ready" : live?.busy ? "starting" : "off"} />
            {live?.ready ? "On" : live?.busy ? "On its way" : "Not on this computer yet"}
          </span>
        </div>
        <p className="max-w-[62ch] text-[13px] leading-snug text-muted-foreground">It underlines a mistake while you write, and shows what a function takes. Ctrl Space lists the names you can use. Your code stays on this computer.</p>
        <Get part="live" />
      </section>
      <section aria-labelledby={again} className={cn(part, "flex items-center justify-between gap-6")}>
        <div>
          <h3 id={again} className={title}>
            Look again
          </h3>
          <p className="text-[13px] leading-snug text-muted-foreground">Home offers a few questions of lessons you finished some days ago.</p>
        </div>
        <Switch aria-labelledby={again} checked={settings.lookAgain} onCheckedChange={(lookAgain) => void saveSettings({ lookAgain })} />
      </section>
      <section aria-labelledby="keys" className={part}>
        <h3 id="keys" className={cn(title, "mb-2.5")}>
          Keys
        </h3>
        <dl className="grid grid-cols-[auto_1fr_auto_1fr] items-baseline gap-x-4 gap-y-2.5 text-sm">
          {keys.map(([key, what]) => (
            <Fragment key={key}>
              <dt className="flex gap-1">
                {key.split(" ").map((one) => (
                  <kbd key={one} className="rounded-md border border-input bg-background px-1.5 font-sans text-[12px] leading-5">
                    {one}
                  </kbd>
                ))}
              </dt>
              <dd className="text-muted-foreground">{what}</dd>
            </Fragment>
          ))}
        </dl>
      </section>
      <Programs className={part} />
      <OwnTerminal className={part} heading={title} />
      <Updates className={part} />
      <section aria-labelledby="places" className={part}>
        <h3 id="places" className={title}>
          Folders
        </h3>
        <p className="text-[13px] leading-snug text-muted-foreground">Leave them empty, and the app finds both by itself.</p>
        <Field label="The voice and the local tutor" placeholder={windows ? "C:\\Users\\you\\models" : "/home/you/models"} value={settings.modelsDir} onSave={(modelsDir) => void saveSettings({ modelsDir })} />
        <Field label="The Claude Code program" placeholder={windows ? "C:\\Users\\you\\.local\\bin\\claude.exe" : "/home/you/.local/bin/claude"} value={settings.claudePath} onSave={(claudePath) => void saveSettings({ claudePath })} />
      </section>
      <MadeByOthers />
    </>
  );
}
