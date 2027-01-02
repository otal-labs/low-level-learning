# Many clients

Your web server serves one guest after the other. Then somebody connects and says nothing. Perhaps their train is in a
tunnel. The server sits in `read` and waits for them, and a hundred others wait behind. The processor has nothing to
do, and still nobody is served. Almost everything that a server does is waiting. The question of this lesson is how to
wait for many at once.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## Three ways

| Way | Good | Bad |
| --- | --- | --- |
| a process for each guest | simple, and a crash hits only one | a lot of memory and time for each, and they share nothing |
| a thread for each guest | simple too, and shared data | some memory for each, and everything that is shared needs a lock |
| one thread, and a list of guests | thousands at once, no locks | you have to turn your program inside out |

With `fork`, you know the first already: the parent accepts, and the child serves this guest and ends. For ten guests
that is a good solution, and it was how web servers worked for years. The third way is the one that the large servers
take, and also every program with a window on the screen. It rests on one function.

## Ask who is ready

`poll` gets a list of descriptors and waits until **at least one** of them has something for you.

```c run
#include <poll.h>
#include <stdio.h>
#include <sys/socket.h>
#include <unistd.h>

int main(void) {
    int guests[3];
    struct pollfd waiting[3];
    for (int i = 0; i < 3; i++) {
        int ends[2];
        if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
            perror("socketpair");
            return 1;
        }
        guests[i] = ends[0];
        waiting[i] = (struct pollfd){.fd = ends[1], .events = POLLIN};
    }

    if (write(guests[1], "a table for two", 15) == -1) {
        return 1;
    }
    close(guests[2]);

    int ready = poll(waiting, 3, -1);
    printf("%d are ready\n", ready);
    for (int i = 0; i < 3; i++) {
        if (waiting[i].revents == 0) {
            printf("guest %d is silent\n", i);
            continue;
        }
        char buffer[100];
        ssize_t count = read(waiting[i].fd, buffer, sizeof buffer);
        if (count > 0) {
            printf("guest %d says: %.*s\n", i, (int)count, buffer);
        } else {
            printf("guest %d has left\n", i);
        }
    }

    close(guests[0]);
    close(guests[1]);
    for (int i = 0; i < 3; i++) {
        close(waiting[i].fd);
    }
    return 0;
}
```

```output
2 are ready
guest 0 is silent
guest 1 says: a table for two
guest 2 has left
```

Each `struct pollfd` has three members. `fd` is what you are asking about. `events` is what you want to know: `POLLIN`
means "something to read", `POLLOUT` means "room to write". `revents` is the answer, filled in by the system. It is 0
when nothing has happened there.

The last argument is the patience in milliseconds: -1 is forever, and 0 means "only look, do not wait". `poll` returns
how many are ready, 0 when the time is up, and -1 for an error, which includes `EINTR` after a signal.

Guest 2 has hung up, and that counts as ready. A `read` will not wait, it will return 0 at once. So a departure needs
no special case: read, and look at the result. You may also find `POLLHUP` in `revents`. Test for `revents != 0` and
you do not miss it.

Notice what the program does **not** do. It never calls `read` on a guest who is silent. So it can never get stuck.

## The loop

A server around `poll` has always the same shape, and it is called an **event loop**:

```
the list: the listener and all guests

for ever
    poll(list)                         the only place where the program waits
    is the listener ready?  ─▶ accept, and add the guest to the list
    for each guest that is ready
        read once
        0 or -1?   ─▶ close, and take them off the list
        otherwise  ─▶ deal with what has come, and go on
```

A new call makes the **listener** ready, so `accept` does not wait either. The listener simply stands in the same list
as the others.

## Half a sentence

Now for the price. When you served one guest, you could loop until the message was complete. That is no longer
allowed: the loop would wait, and everybody with it. You read **once**, get perhaps half of a line, and must go back
to `poll`. So where does the half stay until the rest arrives?

With the guest. Each one gets a struct with everything you need to remember:

```c
struct guest {
    int fd;
    char line[200];   // what has come so far
    int length;
};
```

On each arrival: put the bytes behind those that you have. Is there a complete line in it now? Then deal with it, and
keep what comes behind it, since there may already be the beginning of the next one, or two whole lines at once. This
is the state machine that you know. The variables that used to live in a function during the loop have moved into a
struct, and that is what "turning the program inside out" means.

## Writing can wait, too

`write` to a guest who does not read fills the buffers of the system at some point. Then `write` waits, and one slow
guest has stopped the whole server again. Therefore you make the descriptors **non-blocking**:

```c
int flags = fcntl(fd, F_GETFL);
fcntl(fd, F_SETFL, flags | O_NONBLOCK);
```

From now on, no `read` and no `write` on it waits. If nothing is possible at the moment, it returns -1 and `errno` is
`EAGAIN`, "try again". Here it is with a guest who never reads:

```c run
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <sys/socket.h>
#include <unistd.h>

int main(void) {
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        perror("socketpair");
        return 1;
    }
    int flags = fcntl(ends[1], F_GETFL);
    if (flags == -1 || fcntl(ends[1], F_SETFL, flags | O_NONBLOCK) == -1) {
        perror("fcntl");
        return 1;
    }
    char news[1000] = "";
    int sent = 0;
    while (write(ends[1], news, sizeof news) > 0) {
        sent++;
    }
    printf("some were sent: %s\n", sent > 0 ? "yes" : "no");
    printf("then it was full: %s\n", errno == EAGAIN ? "yes" : "no");
    close(ends[0]);
    close(ends[1]);
    return 0;
}
```

```output
some were sent: yes
then it was full: yes
```

A complete server then keeps a second buffer for each guest, with what could not be sent yet. As long as it is not
empty, it asks `poll` for `POLLOUT` as well, and goes on writing when there is room. Do **not** ask for `POLLOUT` when
you have nothing to say. There is nearly always room, so `poll` would return at once, and the loop would run at full
speed for nothing. If your server uses a whole processor while nobody does anything, this is the first thing to check.

For guests who do not read for a long time there should be a limit, too. If their buffer grows beyond it, hang up.

## What may not happen in the loop

Everything runs in one thread, one piece after the other. That is why you need no locks: while you deal with guest 5,
nobody else changes your data. But it also means that everybody waits while you calculate for two seconds, or read a
large file, or call `sleep`. In an event loop, every piece of work has to be short. What takes long goes to another
thread or process, which reports back through a pipe. The reading end of that pipe is a descriptor, so it simply joins
the list.

`poll` hands over the whole list each time. With ten thousand guests, that is felt. Linux has `epoll` for it, where
the system keeps the list, and macOS has `kqueue`. The shape of the loop stays the same.

## Remember

- Most of a server's time is waiting. `poll` waits for many descriptors at once, in one place.
- `POLLIN` for reading, `POLLOUT` only while you have something left to send. A hang-up counts as ready, and `read`
  returns 0.
- Read once for each event. What is incomplete stays in a struct that belongs to the guest.
- `O_NONBLOCK` and `EAGAIN`: a slow guest must not stop a `write` either.
- No long work in the loop.
