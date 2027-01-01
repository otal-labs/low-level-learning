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
    // TODO: check the sizes, ask for memory, and read every value
    if (scanf("%d %d", &t->rows, &t->columns) != 2) {
        return BAD_SIZE;
    }
    return OK;
}

int main(void) {
    struct table t = {0};
    enum status status = load_table(&t);
    if (status == BAD_SIZE) {
        printf("error: bad size\n");
    }
    // TODO: the other errors
    // TODO: work out the sums in memory from the heap, and print them
    free(t.values);
    return 0;
}
