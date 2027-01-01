#include "server.h"

#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

#define MAX_HEADERS 4000

static void write_all(int fd, const char *data, size_t size) {
    while (size > 0) {
        ssize_t written = write(fd, data, size);
        if (written == -1) {
            return; // the browser has hung up, and there is nobody to tell
        }
        data += written;
        size -= (size_t)written;
    }
}

static void answer(int browser, const char *status, const char *body) {
    char head[200];
    int length = snprintf(head, sizeof head,
                          "HTTP/1.1 %s\r\n"
                          "Content-Type: text/plain\r\n"
                          "Content-Length: %zu\r\n"
                          "Connection: close\r\n"
                          "\r\n",
                          status, strlen(body));
    write_all(browser, head, (size_t)length);
    write_all(browser, body, strlen(body));
}

// Reads up to the empty line. Returns false if there is none, or if it comes too late.
static bool read_headers(int browser, char headers[MAX_HEADERS + 1]) {
    size_t have = 0;
    headers[0] = '\0';
    while (strstr(headers, "\r\n\r\n") == NULL) {
        if (have == MAX_HEADERS) {
            return false;
        }
        ssize_t count = read(browser, headers + have, MAX_HEADERS - have);
        if (count <= 0) {
            return false;
        }
        have += (size_t)count;
        headers[have] = '\0';
    }
    return true;
}

void handle_request(int browser) {
    static int visits = 0;
    visits++;

    char headers[MAX_HEADERS + 1];
    if (!read_headers(browser, headers)) {
        answer(browser, "400 Bad Request", "bad request\n");
        return;
    }
    *strstr(headers, "\r\n") = '\0';
    char method[16];
    char path[2000];
    char version[16];
    char more = 0;
    if (sscanf(headers, "%15s %1999s %15s %c", method, path, version, &more) != 3 || strncmp(version, "HTTP/", 5) != 0) {
        answer(browser, "400 Bad Request", "bad request\n");
        return;
    }
    if (strcmp(method, "GET") != 0) {
        answer(browser, "405 Method Not Allowed", "only GET\n");
        return;
    }

    char body[2100];
    const char *greeting = "/hello/";
    size_t length = strlen(greeting);
    if (strcmp(path, "/") == 0) {
        answer(browser, "200 OK", "welcome\n");
    } else if (strcmp(path, "/visits") == 0) {
        snprintf(body, sizeof body, "%d visits\n", visits);
        answer(browser, "200 OK", body);
    } else if (strncmp(path, greeting, length) == 0 && path[length] != '\0') {
        snprintf(body, sizeof body, "hello %s\n", path + length);
        answer(browser, "200 OK", body);
    } else {
        answer(browser, "404 Not Found", "not found\n");
    }
}
