#include "server.h"

#include <stdio.h>
#include <string.h>
#include <unistd.h>

#define MAX_HEADERS 4000

static void answer(int browser, const char *status, const char *body) {
    // TODO: the status line, three headers, an empty line and the body
    (void)browser;
    (void)status;
    (void)body;
}

void handle_request(int browser) {
    // TODO: read up to the empty line, take the first line apart, and decide what to answer
    answer(browser, "404 Not Found", "not found\n");
}
