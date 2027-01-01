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
    // TODO
    struct place start = find(m, 'S');
    return start.row;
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
