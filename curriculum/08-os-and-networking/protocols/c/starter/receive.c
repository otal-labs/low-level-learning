#include "receive.h"

#include <stdint.h>
#include <stdio.h>
#include <unistd.h>

#define MAX_TEXT 100

void receive_messages(int fd) {
    // TODO: read the kind, the length and the content of each message
    (void)fd;
    printf("end\n");
}
