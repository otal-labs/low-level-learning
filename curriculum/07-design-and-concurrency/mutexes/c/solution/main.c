#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>

enum { BOXES = 5, THREADS = 4, REPEAT = 500 };

typedef struct {
    pthread_mutex_t lock;
    int marbles;    // protected by lock
} box;

typedef struct {
    int from;
    int to;
    int count;
} move;

// What all threads work on.
typedef struct {
    box boxes[BOXES];
    move *moves;
    int move_count;
} game;

typedef struct {
    game *game;
    int number;    // 0 to THREADS - 1
} player;

// Always locks the box with the lower number first, so that two players never wait for each other.
void move_marbles(game *g, move m) {
    if (m.from == m.to) {
        return;
    }
    box *from = &g->boxes[m.from];
    box *to = &g->boxes[m.to];
    box *first = m.from < m.to ? from : to;
    box *second = m.from < m.to ? to : from;
    pthread_mutex_lock(&first->lock);
    pthread_mutex_lock(&second->lock);
    from->marbles -= m.count;
    to->marbles += m.count;
    pthread_mutex_unlock(&second->lock);
    pthread_mutex_unlock(&first->lock);
}

// Player n makes the moves n, n + THREADS, n + 2 * THREADS and so on, each REPEAT times.
void *play(void *arg) {
    player *p = arg;
    for (int i = p->number; i < p->game->move_count; i += THREADS) {
        for (int r = 0; r < REPEAT; r++) {
            move_marbles(p->game, p->game->moves[i]);
        }
    }
    return NULL;
}

int read_moves(game *g) {
    int capacity = 0;
    move m;
    while (scanf("%d %d %d", &m.from, &m.to, &m.count) == 3) {
        if (m.from < 0 || m.from >= BOXES || m.to < 0 || m.to >= BOXES) {
            return 0;
        }
        if (g->move_count == capacity) {
            capacity = capacity == 0 ? 16 : capacity * 2;
            move *bigger = realloc(g->moves, capacity * sizeof *bigger);
            if (bigger == NULL) {
                return 0;
            }
            g->moves = bigger;
        }
        g->moves[g->move_count++] = m;
    }
    return 1;
}

int main(void) {
    game g = {.moves = NULL};
    for (int i = 0; i < BOXES; i++) {
        pthread_mutex_init(&g.boxes[i].lock, NULL);
        g.boxes[i].marbles = 1000;
    }
    if (!read_moves(&g)) {
        printf("bad move\n");
        free(g.moves);
        return 0;
    }

    pthread_t threads[THREADS];
    player players[THREADS];
    for (int i = 0; i < THREADS; i++) {
        players[i] = (player){.game = &g, .number = i};
        if (pthread_create(&threads[i], NULL, play, &players[i]) != 0) {
            exit(1);
        }
    }
    for (int i = 0; i < THREADS; i++) {
        pthread_join(threads[i], NULL);
    }

    int total = 0;
    for (int i = 0; i < BOXES; i++) {
        printf("box %d: %d\n", i, g.boxes[i].marbles);
        total += g.boxes[i].marbles;
        pthread_mutex_destroy(&g.boxes[i].lock);
    }
    printf("total: %d\n", total);
    free(g.moves);
    return 0;
}
