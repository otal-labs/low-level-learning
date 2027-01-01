#include <chrono>
#include <iostream>
#include <string>
#include <system_error>
#include <thread>
#include <vector>

#include "server.h"
#include "socket.h"

std::string ask(int port, const std::string& text) {
    Socket server = connect_to(port);
    // The pause makes a long text arrive in two pieces.
    std::size_t half = text.size() / 2;
    server.send(text.substr(0, half));
    if (text.size() > 100) {
        std::this_thread::sleep_for(std::chrono::milliseconds(20));
    }
    server.send(text.substr(half));
    server.finish();
    return server.read_all();
}

int main() {
    std::vector<std::string> lines;
    std::string line;
    while (std::getline(std::cin, line)) {
        lines.push_back(line);
    }

    try {
        Server server;
        if (server.port() == 0) {
            std::cout << "the server has no port\n";
            return 1;
        }
        std::jthread serving([&server, &lines] {
            for (std::size_t i = 0; i < lines.size(); i++) {
                server.serve_one();
            }
        });
        for (const std::string& text : lines) {
            std::string answer = ask(server.port(), text);
            std::cout << (answer.empty() ? "no answer\n" : answer);
        }
    } catch (const std::system_error& error) {
        std::cout << error.what() << "\n";
        return 1;
    }
}
