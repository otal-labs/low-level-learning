#include <stdio.h>

#define MAX 100

void print_part(const int values[], int from, int to) {
    for (int i = from; i < to; i++) {
        printf("%d ", values[i]);
    }
    printf("\n");
}

// Joins the sorted parts from..middle and middle..to, then prints the joined part.
void merge(int values[], int from, int middle, int to) {
    int joined[MAX];
    int i = from;
    int j = middle;
    for (int k = 0; k < to - from; k++) {
        if (j == to || (i < middle && values[i] >= values[j])) {
            joined[k] = values[i];
            i++;
        } else {
            joined[k] = values[j];
            j++;
        }
    }
    for (int k = 0; k < to - from; k++) {
        values[from + k] = joined[k];
    }
    print_part(values, from, to);
}

void merge_sort(int values[], int from, int to) {
    if (to - from < 2) {
        return;
    }
    int middle = from + (to - from) / 2;
    merge_sort(values, from, middle);
    merge_sort(values, middle, to);
    merge(values, from, middle, to);
}

int main(void) {
    int values[MAX];
    int count = 0;
    while (count < MAX && scanf("%d", &values[count]) == 1) {
        count++;
    }

    merge_sort(values, 0, count);
    printf("Sorted: ");
    print_part(values, 0, count);
    return 0;
}
