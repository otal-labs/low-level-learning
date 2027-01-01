#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static volatile sig_atomic_t report_wanted = 0;
static volatile sig_atomic_t stop_wanted = 0;

static void on_report(int signal) {
    (void)signal;
    report_wanted = 1;
}

static void on_stop(int signal) {
    (void)signal;
    stop_wanted = 1;
}

static void connect_signal(int number, void (*handler)(int)) {
    struct sigaction action;
    memset(&action, 0, sizeof action);
    action.sa_handler = handler;
    if (sigaction(number, &action, NULL) == -1) {
        perror("sigaction");
        exit(1);
    }
}

// Sends the signal with this name to the program itself. Returns 0 if the word is no signal.
static int send_signal(const char *word) {
    static const struct {
        const char *name;
        int number;
    } signals[] = {{"usr1", SIGUSR1}, {"int", SIGINT}, {"term", SIGTERM}, {"hup", SIGHUP}};
    for (size_t i = 0; i < sizeof signals / sizeof signals[0]; i++) {
        if (strcmp(word, signals[i].name) == 0) {
            raise(signals[i].number);
            return 1;
        }
    }
    return 0;
}

int main(void) {
    connect_signal(SIGUSR1, on_report);
    connect_signal(SIGINT, on_stop);
    connect_signal(SIGTERM, on_stop);
    connect_signal(SIGHUP, SIG_IGN);

    int count = 0;
    int total = 0;
    char word[20];
    while (!stop_wanted && scanf("%19s", word) == 1) {
        if (!send_signal(word)) {
            count++;
            total += atoi(word);
        }
        if (report_wanted) {
            report_wanted = 0;
            printf("so far: %d parcels, %d kg\n", count, total);
        }
    }
    if (stop_wanted) {
        printf("stopped early\n");
    }
    printf("%d parcels, %d kg\n", count, total);
    return 0;
}
