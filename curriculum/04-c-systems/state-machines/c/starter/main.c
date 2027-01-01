#include <stdio.h>

enum state { START, PLAIN, QUOTED, QUOTE_SEEN, BROKEN };

// next returns the state after the character c. START means that a field is complete.
enum state next(enum state state, int c) {
    // TODO: a case for each row of your table
    (void)c;
    return state;
}

int main(void) {
    char field[201];
    int length = 0;
    int place = 0;
    enum state state = START;
    int c = 0;
    while (c != '\n') {
        c = getchar();
        if (c == EOF) {
            c = '\n';  // a last line without an end
        }
        place++;
        enum state before = state;
        state = next(before, c);
        // TODO: what is there to do when the machine goes from before to state?
    }
    field[length] = '\0';
    printf("[%s]\n", field);
    return 0;
}
