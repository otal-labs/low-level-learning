#include "server.h"

#include <arpa/inet.h>
#include <sys/socket.h>

Server::Server() : listener_(socket(AF_INET, SOCK_STREAM, 0)) {
    // TODO: bind, listen, and find out the port
}

void Server::serve_one() {
    // TODO: accept, read, answer
}
