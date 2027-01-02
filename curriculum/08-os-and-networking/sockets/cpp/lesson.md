# Sockets

A browser and a web server are two programs, often on different continents. They have to find each other first. After
that, both hold one end of a connection, and bytes that one side writes come out at the other. Such an end is called a
**socket**. On Linux it is a **file descriptor**, a small number, like the one behind every open file. You use it with
the functions of the operating system: `read`, `write` and `close`. C++20 has nothing of its own for networks. So this
lesson does two things. It shows how the system wants it, and it packs that into a small class, so that the rest of
the program never sees it.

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

## An owner for the descriptor

A descriptor has to be closed, exactly once, on every way out. You know what C++ does with such things: a class whose
destructor does it. Here is a whole server and a client. The client runs in a thread of its own, so that you can see
both with one click.

```cpp run
#include <arpa/inet.h>
#include <iostream>
#include <netinet/in.h>
#include <string>
#include <string_view>
#include <sys/socket.h>
#include <system_error>
#include <thread>
#include <unistd.h>
#include <utility>

// Owns a descriptor and closes it.
class Socket {
public:
    explicit Socket(int fd) : fd_(fd) {
        if (fd == -1) {
            throw std::system_error(errno, std::generic_category(),
                "socket");
        }
    }
    Socket(Socket&& other) noexcept : fd_(std::exchange(other.fd_, -1)) {}
    Socket& operator=(Socket&&) = delete;
    ~Socket() {
        if (fd_ != -1) {
            close(fd_);
        }
    }

    int fd() const { return fd_; }

    void send(std::string_view text) const {
        while (!text.empty()) {
            ssize_t written = write(fd_, text.data(), text.size());
            if (written == -1) {
                throw std::system_error(errno, std::generic_category(),
                    "write");
            }
            text.remove_prefix(static_cast<std::size_t>(written));
        }
    }

    // Reads until the other side has finished.
    std::string read_all() const {
        std::string text;
        char buffer[256];
        ssize_t count = 0;
        while ((count = read(fd_, buffer, sizeof buffer)) > 0) {
            text.append(buffer, static_cast<std::size_t>(count));
        }
        return text;
    }

private:
    int fd_;
};

sockaddr_in loopback(int port) {
    sockaddr_in address{};
    address.sin_family = AF_INET;
    address.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    address.sin_port = htons(static_cast<std::uint16_t>(port));
    return address;
}

Socket connect_to(int port) {
    Socket server(socket(AF_INET, SOCK_STREAM, 0));
    sockaddr_in address = loopback(port);
    if (connect(server.fd(), reinterpret_cast<const sockaddr*>(&address),
            sizeof address) == -1) {
        throw std::system_error(errno, std::generic_category(), "connect");
    }
    return server;
}

int main() {
    Socket listener(socket(AF_INET, SOCK_STREAM, 0));
    sockaddr_in address = loopback(0);
    socklen_t size = sizeof address;
    if (bind(listener.fd(), reinterpret_cast<sockaddr*>(&address),
            size) == -1 || listen(listener.fd(), 16) == -1 ||
        getsockname(listener.fd(), reinterpret_cast<sockaddr*>(&address),
                &size) == -1) {
        throw std::system_error(errno, std::generic_category(), "listen");
    }
    int port = ntohs(address.sin_port);

    std::jthread client([port] {
        Socket server = connect_to(port);
        server.send("is anybody there?");
    });

    Socket caller(accept(listener.fd(), nullptr, nullptr));
    std::cout << caller.read_all() << "\n";
    std::cout << "the caller has hung up\n";
}
```

```output
is anybody there?
the caller has hung up
```

Go through it in the order in which it happens.

**The class.** It takes a descriptor or throws, since -1 is how these functions report an error, with the reason in
`errno`. `std::system_error` turns that number into a text. It can be moved, for example out of `connect_to`, and not
copied, because two owners would close twice.

**`send`** is a loop. `write` may take fewer bytes than you offer and return how many it took. That is no error. The
rest has to be offered again, and `remove_prefix` shortens the view to it.

**`read_all`** is a loop as well. `read` returns how many bytes came, and 0 when the other side has hung up. The bytes
have no zero at the end, so the length goes into `append`.

**The address.** `sockaddr_in` holds address and port. `htonl` and `htons` turn numbers into the byte order that is
agreed for networks. The next lesson explains that. Port **0** means "any free one", and `getsockname` tells which it
is. That is practical for tests. A real server takes a fixed port, or nobody would find it. The `reinterpret_cast` is
needed because `bind` accepts addresses of many families through a pointer to a common one.

**`accept`** waits for a call. It returns a **new descriptor**, only for this caller. The `listener` goes on
listening. One listener and a hundred callers are 101 descriptors.

The client may connect before `accept` is called. From `listen` on, the system answers the phone and lets the caller
wait. The 16 is how many may wait in line.

And nowhere in `main` is there a `close`. The client's socket is closed at the end of the lambda, which is what makes
`read_all` stop. The others are closed at the end of `main`, in the reverse order.

## Hanging up halfway

A socket goes in two directions. A client often wants to say "that was my whole question, now I am listening". Closing
would take away its ears as well. So there is

```cpp
shutdown(server.fd(), SHUT_WR);   // I write nothing more, but I still read
```

If both sides read and each waits for the other to begin or to end, nothing ever happens. So two programs need an
agreement about who speaks when, and how one knows that a message is complete. Such an agreement is a **protocol**,
and is the subject of the next lesson.

## Nobody there

These are the errors that you will meet, as the text of the exception:

| Message | Meaning |
| --- | --- |
| `Connection refused` | the computer is there, but no program listens on this port |
| `Connection timed out` | no answer at all. Wrong address, or something in between blocks it |
| `Address already in use` | from `bind`: another program has the port, or your own server from a moment ago |
| `Broken pipe`, or the program just ends | you wrote to somebody who has hung up |

The third one appears when you stop your server and start it again at once. The system keeps the port for about a
minute, in case bytes are still on their way. Servers therefore say this before `bind`:

```cpp
int yes = 1;
setsockopt(listener.fd(), SOL_SOCKET, SO_REUSEADDR, &yes, sizeof yes);
```

About the fourth: by default, writing to a closed connection sends your process the signal `SIGPIPE`, which ends it
without a word and without destructors. A server calls `std::signal(SIGPIPE, SIG_IGN)` once at the start. Then `write`
fails like any other call, and you get your exception for this one caller.

## By hand

The tool `nc` is a client and a server for your fingers. `nc -l 127.0.0.1 7000` listens in one terminal,
`nc 127.0.0.1 7000` calls it from another. What you type on one side appears on the other. When your server does
something strange, call it with `nc` and look at what it really says. `ss -tlnp` lists who is listening on which port.

In a larger project you would take a library such as Asio. Under its classes are the calls that you see here.

## Remember

- Server: `socket`, `bind`, `listen`, `accept`. Client: `socket`, `connect`. Then both `read` and `write`, in loops.
- Put the descriptor into a class that closes it in its destructor and can be moved, but not copied.
- `accept` returns a new descriptor for each caller. The listener stays.
- `read` returns 0 when the other side has hung up. `shutdown(fd, SHUT_WR)` ends only your half.
- The functions of the system return -1 and set `errno`. Turn that into a `std::system_error` in one place.
