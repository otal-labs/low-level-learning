import { useState } from "react";
import { app, complain } from "../lib/app";
import { remember, remembered } from "../lib/store";
import { Downloads } from "../mygo";

const way = "rounded-md underline decoration-ring/60 underline-offset-4 hover:text-foreground";

/** Live help is a download, and a build that failed is the first moment somebody has a use for it. It is offered until they take it or say no. */
export function OfferLive() {
  const live = app.use((a) => a.downloads.find((d) => d.id === "live"));
  const [no, setNo] = useState(() => remembered("live help") === "no");
  if (!live || live.ready || no) return null;
  const size = Math.round(live.bytes / 1e6);
  return (
    <p role="status" className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 border-t pt-3 text-[13px] text-muted-foreground">
      {live.busy ? (
        <span className="tabular-nums">Live help is on its way: {Math.round(live.done / 1e6)} of {size} MB</span>
      ) : (
        <>
          <span>
            {live.error || "See mistakes while you type:"}{" "}
            <button type="button" onClick={() => void Downloads.start("live").catch(complain)} className={way}>
              {live.error ? "Try again" : `get it (${size} MB)`}
            </button>
          </span>
          <button type="button" onClick={() => (remember("live help", "no"), setNo(true))} className={way}>
            Not now
          </button>
        </>
      )}
    </p>
  );
}
