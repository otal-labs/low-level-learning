#include <stdio.h>

int checks = 0;
int failures = 0;

#define CHECK(condition) \
    do { \
        checks++; \
        if (condition) { \
            printf("ok: %s\n", #condition); \
        } else { \
            failures++; \
            printf("failed: %s\n", #condition); \
        } \
    } while (0)

int main(void) {
    int a, b;
    if (scanf("%d %d", &a, &b) != 2) {
        return 1;
    }
    CHECK(a < b);
    CHECK(a + b > 10);
    if (a != 0)
        CHECK(b % a == 0);
    else
        printf("skipped\n");
    printf("%d of %d failed\n", failures, checks);
    return 0;
}
