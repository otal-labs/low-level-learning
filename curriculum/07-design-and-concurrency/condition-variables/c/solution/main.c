#include <pthread.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>

enum { SIZE = 4, WORKERS = 3, WORD = 32 };

// A queue of words between threads. Holds at most SIZE of them.
typedef struct {
    pthread_mutex_t lock;
    pthread_cond_t not_empty;
    pthread_cond_t not_full;
    char words[SIZE][WORD];
    int first;
    int count;
    int most;       // the most words that were ever in it
    bool closed;    // no more words will come
} queue;

// Puts a word in, and waits as long as the queue is full.
void queue_push(queue *q, const char *word) {
    pthread_mutex_lock(&q->lock);
    while (q->count == SIZE) {
        pthread_cond_wait(&q->not_full, &q->lock);
    }
    snprintf(q->words[(q->first + q->count) % SIZE], WORD, "%s", word);
    q->count++;
    if (q->count > q->most) {
        q->most = q->count;
    }
    pthread_cond_signal(&q->not_empty);
    pthread_mutex_unlock(&q->lock);
}

// Takes a word out, and waits as long as there is none. Returns false when the queue is closed and
// everything has been taken out.
bool queue_pop(queue *q, char *word) {
    pthread_mutex_lock(&q->lock);
    while (q->count == 0 && !q->closed) {
        pthread_cond_wait(&q->not_empty, &q->lock);
    }
    bool found = q->count > 0;
    if (found) {
        memcpy(word, q->words[q->first], WORD);
        q->first = (q->first + 1) % SIZE;
        q->count--;
        pthread_cond_signal(&q->not_full);
    }
    pthread_mutex_unlock(&q->lock);
    return found;
}

// Says that no more words will come.
void queue_close(queue *q) {
    pthread_mutex_lock(&q->lock);
    q->closed = true;
    pthread_cond_broadcast(&q->not_empty);
    pthread_mutex_unlock(&q->lock);
}

typedef struct {
    queue *queue;
    int words;
    int letters;
} worker;

void *work(void *arg) {
    worker *w = arg;
    char word[WORD];
    while (queue_pop(w->queue, word)) {
        w->words++;
        w->letters += (int)strlen(word);
    }
    return NULL;
}

int main(void) {
    queue q = {.first = 0};
    pthread_mutex_init(&q.lock, NULL);
    pthread_cond_init(&q.not_empty, NULL);
    pthread_cond_init(&q.not_full, NULL);

    pthread_t threads[WORKERS];
    worker workers[WORKERS] = {0};
    int started = 0;
    while (started < WORKERS) {
        workers[started].queue = &q;
        if (pthread_create(&threads[started], NULL, work, &workers[started]) != 0) {
            break;
        }
        started++;
    }
    if (started == 0) {
        return 1;
    }

    char word[WORD];
    while (scanf("%31s", word) == 1) {
        queue_push(&q, word);
    }
    queue_close(&q);

    int words = 0;
    int letters = 0;
    for (int i = 0; i < started; i++) {
        pthread_join(threads[i], NULL);
        words += workers[i].words;
        letters += workers[i].letters;
    }
    printf("%d words, %d letters\n", words, letters);
    printf("%s\n", q.most <= SIZE ? "never too full" : "too full");
    pthread_cond_destroy(&q.not_full);
    pthread_cond_destroy(&q.not_empty);
    pthread_mutex_destroy(&q.lock);
    return 0;
}
