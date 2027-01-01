#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>

enum { THREADS = 4 };

// What one thread has to do, and what it found.
typedef struct {
    const int *values;
    int count;
    int limit;
    int over;       // how many values are above the limit
    int highest;    // the highest value, only meaningful if count is above 0
} part;

void *measure(void *arg) {
    part *p = arg;
    // TODO: go through the values of this part
    p->over = 0;
    p->highest = p->count > 0 ? p->values[0] : 0;
    return NULL;
}

int main(void) {
    int count = 0;
    int limit = 0;
    if (scanf("%d %d", &count, &limit) != 2 || count < 0) {
        return 1;
    }
    int *values = malloc((count + 1) * sizeof *values);
    if (values == NULL) {
        return 1;
    }
    for (int i = 0; i < count; i++) {
        if (scanf("%d", &values[i]) != 1) {
            free(values);
            return 1;
        }
    }

    // TODO: cut the values into THREADS parts, start a thread for each, wait for all of them,
    // and put the results together. This does everything in one thread.
    part all = {.values = values, .count = count, .limit = limit};
    measure(&all);
    printf("over %d: %d\n", limit, all.over);
    free(values);
    return 0;
}
