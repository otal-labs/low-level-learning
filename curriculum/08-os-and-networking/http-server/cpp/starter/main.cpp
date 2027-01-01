#include <chrono>
#include <csignal>
#include <iostream>
#include <string>
#include <string_view>
#include <sys/socket.h>
#include <thread>
#include <unistd.h>

#include "server.h"

std::string request_for(const std::string& line) {
    if (line == "flood") {
        return std::string(6000, 'x');
    }
    if (line.starts_with("raw ")) {
        return line.substr(4) + "\r\n\r\n";
    }
    return line + " HTTP/1.1\r\nHost: localhost\r\nAccept: */*\r\n\r\n";
}

// Sends the request in pieces with short pauses.
void send_pieces(int server, std::string_view text) {
    std::size_t piece = text.size() / 7 + 1;
    while (!text.empty()) {
        std::string_view now = text.substr(0, piece);
        if (write(server, now.data(), now.size()) == -1) {
            return; // the server has hung up
        }
        std::this_thread::sleep_for(std::chrono::milliseconds(1));
        text.remove_prefix(now.size());
    }
}

std::string read_answer(int server) {
    std::string answer;
    char buffer[500];
    ssize_t count = 0;
    while ((count = read(server, buffer, sizeof buffer)) > 0) {
        for (char c : std::string_view(buffer, static_cast<std::size_t>(count))) {
            if (c != '\r') {
                answer += c;
            }
        }
    }
    return answer;
}

// A thread plays the browser, while this one is the server.
std::string visit(WebServer& server, const std::string& line) {
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        return "there is no socket\n";
    }
    std::string answer;
    {
        std::jthread browser([&answer, &line, fd = ends[0]] {
            send_pieces(fd, request_for(line));
            answer = read_answer(fd);
            close(fd);
        });
        server.handle(ends[1]);
        shutdown(ends[1], SHUT_WR);
        // Take what is still on its way, or the browser would lose the answer.
        char rest[500];
        while (read(ends[1], rest, sizeof rest) > 0) {
        }
        close(ends[1]);
    }
    return answer.empty() ? "no answer\n" : answer;
}

int main() {
    std::signal(SIGPIPE, SIG_IGN);
    WebServer server;
    std::string line;
    while (std::getline(std::cin, line)) {
        std::cout << visit(server, line);
    }
}
