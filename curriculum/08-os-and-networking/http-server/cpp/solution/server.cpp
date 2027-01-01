#include "server.h"

#include <optional>
#include <sstream>
#include <string>
#include <string_view>
#include <unistd.h>

namespace {

constexpr std::size_t max_headers = 4000;

void send_text(int fd, std::string_view text) {
    while (!text.empty()) {
        ssize_t written = write(fd, text.data(), text.size());
        if (written == -1) {
            return; // the browser has hung up, and there is nobody to tell
        }
        text.remove_prefix(static_cast<std::size_t>(written));
    }
}

void answer(int browser, const std::string& status, const std::string& body) {
    std::ostringstream text;
    text << "HTTP/1.1 " << status << "\r\n"
         << "Content-Type: text/plain\r\n"
         << "Content-Length: " << body.size() << "\r\n"
         << "Connection: close\r\n"
         << "\r\n"
         << body;
    send_text(browser, text.str());
}

// Reads up to the empty line and returns the first line, or nothing if the end does not come or comes too late.
std::optional<std::string> read_first_line(int browser) {
    std::string headers;
    while (headers.find("\r\n\r\n") == std::string::npos) {
        char buffer[500];
        ssize_t count = read(browser, buffer, sizeof buffer);
        if (count <= 0 || headers.size() + static_cast<std::size_t>(count) > max_headers) {
            return std::nullopt;
        }
        headers.append(buffer, static_cast<std::size_t>(count));
    }
    return headers.substr(0, headers.find("\r\n"));
}

}

void WebServer::handle(int browser) {
    visits_++;

    std::istringstream line(read_first_line(browser).value_or(""));
    std::string method;
    std::string path;
    std::string version;
    std::string more;
    if (!(line >> method >> path >> version) || line >> more || !version.starts_with("HTTP/")) {
        answer(browser, "400 Bad Request", "bad request\n");
        return;
    }
    if (method != "GET") {
        answer(browser, "405 Method Not Allowed", "only GET\n");
        return;
    }

    const std::string greeting = "/hello/";
    if (path == "/") {
        answer(browser, "200 OK", "welcome\n");
    } else if (path == "/visits") {
        answer(browser, "200 OK", std::to_string(visits_) + " visits\n");
    } else if (path.starts_with(greeting) && path.size() > greeting.size()) {
        answer(browser, "200 OK", "hello " + path.substr(greeting.size()) + "\n");
    } else {
        answer(browser, "404 Not Found", "not found\n");
    }
}
