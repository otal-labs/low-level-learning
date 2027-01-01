#include "receive.h"

#include <errno.h>
#include <stdint.h>
#include <stdio.h>
#include <unistd.h>

#define MAX_TEXT 100

// Reads exactly size bytes. Returns 1, or 0 if the stream ends before the first byte, or -1 for an error or an end in
// the middle.
static int read_exactly(int fd, unsigned char *data, size_t size) {
    size_t have = 0;
    while (have < size) {
        ssize_t count = read(fd, data + have, size - have);
        if (count == -1 && errno == EINTR) {
            continue;
        }
        if (count <= 0) {
            return count == 0 && have == 0 ? 0 : -1;
        }
        have += (size_t)count;
    }
    return 1;
}

static uint32_t get_number(const unsigned char bytes[4]) {
    return (uint32_t)bytes[0] << 24 | (uint32_t)bytes[1] << 16 | (uint32_t)bytes[2] << 8 | bytes[3];
}

void receive_messages(int fd) {
    for (;;) {
        unsigned char kind = 0;
        int result = read_exactly(fd, &kind, 1);
        if (result == 0) {
            printf("end\n");
            return;
        }
        unsigned char header[4];
        if (result == -1 || read_exactly(fd, header, sizeof header) != 1) {
            printf("cut off\n");
            return;
        }
        uint32_t length = get_number(header);
        if (!(kind == 't' && length <= MAX_TEXT) && !(kind == 'n' && length == 4)) {
            printf("bad message\n");
            return;
        }
        unsigned char content[MAX_TEXT];
        if (read_exactly(fd, content, length) != 1) {
            printf("cut off\n");
            return;
        }
        if (kind == 't') {
            printf("text: %.*s\n", (int)length, (const char *)content);
        } else {
            printf("number: %d\n", (int32_t)get_number(content));
        }
    }
}
