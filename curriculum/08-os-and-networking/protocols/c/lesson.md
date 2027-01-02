# Protocols

You send "left" and then "right" over a socket, with two calls of `write`. On the other side, one `read` returns
`leftright`. Or `le`. Or `left`, on ninety-nine days, and `leftri` on the hundredth, when the network is busy. Nothing
is broken. TCP promises that the bytes arrive in order. It never heard of your messages. The two sides have to agree
on where one ends and what is in it, and such an agreement is a **protocol**.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## The borders are gone

See it for yourself. `socketpair` makes two connected sockets at once, without addresses, which is handy for trying
things out.

```c run
#include <stdio.h>
#include <sys/socket.h>
#include <unistd.h>

int main(void) {
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        perror("socketpair");
        return 1;
    }
    if (write(ends[0], "left", 4) != 4 || write(ends[0], "right", 5) != 5) {
        return 1;
    }
    char buffer[100];
    ssize_t count = read(ends[1], buffer, sizeof buffer);
    printf("%zd bytes: %.*s\n", count, (int)count, buffer);
    close(ends[0]);
    close(ends[1]);
    return 0;
}
```

```output
9 bytes: leftright
```

There are two usual ways to mark the end of a message:

- **A special character**, such as a line end. It is easy to read for people, and many old protocols do it. But the
  character may not appear inside of a message.
- **The length first.** Say "5", and then send 5 bytes. Any content is possible, and the receiver knows how much is
  coming.

This lesson takes the second way. Putting a message into such a wrapper is called **framing**.

## Exactly n bytes

If you know that 5 bytes are coming, you want 5, and not "some". So everything rests on this function:

```c
// Reads exactly size bytes. Returns 1, or 0 if the stream ends before the
// first byte, or -1 for an error or an end in the middle.
static int read_exactly(int fd, void *data, size_t size) {
    char *place = data;
    size_t have = 0;
    while (have < size) {
        ssize_t count = read(fd, place + have, size - have);
        if (count == -1 && errno == EINTR) {
            continue;
        }
        if (count <= 0) {
            return count == 0 && have == 0 ? 0 : -1;
        }
        have += (size_t)count;
    }
    return 1;
}
```

Look at the arguments of `read`: where the next bytes go, and how many are still missing. The end of the stream can be
good or bad. Between two messages, it is a normal goodbye. In the middle of one, something has been cut off, and you
must not use the half.

## Which byte comes first?

The length is a number, say 1000. In memory, an `int` consists of four bytes. In which order?

```c run
#include <arpa/inet.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>

static void show(const char *name, uint32_t value) {
    unsigned char bytes[4];
    memcpy(bytes, &value, sizeof bytes);
    printf("%-8s %02x %02x %02x %02x\n", name, bytes[0], bytes[1],
        bytes[2], bytes[3]);
}

int main(void) {
    show("memory", 1000);
    show("network", htonl(1000));
    return 0;
}
```

```output
memory   e8 03 00 00
network  00 00 03 e8
```

1000 is `3e8` in hexadecimal. This processor puts the small end first: `e8`, then `03`. That is called **little
endian**. Others begin with the large end, as people do when they write numbers. If you send your four bytes as they
are, and the other side reads them the other way round, 1000 becomes 3892510720.

So there is an agreement: in networks, the large end comes first. `htonl` means "host to network, long", for 32 bits,
and `ntohl` is the way back. `htons` and `ntohs` do 16 bits. On a computer that has the large end first anyway, they
do nothing. So you always write them, and never ask which kind of computer you are on.

Another way needs no special function and works for every size. Say which byte you mean:

```c
bytes[0] = (unsigned char)(value >> 24);
bytes[1] = (unsigned char)(value >> 16);
bytes[2] = (unsigned char)(value >> 8);
bytes[3] = (unsigned char)value;
```

## Do not send a struct

It is tempting:

```c
struct message { char kind; int length; };
write(fd, &m, sizeof m);
```

The struct has 8 bytes, and three of them are padding, with whatever was in memory. That may be a piece of a password.
Another compiler may arrange it in another way, and the order of the bytes is that of your processor. Write each
member by itself, in an order that you decide: one byte for the kind, four for the length, then the content.

```memory
{"areas": [
  {"row": true, "cells": [
    {"label": "kind", "value": "'t'", "bytes": 1},
    {"label": "length", "value": "00 00 00 05", "bytes": 4},
    {"label": "content", "value": "h e l l o", "bytes": 5}], "note": "1 byte, 4 bytes, and as many bytes as the length says"}
]}
```

Real protocols put a version into the first message as well. The day will come when you want to change something, and
both sides must be able to notice it.

## Trust no length

The length comes from outside. Your partner may have a bug, or may not be your partner. What does this do if the four
bytes are `ff ff ff ff`?

```c
uint32_t length = ntohl(header);
char *text = malloc(length + 1);
read_exactly(fd, text, length);
```

`length + 1` is calculated with 32 bits, and gives 0. `malloc(0)` returns a tiny piece, and then up to four gigabytes
are written into it, all of them chosen by the sender. Mistakes of exactly this kind are behind many of the well-known
break-ins.

The repair is one line, **before** the length is used for anything: decide how large a message may be, and refuse
everything else.

```c
if (length > MAX_MESSAGE) {
    return -1;      // and close the connection
}
```

Do not try to go on after such an error. If the length is wrong, you no longer know where the next message begins.

The rule is wider than lengths. Everything that comes from outside is a claim: the kind may be one that does not
exist, a text may contain a zero in the middle, a number may be negative. Check it once, at the border, and work with
clean values inside.

## Remember

- TCP is a stream of bytes. One `write` is not one `read`. Mark where messages end, by a character or by a length in
  front.
- `read_exactly` loops until it has all bytes. An end between messages is a goodbye, an end inside of one is an error.
- Numbers travel with the large end first: `htonl`, `ntohl`, or shifts.
- Send members one by one, never a struct as it lies in memory.
- Check each length and each kind before you use it. After a broken message, hang up.
