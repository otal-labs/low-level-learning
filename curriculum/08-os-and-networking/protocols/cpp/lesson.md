# Protocols

You send "left" and then "right" over a socket, in two steps. On the other side, one `read` returns `leftright`. Or
`le`. Or `left`, on ninety-nine days, and `leftri` on the hundredth, when the network is busy. Nothing is broken. TCP
promises that the bytes arrive in order. It never heard of your messages. The two sides have to agree on where one
ends and what is in it, and such an agreement is a **protocol**.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## The borders are gone

See it for yourself. `socketpair` makes two connected sockets at once, without addresses, which is handy for trying
things out.

```cpp run
#include <iostream>
#include <string_view>
#include <sys/socket.h>
#include <unistd.h>

int main() {
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        return 1;
    }
    for (std::string_view word : {"left", "right"}) {
        if (write(ends[0], word.data(), word.size()) == -1) {
            return 1;
        }
    }
    char buffer[100];
    ssize_t count = read(ends[1], buffer, sizeof buffer);
    std::cout << count << " bytes: "
              << std::string_view(buffer, static_cast<std::size_t>(count))
              << "\n";
    close(ends[0]);
    close(ends[1]);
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

```cpp
// Fills data completely. Returns false if the stream ends before the first
// byte.
// Throws a CutOff if it ends in the middle.
bool read_exactly(int fd, std::span<unsigned char> data) {
    std::size_t have = 0;
    while (have < data.size()) {
        ssize_t count = read(fd, data.data() + have, data.size() - have);
        if (count == -1 && errno == EINTR) {
            continue;
        }
        if (count == 0 && have == 0) {
            return false;
        }
        if (count <= 0) {
            throw CutOff();
        }
        have += static_cast<std::size_t>(count);
    }
    return true;
}
```

Look at the arguments of `read`: where the next bytes go, and how many are still missing. (`EINTR` means that a signal
interrupted the call. Then you try again.) The end of the stream can be good or bad. Between two messages, it is a
normal goodbye. In the middle of one, something has been cut off, and you must not use the half. The return value and
the exception keep these two apart, so that a caller cannot mix them up.

## Which byte comes first?

The length is a number, say 1000. In memory, an `int` consists of four bytes. In which order?

```cpp run
#include <arpa/inet.h>
#include <array>
#include <bit>
#include <cstdint>
#include <iomanip>
#include <iostream>

void show(const char* name, std::uint32_t value) {
    std::cout << name << std::hex << std::setfill('0');
    const auto bytes = std::bit_cast<std::array<unsigned char, 4>>(value);
    for (unsigned char byte : bytes) {
        std::cout << " " << std::setw(2) << static_cast<int>(byte);
    }
    std::cout << "\n";
}

int main() {
    show("memory ", 1000);
    show("network", htonl(1000));
    const bool little = std::endian::native == std::endian::little;
    std::cout << "little end first: " << (little ? "yes" : "no") << "\n";
}
```

```output
memory  e8 03 00 00
network 00 00 03 e8
little end first: yes
```

`std::bit_cast` looks at the same bytes as another type. `std::hex` prints numbers in **hexadecimal**, with sixteen
digits, 0 to 9 and then a to f, so that two digits are exactly one byte. 1000 is `3e8`: 3 times 256, 14 times 16 and
8. This processor puts the small end first: `e8`, then `03`. That is called **little endian**. Others begin with the
large end, as people do when they write numbers. If you send your four bytes as they are, and the other side reads
them the other way round, 1000 becomes 3892510720.

So there is an agreement: in networks, the large end comes first. `htonl` means "host to network, long", for 32 bits,
and `ntohl` is the way back. `htons` and `ntohs` do 16 bits. On a computer that has the large end first anyway, they
do nothing. So you always write them, and never ask which kind of computer you are on.

Another way needs no special function and works for every size. Say which byte you mean:

```cpp
void put(std::string& out, std::uint32_t value) {
    for (int shift : {24, 16, 8, 0}) {
        out += static_cast<char>(value >> shift);
    }
}
```

Between two whole numbers, `>>` moves the bits to the right, here by three, two, one and no bytes, and the cast keeps
only the last byte of what is left. The receiver does the opposite, one byte after the other: `value = value << 8 |
byte` moves what it has one byte to the left and puts the next one into the gap.

## Do not send an object

It is tempting to write a whole struct:

```cpp
struct Message { char kind; int length; };
write(fd, &m, sizeof m);
```

The struct has 8 bytes, and three of them are padding, with whatever was in memory. That may be a piece of a password.
Another compiler may arrange it in another way, and the order of the bytes is that of your processor. With a
`std::string` in it, it is worse still: you would send the address of the text and not the text. Write each member by
itself, in an order that you decide: one byte for the kind, four for the length, then the content.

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

```cpp
std::uint32_t length = get_number(header);
std::vector<unsigned char> content(length);
read_exactly(fd, content);
```

It asks for four gigabytes, fills them with zeros, and then waits for as many bytes. Ten callers who send these five
bytes bring the server to its knees. In a language with raw arrays, the same mistake writes over foreign memory.
Mistakes of exactly this kind are behind many of the well-known break-ins.

The repair is one line, **before** the length is used for anything: decide how large a message may be, and refuse
everything else.

```cpp
if (length > max_message) {
    throw BadMessage("too long");   // and the connection is closed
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
- Send members one by one, never an object as it lies in memory.
- Check each length and each kind before you use it. After a broken message, hang up.
