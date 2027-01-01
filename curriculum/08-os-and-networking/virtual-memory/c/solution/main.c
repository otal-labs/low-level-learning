#include <stdio.h>
#include <stdlib.h>
#include <sys/mman.h>
#include <sys/wait.h>
#include <unistd.h>

#define MAX_VALUES 100000
#define MAX_WORKERS 8

struct result {
    int count;
    long sum;
};

static struct result add_up(const long values[], int count, int first, int step) {
    struct result r = {0};
    for (int i = first; i < count; i += step) {
        r.count++;
        r.sum += values[i];
    }
    return r;
}

// Adds up the values with several processes and prints the sums. Returns 0, or 1 if something failed.
static int sum_with_processes(const long values[], int count, int workers) {
    size_t size = (size_t)workers * sizeof(struct result);
    struct result *results = mmap(NULL, size, PROT_READ | PROT_WRITE, MAP_SHARED | MAP_ANONYMOUS, -1, 0);
    if (results == MAP_FAILED) {
        perror("mmap");
        return 1;
    }
    int started = 0;
    while (started < workers) {
        pid_t child = fork();
        if (child == -1) {
            perror("fork");
            break;
        }
        if (child == 0) {
            results[started] = add_up(values, count, started, workers);
            _exit(0);
        }
        started++;
    }
    for (int i = 0; i < started; i++) {
        wait(NULL);
    }
    if (started == workers) {
        long total = 0;
        for (int i = 0; i < workers; i++) {
            printf("worker %d: %d values, %ld\n", i, results[i].count, results[i].sum);
            total += results[i].sum;
        }
        printf("total %ld\n", total);
    }
    munmap(results, size);
    return started == workers ? 0 : 1;
}

int main(void) {
    static long values[MAX_VALUES];
    int workers = 0;
    if (scanf("%d", &workers) != 1 || workers < 1 || workers > MAX_WORKERS) {
        printf("1 to %d workers\n", MAX_WORKERS);
        return 1;
    }
    int count = 0;
    while (count < MAX_VALUES && scanf("%ld", &values[count]) == 1) {
        count++;
    }
    return sum_with_processes(values, count, workers);
}
