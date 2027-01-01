#include "server.h"

#include <arpa/inet.h>
#include <sstream>
#include <string>
#include <sys/socket.h>

Server::Server() : listener_(socket(AF_INET, SOCK_STREAM, 0)) {
    sockaddr_in address = loopback(0);
    socklen_t size = sizeof address;
    auto* any = reinterpret_cast<sockaddr*>(&address);
    if (bind(listener_.fd(), any, size) == -1 || listen(listener_.fd(), 16) == -1 ||
        getsockname(listener_.fd(), any, &size) == -1) {
        throw_error("listen");
    }
    port_ = ntohs(address.sin_port);
}

void Server::serve_one() {
    Socket caller(accept(listener_.fd(), nullptr, nullptr));
    std::istringstream text(caller.read_all());
    int words = 0;
    std::size_t letters = 0;
    std::string word;
    while (text >> word) {
        words++;
        letters += word.size();
    }
    caller.send(std::to_string(words) + " words, " + std::to_string(letters) + " letters\n");
}
