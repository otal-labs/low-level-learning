import assert from "node:assert/strict";
import { test } from "node:test";
import type { Message, ProviderStatus } from "../mygo";
import { changesOf, effortFor, effortsOf, elsewhere, offered, pressed, takesAlong, whyNot } from "./switching";

const tutor = (id: ProviderStatus["id"], names: string[], more: Partial<ProviderStatus> = {}): ProviderStatus => ({
  id, name: id, state: "ready", detail: "", leaves: id !== "local", keySaved: false, unfit: false, efforts: [], models: names.map((by) => ({ id: by, name: by, by })), ...more,
});
const local = tutor("local", ["Local tutor"]);
const claude = tutor("claude", ["Opus", "Sonnet"]);
const api = tutor("anthropic", ["Opus (API)"]);

let ids = 0;
const ask = (provider: string): Message => ({ id: `q${++ids}`, role: "learner", text: "why?", at: "", spoken: false, error: "", provider, blocks: [] });
const say = (provider: string, text = "so"): Message => ({ ...ask(provider), role: "tutor", text, error: text ? "" : "It is not signed in." });

test("a number picks the model that stands beside it, and tutors that are not ready have none", () => {
  const key = (key: string, more = {}) => pressed({ key, ctrlKey: true, metaKey: false, shiftKey: false, ...more }, offered([{ ...local, unfit: true }, claude, api], ""));
  assert.deepEqual(key("1"), { pick: { provider: "claude", model: "Opus", effort: "" } });
  assert.deepEqual(key("2"), { pick: { provider: "claude", model: "Sonnet", effort: "" } });
  assert.equal(key("3"), null);
  assert.equal(key("1", { ctrlKey: false }), null);
  assert.deepEqual(key("ArrowUp", { shiftKey: true }), { step: -1 });
  assert.equal(key("M", { shiftKey: true }), "close");
});

test("a model that has to be downloaded is no failure to try again", () => {
  const failed = { ...local, state: "failed" as const, detail: "The card is full." };
  assert.equal(whyNot(failed, "is not on this computer yet"), "Its model is not on this computer yet");
  assert.equal(whyNot(failed, ""), "The card is full.");
});

test("each tutor keeps its own way to think", () => {
  const last = { claudeEffort: "high", localEffort: "off" } as const;
  assert.equal(effortFor("claude", "max", null, last), "max");
  assert.equal(effortFor("local", "max", null, last), "off");
  assert.equal(effortFor("claude", "off", null, last), "high");
  // A model server with levels, also after the plain "on", and the app's own model after a level.
  assert.deepEqual(effortsOf("local", ["low", "high", "xhigh"]).map(([, name]) => name), ["Off", "Low", "High", "Extra High"]);
  assert.equal(effortFor("local", "low", ["low", "high"], last), "low");
  assert.equal(effortFor("local", "on", ["low", "high"]), "high");
  assert.equal(effortFor("local", "low", null), "on");
  // Conversations and settings from before the local tutor could think.
  assert.equal(effortFor("local", ""), "on");
  assert.equal(effortFor("anthropic", ""), "medium");
});

test("a line stands where the questions went to somebody else", () => {
  const told = (messages: Message[]) => messages.flatMap((m, i) => (changesOf(messages).changes[m.id] ? [`${i}: ${Object.values(changesOf(messages).changes[m.id]!).join(" to ")}`] : []));
  assert.deepEqual(told([ask("Local tutor"), say("Local tutor"), ask("Opus"), say("Opus"), ask("Opus"), say("Opus"), ask("Local tutor")]), ["2: Local tutor to Opus", "6: Opus to Local tutor"]);
  // From before questions had a name, and with nobody answering one of them.
  assert.deepEqual(told([ask(""), say("Opus"), ask(""), ask(""), say("Sonnet")]), ["3: Opus to Sonnet"]);
  // Answered again by another one.
  assert.deepEqual(told([ask("Opus"), say("Opus"), ask("Opus"), say("Sonnet")]), ["2: Opus to Sonnet"]);
});

test("it says that a conversation leaves the computer as long as it was not sent", () => {
  const leaves = (messages: Message[], to = claude) => takesAlong(messages, to, [local, claude, api]);
  const here = [ask("Local tutor"), say("Local tutor")];
  assert.equal(leaves([]), false);
  assert.equal(leaves(here), true);
  assert.equal(leaves(here, local), false);
  assert.equal(leaves([ask("Local tutor")]), true); // stopped before a word of the answer
  assert.equal(leaves([...here, ask("Opus"), say("Opus", "")]), true); // nothing was sent
  assert.equal(leaves([...here, ask("Opus"), say("Opus")]), false);
  assert.equal(leaves([...here, ask("Opus"), say("Opus"), ...here]), true);
  // From before it was kept who was asked, or from somebody this version does not know.
  assert.equal(leaves([ask(""), say("Opus"), ask("")]), true);
  assert.equal(leaves([ask(""), say("")].map((m) => ({ ...m, text: "so" }))), true);
  assert.equal(leaves([ask(""), say("Opus")]), false);
});

test("a model on another computer is not on this one", () => {
  for (const address of ["", "http://127.0.0.1:8080", "localhost:8080", "http://[::1]:80/"]) assert.equal(elsewhere(address), "");
  assert.equal(elsewhere("http://192.168.1.5:8080"), "192.168.1.5");
  assert.equal(elsewhere("https://Models.example.com/v1"), "models.example.com");
  assert.equal(elsewhere("http://127.0.0.1.example.com"), "127.0.0.1.example.com");
});
