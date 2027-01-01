#include <pthread.h>
#include <stdatomic.h>
#include <stdio.h>

enum { THREADS = 4 };

// What all threads work on.
typedef struct {
    atomic_int next;    // the next number that nobody has looked at yet
    int last;           // only read while the threads run
    atomic_int primes;
    atomic_int most;    // the most divisors that any number had so far
} search;

// How many numbers from 1 to n divide n without a rest.
int divisors(int n) {
    int count = 0;
    for (int d = 1; d <= n; d++) {
        if (n % d == 0) {
            count++;
        }
    }
    return count;
}

// Makes s->most as large as found, if it is smaller. Several threads do this at the same time.
void raise_most(search *s, int found) {
    int seen = atomic_load(&s->most);
    while (found > seen && !atomic_compare_exchange_weak(&s->most, &seen, found)) {
        // seen holds the new value now, so look again
    }
}

void *look(void *arg) {
    search *s = arg;
    for (int n = atomic_fetch_add(&s->next, 1); n <= s->last; n = atomic_fetch_add(&s->next, 1)) {
        int found = divisors(n);
        if (found == 2) {
            atomic_fetch_add(&s->primes, 1);
        }
        raise_most(s, found);
    }
    return NULL;
}

int main(void) {
    int first = 0;
    int last = 0;
    if (scanf("%d %d", &first, &last) != 2 || first < 1) {
        return 1;
    }
    search s = {.last = last};
    atomic_init(&s.next, first);

    pthread_t threads[THREADS];
    int started = 0;
    while (started < THREADS && pthread_create(&threads[started], NULL, look, &s) == 0) {
        started++;
    }
    for (int i = 0; i < started; i++) {
        pthread_join(threads[i], NULL);
    }
    if (started == 0) {
        return 1;
    }
    printf("primes: %d\n", s.primes);
    printf("most divisors: %d\n", s.most);
    return 0;
}
