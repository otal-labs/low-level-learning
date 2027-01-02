# Signals

A program copies a thousand files. After three hundred, somebody presses Ctrl and C. The program is gone in the middle
of a line, a half-written file stays behind, and the summary was never printed. You would like to hear about it before
you die: finish this file, print the summary, leave.

What Ctrl and C sends is a **signal**: a small number that the system delivers to a process at any moment, whatever it
is doing.

| Signal | When | What happens if you do nothing |
| --- | --- | --- |
| `SIGINT` | Ctrl and C | the process ends |
| `SIGTERM` | `kill 1234`, shutting down | the process ends |
| `SIGKILL` | `kill -9 1234` | it ends. Nobody can prevent it |
| `SIGSEGV` | access to memory that is not yours | it ends |
| `SIGPIPE` | writing to a pipe that nobody reads | it ends |
| `SIGCHLD` | a child has ended | nothing |

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## Catch one

You can give a function to the system and say: when this signal comes, call that. It is a callback, like the one for
`qsort`, only that you do not know when it will be called.

```c run
#include <signal.h>
#include <stdio.h>
#include <string.h>

static volatile sig_atomic_t stop = 0;

static void on_stop(int signal) {
    (void)signal;
    stop = 1;
}

int main(void) {
    struct sigaction action;
    memset(&action, 0, sizeof action);
    action.sa_handler = on_stop;
    if (sigaction(SIGINT, &action, NULL) == -1) {
        perror("sigaction");
        return 1;
    }

    int copied = 0;
    while (!stop && copied < 1000) {
        copied++;
        if (copied == 300) {
            raise(SIGINT); // as if somebody pressed Ctrl and C now
        }
    }
    printf("stopped after %d files\n", copied);
    return 0;
}
```

```output
stopped after 300 files
```

`sigaction` connects the signal with the function. The struct has other members, so it is set to zero first. `raise`
sends a signal to yourself, which is handy for trying this out. Take that line away, add `sleep(1);` from `<unistd.h>`
to the loop, and press Ctrl and C yourself.

You will also find the older function `signal(SIGINT, on_stop)`. Its details differ between systems. Prefer
`sigaction`.

## Hardly anything is allowed in there

The function does one thing: it sets a variable. That is no poverty of imagination. It is the only thing that is
always right.

A signal arrives between any two instructions. Imagine that `main` is in the middle of `printf`, which has just begun
to change its buffer. Now the signal comes, and the handler calls `printf` as well. The second one finds the buffer
half changed. Or `main` is inside of `malloc`, has locked its lists, and the handler calls `malloc`, which waits for
the lock, forever. Both work a thousand times in your tests.

So a handler may only call functions that are **async-signal-safe**. `write` and `_exit` are, `printf`, `malloc`,
`exit` and almost everything else are not. (The list is in `man 7 signal-safety`.) The simple way is the one above:
**set a flag, and let the main loop do the work.**

The type of the flag says two things. `sig_atomic_t` is an integer that is written in one step, so nobody sees half of
it. And `volatile` tells the compiler that the variable can change without any code in the loop doing it. Without
that, it may read `stop` once, see 0, and leave the question out of the loop. (For threads `volatile` is not enough.
They get their own lesson.)

## The interrupted wait

Often a program is not calculating but waiting, in a `read` for example. What then? The system calls your handler, and
afterwards `read` returns -1, with `errno` set to `EINTR`, for "interrupted". Nothing is wrong. The program was only
woken up, so that it can look at its flag:

```c run
#include <errno.h>
#include <signal.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

static volatile sig_atomic_t rang = 0;

static void on_alarm(int signal) {
    (void)signal;
    rang = 1;
}

int main(void) {
    struct sigaction action;
    memset(&action, 0, sizeof action);
    action.sa_handler = on_alarm;
    sigaction(SIGALRM, &action, NULL);

    int ends[2];
    if (pipe(ends) == -1) {
        perror("pipe");
        return 1;
    }
    alarm(1);
    char byte = 0;
    ssize_t count = read(ends[0], &byte, 1); // nobody will ever write
    if (count == -1 && errno == EINTR) {
        printf("woken up, and the alarm rang: %d\n", rang);
    }
    close(ends[0]);
    close(ends[1]);
    return 0;
}
```

```output
woken up, and the alarm rang: 1
```

`alarm(1)` asks for a `SIGALRM` in one second. The pipe has nothing in it, so without the signal this `read` would
wait forever.

The flag `SA_RESTART` in `action.sa_flags` changes this: then the system calls are simply continued after the handler.
That is comfortable for a signal like `SIGCHLD` that should not disturb anybody, and wrong for one that should stop
the program, since the loop would never get to look at the flag. If you do not set it, every loop around `read` and
`write` has to know `EINTR`:

```c
if (count == -1 && errno == EINTR) {
    continue;            // or leave the loop, if the flag is set
}
```

## Ignoring, and the end

`action.sa_handler = SIG_IGN` ignores a signal, and `SIG_DFL` brings the normal behaviour back. Servers ignore
`SIGPIPE`. Otherwise, a single client that hangs up in the middle of an answer kills the whole server. With it
ignored, `write` returns -1 and `errno` is `EPIPE`, and you can deal with this one client.

Leave `SIGSEGV` alone. When a handler for it returns, the broken instruction only runs again, and to ignore it does
not help: Linux ends the program all the same. It means that your memory is not in order, and nothing sensible can be
done with that. Let it die, and use the core dump.

`SIGKILL` cannot be caught or ignored, so nothing can be cleaned up. Therefore the polite way to stop a program is
`kill`, which sends `SIGTERM`, then a few seconds of patience, and `kill -9` only when it does not react. Your
programs should deserve that patience: treat `SIGTERM` like `SIGINT`, finish the current piece of work, save, and
leave.

## Two at once

Signals are not counted. If a `SIGCHLD` arrives while another one is waiting to be delivered, there is still only one.
So a flag says "at least once", never "twice". A program that waits for children therefore asks in a loop after each
`SIGCHLD`, with `waitpid(-1, &status, WNOHANG)`, until no more ended child is left.

## Remember

- A signal can arrive between any two instructions. `sigaction` with a zeroed struct connects it with a function.
- In the handler, set a `volatile sig_atomic_t` flag and nothing more. No `printf`, no `malloc`.
- A waiting `read` returns -1 with `EINTR` after a signal. That is no error.
- `SIGINT` and `SIGTERM`: finish the piece, clean up, leave. `SIGKILL` cannot be caught.
- Signals are not counted. A server ignores `SIGPIPE`.
