# Sockets

A pipe connects two processes with a common parent. A browser and a web server have no common parent, and are often on
different continents. They need a way to find each other first. After that, they do what you know: `read` and `write`
on a descriptor, in a loop. The new part is only the meeting. The end of such a connection is called a **socket**.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## Who calls whom

As with a telephone, the two sides are not equal. One waits beside the phone, and is called the **server**. The other
one calls, and is the **client**. To call, you need a number, and it has two parts:

- the **IP address** says which computer. `127.0.0.1` always means "this one here", and is called the loopback. It
  needs no network, and nobody outside can reach it.
- the **port**, a number up to 65535, says which program on that computer. A web server normally has 443. Those below
  1024 are reserved for the system.

The steps on both sides:

```
server                                client
socket   get a descriptor             socket
bind     take an address and port
listen   be ready for calls
accept   wait for one    ◀─────────── connect
read ◀──────────────────────────────▶ write
write                                 read
close                                 close
```

The transport between them is called TCP. It makes sure that all bytes arrive, once and in the right order, or that
you get an error.

## Both in one program

Normally these are two programs. Here a child plays the client, so that you can run it with one click.

```c run
#include <arpa/inet.h>
#include <netinet/in.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/wait.h>
#include <unistd.h>

static void fail(const char *what) {
    perror(what);
    exit(1);
}

static void client(const struct sockaddr_in *address) {
    int server = socket(AF_INET, SOCK_STREAM, 0);
    const struct sockaddr *to = (const struct sockaddr *)address;
    if (server == -1 || connect(server, to, sizeof *address) == -1) {
        fail("connect");
    }
    const char *question = "is anybody there?";
    if (write(server, question, strlen(question)) == -1) {
        fail("write");
    }
    close(server);
}

int main(void) {
    int listener = socket(AF_INET, SOCK_STREAM, 0);
    if (listener == -1) {
        fail("socket");
    }
    struct sockaddr_in address = {0};
    address.sin_family = AF_INET;
    address.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    address.sin_port = htons(0);
    if (bind(listener, (struct sockaddr *)&address, sizeof address) == -1
            || listen(listener, 16) == -1) {
        fail("bind");
    }
    socklen_t size = sizeof address;
    if (getsockname(listener, (struct sockaddr *)&address, &size) == -1) {
        fail("getsockname");
    }

    pid_t child = fork();
    if (child == -1) {
        fail("fork");
    }
    if (child == 0) {
        client(&address);
        _exit(0);
    }

    int caller = accept(listener, NULL, NULL);
    if (caller == -1) {
        fail("accept");
    }
    char buffer[100];
    ssize_t count = 0;
    while ((count = read(caller, buffer, sizeof buffer)) > 0) {
        printf("%.*s", (int)count, buffer);
    }
    printf("\nthe caller has hung up\n");
    close(caller);
    close(listener);
    waitpid(child, NULL, 0);
    return 0;
}
```

```output
is anybody there?
the caller has hung up
```

It is long, but most of it is always the same. Go through the parts once.

`socket(AF_INET, SOCK_STREAM, 0)` asks for a socket for internet addresses, and for a stream of bytes, which is TCP.
You get a descriptor, from the same table as your files.

`struct sockaddr_in` is the address. `htonl` and `htons` turn numbers into the byte order that is agreed for networks.
The next lesson explains that. Forget `htons`, and you listen on a strange port without any error. The cast to
`struct sockaddr *` is there because `bind` accepts addresses of many families, and was made before C had `void *`.

Port **0** means: give me any free one. `getsockname` then tells which it is. That is practical for tests, since two
of them can run at the same time. A real server takes a fixed port, or nobody would find it.

`listen` tells the system to accept calls. The 16 is how many callers may wait in line while you are busy.

`accept` waits for a call. And now the important part: it returns a **new descriptor**, only for this caller. The
`listener` goes on listening. One listener and a hundred callers are 101 descriptors. You talk to `caller` and never
to `listener`.

The client could connect although `accept` had not been called yet. From `listen` on, the system answers the phone and
lets the caller wait. That is why the program listens **before** the `fork`.

`%.*s` prints a text of a given length. What `read` delivers has no ending zero.

## Hanging up

The end works as with a pipe. When one side closes, the other one's `read` returns 0. But a socket goes in two
directions. A client often wants to say "that was my whole question, now I am listening". Closing would take away its
ears as well. So there is

```c
shutdown(server, SHUT_WR);   // I will write nothing more, but I still read
```

If both sides read and each waits for the other to begin or to end, nothing ever happens. It is the deadlock from the
pipes. So two programs need an agreement about who speaks when, and how one knows that a message is complete. Such an
agreement is a **protocol**, and is the subject of the next lesson.

## Nobody there

```c run
#include <arpa/inet.h>
#include <errno.h>
#include <netinet/in.h>
#include <stdio.h>
#include <string.h>
#include <sys/socket.h>
#include <unistd.h>

int main(void) {
    struct sockaddr_in address = {0};
    address.sin_family = AF_INET;
    address.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    address.sin_port = htons(1);

    int server = socket(AF_INET, SOCK_STREAM, 0);
    if (connect(server, (struct sockaddr *)&address,
            sizeof address) == -1) {
        printf("connect: %s\n", strerror(errno));
    }
    close(server);
    return 0;
}
```

```output
connect: Connection refused
```

These are the errors that you will meet:

| Message | Meaning |
| --- | --- |
| `Connection refused` | the computer is there, but no program listens on this port |
| `Connection timed out` | no answer at all. Wrong address, or something in between blocks it |
| `Address already in use` | from `bind`: another program has the port, or your own server from a moment ago |
| `Broken pipe`, or the program just ends | you wrote to somebody who has hung up. See `SIGPIPE` |

The third one appears when you stop your server and start it again at once. The system keeps the port for about a
minute, in case bytes are still on their way. Servers therefore say this before `bind`:

```c
int yes = 1;
setsockopt(listener, SOL_SOCKET, SO_REUSEADDR, &yes, sizeof yes);
```

## By hand

The tool `nc` is a client and a server for your fingers. `nc -l 127.0.0.1 7000` listens in one terminal,
`nc 127.0.0.1 7000` calls it from another. What you type on one side appears on the other. When your server does
something strange, call it with `nc` and look at what it really says. `ss -tlnp` lists who is listening on which port.

## Remember

- Server: `socket`, `bind`, `listen`, `accept`. Client: `socket`, `connect`. Then both `read` and `write`.
- `accept` returns a new descriptor for each caller. The listener stays.
- `127.0.0.1` is this computer. Port 0 is any free one, and `getsockname` tells which.
- `read` returns 0 when the other side has hung up. `shutdown(fd, SHUT_WR)` ends only your half.
- `Connection refused` means that nobody listens there.
