#include <arpa/inet.h>
#include <netinet/in.h>
#include <signal.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/time.h>
#include <sys/wait.h>
#include <unistd.h>

// Listens on the loopback, on any free port. Returns the descriptor and stores the port, or returns -1.
static int make_listener(int *port) {
    int listener = socket(AF_INET, SOCK_STREAM, 0);
    if (listener == -1) {
        return -1;
    }
    struct sockaddr_in address = {0};
    address.sin_family = AF_INET;
    address.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    address.sin_port = htons(0);
    socklen_t size = sizeof address;
    if (bind(listener, (struct sockaddr *)&address, sizeof address) == -1 || listen(listener, 16) == -1 ||
        getsockname(listener, (struct sockaddr *)&address, &size) == -1) {
        close(listener);
        return -1;
    }
    *port = ntohs(address.sin_port);
    return listener;
}

// Waits for one caller, reads its text to the end, answers and hangs up.
static void serve_one(int listener) {
    int caller = accept(listener, NULL, NULL);
    if (caller == -1) {
        return;
    }
    int words = 0;
    int letters = 0;
    bool in_word = false;
    char buffer[64];
    ssize_t count = 0;
    while ((count = read(caller, buffer, sizeof buffer)) > 0) {
        for (ssize_t i = 0; i < count; i++) {
            bool letter = buffer[i] != ' ';
            words += letter && !in_word;
            letters += letter;
            in_word = letter;
        }
    }
    int length = snprintf(buffer, sizeof buffer, "%d words, %d letters\n", words, letters);
    if (write(caller, buffer, (size_t)length) == -1) {
        perror("write");
    }
    close(caller);
}

// Sends the text to the server and prints the answer. Returns false if that did not work.
static bool ask(int port, const char *text) {
    struct sockaddr_in address = {0};
    address.sin_family = AF_INET;
    address.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    address.sin_port = htons((unsigned short)port);
    int server = socket(AF_INET, SOCK_STREAM, 0);
    if (server == -1 || connect(server, (struct sockaddr *)&address, sizeof address) == -1) {
        perror("connect");
        return false;
    }
    // Do not wait forever for a server that says nothing.
    struct timeval patience = {.tv_sec = 1};
    setsockopt(server, SOL_SOCKET, SO_RCVTIMEO, &patience, sizeof patience);
    // The pause makes the text arrive in two pieces.
    size_t length = strlen(text);
    size_t half = length / 2;
    bool sent = write(server, text, half) != -1;
    usleep(length > 100 ? 20000 : 0);
    sent = sent && write(server, text + half, length - half) != -1;
    shutdown(server, SHUT_WR);
    char buffer[100];
    ssize_t count = 0;
    while (sent && (count = read(server, buffer, sizeof buffer)) > 0) {
        printf("%.*s", (int)count, buffer);
    }
    if (count == -1) {
        printf("no answer\n");
    }
    close(server);
    return sent && count == 0;
}

int main(void) {
    int port = 0;
    int listener = make_listener(&port);
    if (listener == -1) {
        printf("there is no listener\n");
        return 1;
    }
    pid_t server = fork();
    if (server == 0) {
        for (;;) {
            serve_one(listener);
        }
    }
    close(listener);

    char line[1000];
    while (server != -1 && fgets(line, sizeof line, stdin) != NULL) {
        line[strcspn(line, "\n")] = '\0';
        if (!ask(port, line)) {
            break;
        }
    }
    if (server != -1) {
        kill(server, SIGTERM);
        waitpid(server, NULL, 0);
    }
    return 0;
}
