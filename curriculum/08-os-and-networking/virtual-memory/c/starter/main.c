#include <stdio.h>
#include <stdlib.h>
#include <sys/mman.h>
#include <sys/wait.h>
#include <unistd.h>

#define MAX_VALUES 100000
#define MAX_WORKERS 8

// Adds up the values with several processes and prints the sums. Returns 0, or 1 if something failed.
static int sum_with_processes(const long values[], int count, int workers) {
    // TODO: shared memory, the children, and then the results
    (void)values;
    (void)count;
    (void)workers;
    return 0;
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
