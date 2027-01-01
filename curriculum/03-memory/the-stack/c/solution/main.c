#include <stdio.h>

void make_label(char *out, size_t size, const char *name, int number) {
    snprintf(out, size, "%s-%03d", name, number);
}

int main(void) {
    char labels[2][32];
    for (int i = 0; i < 2; i++) {
        char name[21];
        int number;
        if (scanf("%20s %d", name, &number) != 2) {
            return 1;
        }
        make_label(labels[i], sizeof labels[i], name, number);
    }
    for (int i = 0; i < 2; i++) {
        printf("[%s]\n", labels[i]);
    }
    return 0;
}
