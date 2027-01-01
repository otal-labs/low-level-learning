import { useEffect, useState } from "react";

const group = 20;

/** The count after this one, and no end to it once all are there: what is asked later must not take the first ones away again. */
export const more = (count: number, all: number) => (count + group >= all ? Infinity : count + group);

/** How many of the messages before the last question are on the page. Hundreds at once would hold it up for a second, so they come in
 * groups right after the last ones. */
export function useEarlier(id: string, all: number) {
  const [now, setNow] = useState({ id, count: 0 });
  const count = now.id === id ? now.count : 0;
  useEffect(() => {
    if (count >= all) return;
    const timer = setTimeout(() => setNow({ id, count: more(count, all) }));
    return () => clearTimeout(timer);
  }, [id, count, all]);
  return count;
}
