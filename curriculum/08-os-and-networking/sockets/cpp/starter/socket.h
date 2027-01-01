#pragma once

#include <netinet/in.h>
#include <string>
#include <string_view>

// Owns a descriptor and closes it.
class Socket {
public:
    // Throws a std::system_error if fd is -1.
    explicit Socket(int fd);
    Socket(Socket&& other) noexcept;
    Socket& operator=(Socket&&) = delete;
    ~Socket();

    int fd() const { return fd_; }

    void send(std::string_view text) const;

    // Says that nothing more will be sent.
    void finish() const;

    // Reads until the other side has finished.
    std::string read_all() const;

private:
    int fd_;
};

// Returns the address of a port on this computer.
sockaddr_in loopback(int port);

Socket connect_to(int port);

// Throws the error that errno describes.
[[noreturn]] void throw_error(const char* what);
