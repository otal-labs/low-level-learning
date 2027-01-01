#include <stdio.h>
#include <string.h>

static int add(int a, int b) {
    return a + b;
}

static int sub(int a, int b) {
    return a - b;
}

static int mul(int a, int b) {
    return a * b;
}

static int min(int a, int b) {
    return a < b ? a : b;
}

static int max(int a, int b) {
    return a > b ? a : b;
}

struct command {
    const char *name;
    int (*run)(int, int);
};

static const struct command commands[] = {
    {"add", add}, {"sub", sub}, {"mul", mul}, {"min", min}, {"max", max},
};

static const size_t command_count = sizeof commands / sizeof commands[0];

static const struct command *find(const char *name) {
    for (size_t i = 0; i < command_count; i++) {
        if (strcmp(commands[i].name, name) == 0) {
            return &commands[i];
        }
    }
    return NULL;
}

int main(void) {
    char name[16];
    while (scanf("%15s", name) == 1) {
        if (strcmp(name, "help") == 0) {
            for (size_t i = 0; i < command_count; i++) {
                printf("%s%s", i > 0 ? " " : "", commands[i].name);
            }
            printf("\n");
            continue;
        }
        int a, b;
        if (scanf("%d %d", &a, &b) != 2) {
            return 1;
        }
        const struct command *command = find(name);
        if (command == NULL) {
            printf("unknown: %s\n", name);
        } else {
            printf("%d\n", command->run(a, b));
        }
    }
    return 0;
}
