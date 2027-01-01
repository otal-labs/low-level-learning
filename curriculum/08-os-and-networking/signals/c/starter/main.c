#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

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
    // TODO: connect the signals

    int count = 0;
    int total = 0;
    char word[20];
    while (scanf("%19s", word) == 1) {
        if (!send_signal(word)) {
            count++;
            total += atoi(word);
        }
        // TODO: react to what has happened
    }
    printf("%d parcels, %d kg\n", count, total);
    return 0;
}
