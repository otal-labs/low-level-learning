import { type Call, events, Voice } from "../mygo";
import { app, complain } from "../lib/app";
import { store, words } from "../lib/store";
import { asksIn, beginWith, openThread, chats, threadToUse } from "../chat/threads";
import { choiceIn } from "../chat/tutors";

export const call = store<{ now: Call; blocker: string }>({
  now: { state: "off", threadId: "", muted: false, hearing: "", saying: "", writing: [], error: "", startedAt: 0 },
  blocker: "",
});

export const inCall = (state: Call["state"]) => state !== "off" && state !== "failed";

export async function startCall() {
  const who = choiceIn(asksIn());
  if (!who) return;
  try {
    const id = await threadToUse();
    call.set(({ now }) => ({ now: { ...now, state: "starting", threadId: id, error: "" } }));
    if (chats.get().current === id) await openThread(id);
    beginWith(id, who);
    await Voice.start(id, who);
  } catch (err) {
    call.set(({ now }) => ({ now: { ...now, state: "failed", error: words(err) } }));
  }
}

export const endCall = () => {
  // One that failed is over already, and only its message has to go.
  if (call.get().now.state === "failed") call.set(({ now }) => ({ now: { ...now, state: "off", error: "" } }));
  // The button goes away with the call, and the keys with it.
  document.getElementById("message")?.focus({ preventScroll: true });
  Voice.end().catch(complain);
};
export const hush = () => void Voice.hush().catch(complain);
export const mute = (muted: boolean) => void Voice.mute(muted).catch(complain);

export function watchCall() {
  Voice.now().then((now) => call.set({ now }), complain);
  const look = () => Voice.blocker().then((blocker) => call.set({ blocker }), complain);
  void look();
  let ready = false;
  app.on(() => {
    const now = !!app.get().downloads.find((d) => d.id === "voice")?.ready;
    if (now !== ready) void look();
    ready = now;
  });
  events.callChanged.on((now) => call.set({ now }));
}
