#include <stdio.h>
#include <string.h>

struct symbol {
    char file[61];
    char kind;
    char name[61];
};

// Returns the index of the first definition everybody can use, or -1.
static int find_definition(const struct symbol symbols[], int count, const char *name) {
    for (int i = 0; i < count; i++) {
        if (symbols[i].kind == 'T' && strcmp(symbols[i].name, name) == 0) {
            return i;
        }
    }
    return -1;
}

int main(void) {
    struct symbol symbols[200];
    int count = 0;
    while (count < 200 && scanf("%60s %c %60s", symbols[count].file, &symbols[count].kind, symbols[count].name) == 3) {
        count++;
    }

    int problems = 0;
    for (int i = 0; i < count; i++) {
        const struct symbol *s = &symbols[i];
        int first = find_definition(symbols, count, s->name);
        if (s->kind == 'U' && first == -1) {
            printf("undefined reference to %s in %s\n", s->name, s->file);
            problems++;
        } else if (s->kind == 'T' && first < i) {
            printf("multiple definition of %s in %s, first in %s\n", s->name, s->file, symbols[first].file);
            problems++;
        }
    }
    if (find_definition(symbols, count, "main") == -1) {
        printf("undefined reference to main\n");
        problems++;
    }
    if (problems == 0) {
        printf("linked\n");
    }
    return 0;
}
