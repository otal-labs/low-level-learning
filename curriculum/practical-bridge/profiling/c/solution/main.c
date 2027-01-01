#include <stdio.h>
#include <string.h>

struct function {
    char name[31];
    int self;
    int total;
};

// Returns the index of the function, which is added if it is new.
static int find_or_add(struct function functions[], int *count, const char *name) {
    for (int i = 0; i < *count; i++) {
        if (strcmp(functions[i].name, name) == 0) {
            return i;
        }
    }
    snprintf(functions[*count].name, sizeof functions[*count].name, "%s", name);
    (*count)++;
    return *count - 1;
}

static int contains(const int values[], int count, int value) {
    for (int i = 0; i < count; i++) {
        if (values[i] == value) {
            return 1;
        }
    }
    return 0;
}

int main(void) {
    struct function functions[50] = {0};
    int count = 0;
    int all = 0;
    char stack[400];
    int samples = 0;
    while (scanf("%399s %d", stack, &samples) == 2) {
        all += samples;
        int seen[10];
        int depth = 0;
        int last = 0;
        char *name = stack;
        while (name != NULL) {
            char *end = strchr(name, ';');
            if (end != NULL) {
                *end = '\0';
            }
            last = find_or_add(functions, &count, name);
            if (!contains(seen, depth, last)) {
                functions[last].total += samples;
                seen[depth] = last;
                depth++;
            }
            name = end == NULL ? NULL : end + 1;
        }
        functions[last].self += samples;
    }

    if (count == 0) {
        printf("no samples\n");
        return 0;
    }
    int hottest = 0;
    for (int i = 0; i < count; i++) {
        printf("%s %d %d\n", functions[i].name, functions[i].self, functions[i].total);
        if (functions[i].self > functions[hottest].self) {
            hottest = i;
        }
    }
    printf("hottest: %s %d%%\n", functions[hottest].name, functions[hottest].self * 100 / all);
    return 0;
}
