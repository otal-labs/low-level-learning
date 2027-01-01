#include "socket.h"

#include <arpa/inet.h>
#include <cerrno>
#include <cstdint>
#include <sys/socket.h>
#include <sys/time.h>
#include <system_error>
#include <unistd.h>
#include <utility>

void throw_error(const char* what) {
    throw std::system_error(errno, std::generic_category(), what);
}

Socket::Socket(int fd) : fd_(fd) {
    if (fd == -1) {
        throw_error("socket");
    }
}

Socket::Socket(Socket&& other) noexcept : fd_(std::exchange(other.fd_, -1)) {}

Socket::~Socket() {
    if (fd_ != -1) {
        close(fd_);
    }
}

void Socket::send(std::string_view text) const {
    while (!text.empty()) {
        ssize_t written = write(fd_, text.data(), text.size());
        if (written == -1) {
            throw_error("write");
        }
        text.remove_prefix(static_cast<std::size_t>(written));
    }
}

void Socket::finish() const {
    shutdown(fd_, SHUT_WR);
}

std::string Socket::read_all() const {
    std::string text;
    char buffer[256];
    ssize_t count = 0;
    while ((count = read(fd_, buffer, sizeof buffer)) > 0) {
        text.append(buffer, static_cast<std::size_t>(count));
    }
    return text;
}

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
    if (connect(server.fd(), reinterpret_cast<const sockaddr*>(&address), sizeof address) == -1) {
        throw_error("connect");
    }
    // Do not wait forever for a server that says nothing.
    timeval patience{};
    patience.tv_sec = 1;
    setsockopt(server.fd(), SOL_SOCKET, SO_RCVTIMEO, &patience, sizeof patience);
    return server;
}
