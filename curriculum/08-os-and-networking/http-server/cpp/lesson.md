# An HTTP server

Your browser and a web server have never met, and were written by people who do not know each other. Still they
understand each other at once, because both keep to the same protocol. **HTTP** is simpler than its reputation. A
request is a few lines of text, and so is the answer. You can write both by hand. After this lesson you will know what
happens between a click and a page.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## What the browser says

This is a complete request:

```
GET /hello/Ada HTTP/1.1
Host: localhost:8080
Accept: text/html

```

The first line has three parts: the **method**, the **path** and the version. `GET` means "give me that". Then come
**headers**, a name and a value in each line. An **empty line** ends them. Each line ends with two characters, `\r\n`,
a custom from the days of the teleprinter, when the carriage had to return before the paper moved.

And this is an answer:

```
HTTP/1.1 200 OK
Content-Type: text/plain
Content-Length: 10
Connection: close

hello Ada
```

The first line has the version, a number for the machine and a text for people. Then headers, the empty line, and the
**body**.

| Number | Meaning |
| --- | --- |
| 200 | here it is |
| 301, 302 | it lives somewhere else, look there |
| 400 | I do not understand your request |
| 404 | there is nothing at this path |
| 405 | not with this method |
| 500 | my own mistake |

A 4 in front says "your fault", and a 5 says "mine".

You know the two ways to mark the end of a message from the last lesson. HTTP uses both. The headers end with a
special mark, the empty line. The body may contain anything, also empty lines, so its length is announced:
`Content-Length`.

## A server that says one thing

This server answers a single request and ends. The other end of the socket pair plays the browser. In a real server,
`browser` would be what `accept` returned.

```cpp run
#include <iostream>
#include <sstream>
#include <string>
#include <string_view>
#include <sys/socket.h>
#include <unistd.h>

void send_text(int fd, std::string_view text) {
    while (!text.empty()) {
        ssize_t written = write(fd, text.data(), text.size());
        if (written == -1) {
            return; // the other side has hung up
        }
        text.remove_prefix(static_cast<std::size_t>(written));
    }
}

void answer(int browser, const std::string& status,
        const std::string& body) {
    std::ostringstream text;
    text << "HTTP/1.1 " << status << "\r\n"
         << "Content-Type: text/plain\r\n"
         << "Content-Length: " << body.size() << "\r\n"
         << "Connection: close\r\n"
         << "\r\n"
         << body;
    send_text(browser, text.str());
}

int main() {
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        return 1;
    }
    send_text(ends[0], "GET /tea HTTP/1.1\r\nHost: localhost\r\n\r\n");

    char buffer[1000];
    ssize_t count = read(ends[1], buffer, sizeof buffer);
    std::istringstream request(std::string(buffer,
        count > 0 ? static_cast<std::size_t>(count) : 0));
    std::string method;
    std::string path;
    std::string version;
    if (request >> method >> path >> version) {
        std::cout << "somebody wants " << path << "\n";
        answer(ends[1], "404 Not Found", "there is only coffee\n");
    }
    close(ends[1]);

    while ((count = read(ends[0], buffer, sizeof buffer)) > 0) {
        std::cout << std::string_view(buffer,
            static_cast<std::size_t>(count));
    }
    close(ends[0]);
}
```

```output
somebody wants /tea
HTTP/1.1 404 Not Found
Content-Type: text/plain
Content-Length: 21
Connection: close

there is only coffee
```

The answer is built with a `std::ostringstream`, which works like `std::cout` and collects the text in a string.
`Content-Length` is calculated from the body and never typed by hand. One byte too few, and the browser cuts the text.
One too many, and it waits for the missing byte until it loses patience.

`Connection: close` says that you will hang up after this answer. Without it, HTTP/1.1 keeps the connection open for
the next request, and you would have to find its beginning yourself.

The program has one weakness that you know from the last lesson: a single `read`. In a test it works, because the
whole request is there. Over a real network, or with long headers, the first `read` may deliver half of a line.

## Read until the empty line

So collect, and look after each piece whether the end has arrived:

```
do
    read a piece behind what we have
    too much?  ──▶ 400
    hung up?   ──▶ 400
until the text contains "\r\n\r\n"
```

The search has to go over **everything** you have, and not only the newest piece. The mark itself may be cut in the
middle: `\r\n` at the end of one piece, `\r\n` at the beginning of the next.

And there must be a limit. Somebody can connect and send letters without ever sending an empty line. Without a limit
you would collect until the memory is full. Real servers allow some 8 to 16 kilobytes of headers. They also have a
clock, since somebody can send one letter per minute and keep the connection busy for a day.

## The path is not a file name

The first idea for a server of files is: take the path, put the folder in front of it, and open that. Then somebody
asks for

```
GET /../../../etc/passwd HTTP/1.1
```

and gets the list of users of your computer. No browser sends that, but `nc` sends whatever you type. A path comes
from outside and is a **claim**, like the length in the last lesson. Refuse everything with `..` in it. Better still,
do what your server in the exercise does: decide for a small set of known paths, and answer 404 for the rest.

Turning a path into the function that answers it is called **routing**. In a small server it is a chain of
comparisons. In a large one it is a table, like the table of commands that you have seen in other programs.

## Try it with a real browser

Put your function behind a listener from the lesson about sockets, with port 8080 and `SO_REUSEADDR`:

```
for ever
    browser = accept(listener)
    handle one request
    close(browser)
```

Then open `http://localhost:8080/hello/you`. In a terminal, `curl -i http://localhost:8080/` shows the headers as
well. (Ubuntu's desktop comes without it: `sudo apt install curl`, or on Arch `sudo pacman -S curl`.) You will see one more request than you made, for
`/favicon.ico`. The browser asks for a little picture by itself.

Your server handles one guest at a time. If one of them is slow, all others wait. You can give each guest a thread, or
let one thread look after many connections with `poll`, which is the last lesson of the C track of this stage. What
you see as `https` is the same text, only that it travels through an encrypted connection. Never write that part
yourself. Take a library.

## Remember

- Request: `METHOD PATH VERSION`, headers, empty line. Answer: `VERSION NUMBER TEXT`, headers, empty line, body.
- Lines end with `\r\n`. `\r\n\r\n` ends the headers. Search for it in everything you have so far.
- `Content-Length` is the size of the body in bytes. Calculate it.
- Set a limit for the size of the headers, and answer 400 to what you cannot understand.
- A path from outside is a claim. Never open it as a file without checking.
