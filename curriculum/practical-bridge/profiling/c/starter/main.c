#include <stdio.h>
#include <string.h>

struct function {
    char name[31];
    int self;
    int total;
};

int main(void) {
    struct function functions[50] = {0};
    int count = 0;
    char stack[400];
    int samples = 0;
    while (scanf("%399s %d", stack, &samples) == 2) {
        // TODO: cut the stack into names, and add the samples to their functions
    }

    for (int i = 0; i < count; i++) {
        printf("%s %d %d\n", functions[i].name, functions[i].self, functions[i].total);
    }
    // TODO: the hottest function, or "no samples"
    return 0;
}
