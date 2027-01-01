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
    // TODO: socket, bind, listen, getsockname
    (void)port;
    return -1;
}

// Waits for one caller, reads its text to the end, answers and hangs up.
static void serve_one(int listener) {
    // TODO: accept, read in a loop, write, close
    (void)listener;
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
