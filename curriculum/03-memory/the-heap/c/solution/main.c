#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int n, m;
    if (scanf("%d", &n) != 1 || n < 1) {
        return 1;
    }
    int *weights = malloc(n * sizeof *weights);
    if (weights == NULL) {
        return 1;
    }
    for (int i = 0; i < n; i++) {
        if (scanf("%d", &weights[i]) != 1) {
            free(weights);
            return 1;
        }
    }
    if (scanf("%d", &m) != 1 || m < 0) {
        free(weights);
        return 1;
    }
    int *more = realloc(weights, (n + m) * sizeof *weights);
    if (more == NULL) {
        free(weights);
        return 1;
    }
    weights = more;
    for (int i = n; i < n + m; i++) {
        if (scanf("%d", &weights[i]) != 1) {
            free(weights);
            return 1;
        }
    }
    printf("%d parcels\n", n + m);
    for (int i = n + m - 1; i >= 0; i--) {
        printf("%d", weights[i]);
        if (i > 0) {
            printf(" ");
        }
    }
    printf("\n");
    free(weights);
    return 0;
}
