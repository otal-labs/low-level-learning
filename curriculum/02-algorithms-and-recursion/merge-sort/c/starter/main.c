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
    // TODO: join them
    (void)middle;
    print_part(values, from, to);
}

void merge_sort(int values[], int from, int to) {
    // TODO: split and sort both halves
    merge(values, from, from, to);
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
