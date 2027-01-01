#include <stdio.h>

#define MAX 50

int coldest(const int values[], int count) {
    int result = values[0];
    for (int i = 1; i <= count; i++) {
        if (values[i] < result) {
            result = values[i];
        }
    }
    return result;
}

int warmest(const int values[], int count) {
    int result = 0;
    for (int i = 0; i < count; i++) {
        if (values[i] > result) {
            result = values[i];
        }
    }
    return result;
}

double average(const int values[], int count) {
    int total = 0;
    for (int i = 0; i < count; i++) {
        total += values[i];
    }
    return total / count;
}

// TODO: find the four mistakes in this program
int main(void) {
    int degrees[MAX] = {0};
    int count = 0;
    while (count < MAX && scanf("%d", &degrees[count]) == 1) {
        count++;
    }
    if (count = 0) {
        printf("No readings\n");
        return 0;
    }

    printf("Coldest: %d\n", coldest(degrees, count));
    printf("Warmest: %d\n", warmest(degrees, count));
    printf("Average: %.1f\n", average(degrees, count));
    return 0;
}
