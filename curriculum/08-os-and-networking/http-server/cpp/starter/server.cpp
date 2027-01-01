#include "server.h"

#include <string>
#include <unistd.h>

namespace {

constexpr std::size_t max_headers = 4000;

void answer(int, const std::string&, const std::string&) {
    // TODO: the status line, three headers, an empty line and the body
}

}

void WebServer::handle(int browser) {
    // TODO: read up to the empty line, take the first line apart, and decide what to answer
    answer(browser, "404 Not Found", "not found\n");
}
