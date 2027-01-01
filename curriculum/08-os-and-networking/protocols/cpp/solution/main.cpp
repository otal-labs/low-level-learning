#include <chrono>
#include <csignal>
#include <cstdint>
#include <iostream>
#include <sstream>
#include <string>
#include <string_view>
#include <sys/socket.h>
#include <thread>
#include <unistd.h>

#include "receive.h"

class Sender {
public:
    explicit Sender(int fd) : fd_(fd) {}

    void set_piece(std::size_t size) { piece_ = size; }

    // Sends in pieces with short pauses, so that they arrive one by one.
    void send_bytes(std::string_view bytes) const {
        while (!bytes.empty()) {
            std::string_view now = bytes.substr(0, piece_);
            if (write(fd_, now.data(), now.size()) == -1) {
                return; // the receiver has hung up
            }
            std::this_thread::sleep_for(std::chrono::microseconds(500));
            bytes.remove_prefix(now.size());
        }
    }

    void send_text(const std::string& text) const {
        send_bytes("t" + number_bytes(static_cast<std::uint32_t>(text.size())) + text);
    }

    void send_number(int number) const {
        send_bytes("n" + number_bytes(4) + number_bytes(static_cast<std::uint32_t>(number)));
    }

private:
    static std::string number_bytes(std::uint32_t value) {
        std::string bytes;
        for (int shift : {24, 16, 8, 0}) {
            bytes += static_cast<char>(value >> shift);
        }
        return bytes;
    }

    int fd_;
    std::size_t piece_ = 1000;
};

void send_all(int fd) {
    Sender sender(fd);
    std::string line;
    while (std::getline(std::cin, line)) {
        auto space = line.find(' ');
        std::string command = line.substr(0, space);
        std::string rest = space == std::string::npos ? "" : line.substr(space + 1);
        if (command == "piece") {
            sender.set_piece(std::stoul(rest));
        } else if (command == "text") {
            sender.send_text(rest);
        } else if (command == "number") {
            sender.send_number(std::stoi(rest));
        } else if (command == "raw") {
            std::string bytes;
            std::istringstream in(rest);
            int byte = 0;
            while (in >> std::hex >> byte) {
                bytes += static_cast<char>(byte);
            }
            sender.send_bytes(bytes);
        }
    }
}

int main() {
    std::signal(SIGPIPE, SIG_IGN);
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        std::cout << "there is no socket\n";
        return 1;
    }
    std::jthread sending([fd = ends[0]] {
        send_all(fd);
        close(fd);
    });
    receive_messages(ends[1]);
    close(ends[1]);
}
