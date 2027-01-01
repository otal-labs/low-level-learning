#include <stdio.h>
#include <string.h>

#define MAX 50

struct place {
    int row;
    int col;
};

struct maze {
    char fields[MAX][MAX + 2];
    int rows;
    int cols;
};

void read_maze(struct maze *m) {
    m->rows = 0;
    while (m->rows < MAX && fgets(m->fields[m->rows], sizeof m->fields[0], stdin) != NULL) {
        m->fields[m->rows][strcspn(m->fields[m->rows], "\n")] = '\0';
        m->rows++;
    }
    m->cols = (int)strlen(m->fields[0]);
}

struct place find(const struct maze *m, char wanted) {
    for (int row = 0; row < m->rows; row++) {
        for (int col = 0; col < m->cols; col++) {
            if (m->fields[row][col] == wanted) {
                return (struct place){row, col};
            }
        }
    }
    return (struct place){-1, -1};
}

// The fewest steps from S to E, or -1 if there is no way.
int shortest_way(const struct maze *m) {
    const int row_step[4] = {-1, 1, 0, 0};
    const int col_step[4] = {0, 0, -1, 1};

    int distance[MAX][MAX];
    for (int row = 0; row < m->rows; row++) {
        for (int col = 0; col < m->cols; col++) {
            distance[row][col] = -1;
        }
    }

    struct place queue[MAX * MAX];
    int first = 0;
    int end = 0;
    struct place start = find(m, 'S');
    distance[start.row][start.col] = 0;
    queue[end++] = start;

    while (first < end) {
        struct place here = queue[first++];
        if (m->fields[here.row][here.col] == 'E') {
            return distance[here.row][here.col];
        }
        for (int d = 0; d < 4; d++) {
            struct place next = {here.row + row_step[d], here.col + col_step[d]};
            if (next.row < 0 || next.row >= m->rows || next.col < 0 || next.col >= m->cols) {
                continue;
            }
            if (m->fields[next.row][next.col] == '#' || distance[next.row][next.col] != -1) {
                continue;
            }
            distance[next.row][next.col] = distance[here.row][here.col] + 1;
            queue[end++] = next;
        }
    }
    return -1;
}

int main(void) {
    struct maze m = {.rows = 0};
    read_maze(&m);
    int steps = shortest_way(&m);
    if (steps == -1) {
        printf("no way\n");
    } else {
        printf("%d steps\n", steps);
    }
    return 0;
}
