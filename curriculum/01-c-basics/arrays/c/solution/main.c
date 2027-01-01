#include <stdio.h>

#define MAX_DAYS 31

double average(const int values[], int count) {
    int total = 0;
    for (int i = 0; i < count; i++) {
        total += values[i];
    }
    return (double)total / count;
}

// The index of the largest value, the first one if there are several.
int index_of_largest(const int values[], int count) {
    int largest = 0;
    for (int i = 1; i < count; i++) {
        if (values[i] > values[largest]) {
            largest = i;
        }
    }
    return largest;
}

int main(void) {
    int rain[MAX_DAYS];
    int count = 0;
    while (count < MAX_DAYS && scanf("%d", &rain[count]) == 1) {
        count++;
    }
    if (count == 0) {
        printf("No days\n");
        return 0;
    }

    double usual = average(rain, count);
    int above = 0;
    for (int i = 0; i < count; i++) {
        if (rain[i] > usual) {
            above++;
        }
    }

    printf("Average: %.2f\n", usual);
    printf("Above average: %d\n", above);
    printf("Wettest day: %d\n", index_of_largest(rain, count) + 1);
    return 0;
}
