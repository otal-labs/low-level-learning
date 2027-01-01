#pragma once

#include "socket.h"

// Counts the words and letters of texts that callers send.
class Server {
public:
    // Listens on the loopback, on any free port.
    Server();

    int port() const { return port_; }

    // Waits for one caller, reads its text to the end, answers and hangs up.
    void serve_one();

private:
    Socket listener_;
    int port_ = 0;
};
