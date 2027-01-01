#include <stdio.h>

enum state { START, PLAIN, QUOTED, QUOTE_SEEN, BROKEN };

// next returns the state after the character c. START means that a field is complete.
enum state next(enum state state, int c) {
    int ends = c == ',' || c == '\n';
    switch (state) {
    case START:
        return c == '"' ? QUOTED : ends ? START : PLAIN;
    case PLAIN:
        return c == '"' ? BROKEN : ends ? START : PLAIN;
    case QUOTED:
        return c == '"' ? QUOTE_SEEN : c == '\n' ? BROKEN : QUOTED;
    case QUOTE_SEEN:
        return c == '"' ? QUOTED : ends ? START : BROKEN;
    case BROKEN:
        return BROKEN;
    }
    return BROKEN;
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
            c = '\n';
        }
        place++;
        enum state before = state;
        state = next(before, c);
        if (state == BROKEN) {
            printf("broken at %d\n", place);
            return 0;
        }
        if (state == START) {
            field[length] = '\0';
            printf("[%s]\n", field);
            length = 0;
        } else if (length < 200 && (state == PLAIN || (state == QUOTED && before != START))) {
            field[length] = c;
            length++;
        }
    }
    return 0;
}
