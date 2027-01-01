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
    p->over = 0;
    p->highest = p->count > 0 ? p->values[0] : 0;
    for (int i = 0; i < p->count; i++) {
        if (p->values[i] > p->limit) {
            p->over++;
        }
        if (p->values[i] > p->highest) {
            p->highest = p->values[i];
        }
    }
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

    part parts[THREADS];
    pthread_t threads[THREADS];
    int started = 0;
    int begin = 0;
    for (int i = 0; i < THREADS; i++) {
        int end = (int)((long)count * (i + 1) / THREADS);
        parts[i] = (part){.values = values + begin, .count = end - begin, .limit = limit};
        begin = end;
        if (pthread_create(&threads[i], NULL, measure, &parts[i]) != 0) {
            break;
        }
        started++;
    }
    for (int i = 0; i < started; i++) {
        pthread_join(threads[i], NULL);
    }
    if (started < THREADS) {
        free(values);
        return 1;
    }

    int over = 0;
    const part *best = NULL;
    for (int i = 0; i < THREADS; i++) {
        over += parts[i].over;
        if (parts[i].count > 0 && (best == NULL || parts[i].highest > best->highest)) {
            best = &parts[i];
        }
    }
    printf("over %d: %d\n", limit, over);
    if (best != NULL) {
        printf("highest: %d\n", best->highest);
    } else {
        printf("nothing measured\n");
    }
    free(values);
    return 0;
}
