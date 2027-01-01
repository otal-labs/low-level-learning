#include <stdbool.h>
#include <stdio.h>

#define MARKS 3
#define MAX_STUDENTS 30

struct student {
    char name[20];
    int marks[MARKS];
};

bool read_student(struct student students[], int index) {
    if (scanf("%19s", students[index].name) != 1) {
        return false;
    }
    for (int i = 0; i < MARKS; i++) {
        if (scanf("%d", &students[index].marks[i]) != 1) {
            return false;
        }
    }
    return true;
}

bool marks_valid(struct student s) {
    for (int i = 0; i < MARKS; i++) {
        if (s.marks[i] < 0 || s.marks[i] > 100) {
            return false;
        }
    }
    return true;
}

double average(struct student s) {
    int total = 0;
    for (int i = 0; i < MARKS; i++) {
        total += s.marks[i];
    }
    return (double)total / MARKS;
}

char grade(double average) {
    if (average >= 85) {
        return 'A';
    }
    if (average >= 70) {
        return 'B';
    }
    if (average >= 50) {
        return 'C';
    }
    return 'F';
}

int main(void) {
    struct student students[MAX_STUDENTS];
    int count = 0;
    while (count < MAX_STUDENTS && read_student(students, count)) {
        if (marks_valid(students[count])) {
            count++;
        } else {
            printf("Skipped %s\n", students[count].name);
        }
    }
    if (count == 0) {
        printf("No students\n");
        return 0;
    }

    int best = 0;
    int passed = 0;
    double sum = 0;
    for (int i = 0; i < count; i++) {
        double mine = average(students[i]);
        printf("%-12s%6.1f %c\n", students[i].name, mine, grade(mine));
        sum += mine;
        if (grade(mine) != 'F') {
            passed++;
        }
        if (mine > average(students[best])) {
            best = i;
        }
    }
    printf("Class average: %.1f\n", sum / count);
    printf("Best: %s\n", students[best].name);
    printf("Passed: %d of %d\n", passed, count);
    return 0;
}
