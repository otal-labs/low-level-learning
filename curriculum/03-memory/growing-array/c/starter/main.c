#include <stdio.h>
#include <stdlib.h>

// A text owns data. The first count characters are in use. There is no zero at the end.
struct text {
    char *data;
    size_t count;
    size_t capacity;
};

// text_push adds c at the end and makes room when it is needed.
void text_push(struct text *t, char c) {
    // TODO
    (void)t;
    (void)c;
}

int main(void) {
    struct text line = {0};
    struct text longest = {0};
    int c;
    while ((c = getchar()) != EOF) {
        if (c != '\n') {
            text_push(&line, c);
            continue;
        }
        // TODO: a line is complete. Is it longer than the longest?
    }
    // TODO: the last line may have no '\n'
    printf("%zu: ", longest.count);
    for (size_t i = 0; i < longest.count; i++) {
        putchar(longest.data[i]);
    }
    putchar('\n');
    free(line.data);
    free(longest.data);
    return 0;
}
