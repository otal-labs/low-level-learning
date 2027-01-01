/** Where in the lesson, the code, the terminal or the chat the keys were last. */
let last: HTMLElement | null = null;

export function watchFocus() {
  addEventListener("focusin", ({ target }) => {
    if (target instanceof HTMLElement && target.closest("[data-part]")) last = target;
  });
}

/** What had the keys is gone: a menu or the search was closed, or a tab was moved. What somebody was writing goes on. */
export function giveBack() {
  if (document.activeElement && document.activeElement !== document.body) return;
  const back = last?.isConnected && last.offsetParent ? last : document.querySelector<HTMLElement>(".dock [role=tab][aria-selected=true]");
  back?.focus({ preventScroll: true, focusVisible: false } as FocusOptions);
}

/** For a menu or a dialog that closes. The button it came from would show its hint when it gets the keys. */
export const onCloseAutoFocus = (e: Event) => {
  e.preventDefault();
  setTimeout(giveBack);
};
