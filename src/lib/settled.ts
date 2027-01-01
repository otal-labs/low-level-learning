/** Does something at once, and when it is wanted again and again, such as for each move of a handle, only once more after the last time. */
export function settled(act: () => void, quiet = 120) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let more = false;
  const call = () => {
    if (timer === undefined) act();
    else more = true;
    clearTimeout(timer);
    timer = setTimeout(() => {
      timer = undefined;
      if (more) act();
      more = false;
    }, quiet);
  };
  call.cancel = () => clearTimeout(timer);
  return call;
}
