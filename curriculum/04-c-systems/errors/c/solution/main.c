#include <stdio.h>
#include <stdlib.h>

enum status { OK, BAD_SIZE, MISSING_VALUE, BAD_VALUE, NO_MEMORY };

// A table owns values, row after row. row and column say where an error was.
struct table {
    int rows;
    int columns;
    int *values;
    int row;
    int column;
};

// load_table reads a table from stdin. The caller frees t->values, after an error too.
enum status load_table(struct table *t) {
    if (scanf("%d %d", &t->rows, &t->columns) != 2) {
        return BAD_SIZE;
    }
    if (t->rows < 1 || t->rows > 1000 || t->columns < 1 || t->columns > 1000) {
        return BAD_SIZE;
    }
    t->values = malloc((size_t)t->rows * t->columns * sizeof *t->values);
    if (t->values == NULL) {
        return NO_MEMORY;
    }
    for (int i = 0; i < t->rows * t->columns; i++) {
        t->row = i / t->columns + 1;
        t->column = i % t->columns + 1;
        int got = scanf("%d", &t->values[i]);
        if (got == EOF) {
            return MISSING_VALUE;
        }
        if (got != 1) {
            return BAD_VALUE;
        }
    }
    return OK;
}

void report(enum status status, const struct table *t) {
    switch (status) {
    case OK:
        break;
    case BAD_SIZE:
        printf("error: bad size\n");
        break;
    case MISSING_VALUE:
        printf("error: missing value at row %d column %d\n", t->row, t->column);
        break;
    case BAD_VALUE:
        printf("error: bad value at row %d column %d\n", t->row, t->column);
        break;
    case NO_MEMORY:
        printf("error: no memory\n");
        break;
    }
}

int main(void) {
    struct table t = {0};
    long long *sums = NULL;

    enum status status = load_table(&t);
    if (status != OK) {
        goto cleanup;
    }
    sums = calloc(t.rows, sizeof *sums);
    if (sums == NULL) {
        status = NO_MEMORY;
        goto cleanup;
    }
    for (int i = 0; i < t.rows * t.columns; i++) {
        sums[i / t.columns] += t.values[i];
    }
    for (int row = 0; row < t.rows; row++) {
        printf("%lld\n", sums[row]);
    }

cleanup:
    report(status, &t);
    free(sums);
    free(t.values);
    return 0;
}
