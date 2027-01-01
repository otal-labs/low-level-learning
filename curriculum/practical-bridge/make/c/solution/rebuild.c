#include "rebuild.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static int compare_names(const void *a, const void *b) {
    return strcmp(a, b);
}

int print_rebuilt(const char *file) {
    char command[200];
    snprintf(command, sizeof command, "make -n -W %s", file);
    // popen starts a command and lets us read what it prints, like a file.
    FILE *out = popen(command, "r");
    if (out == NULL) {
        return 1;
    }
    char names[50][64];
    int count = 0;
    char word[1024];
    while (count < 50 && fscanf(out, "%1023s", word) == 1) {
        size_t length = strlen(word);
        if (length > 2 && length < sizeof names[0] && strcmp(word + length - 2, ".c") == 0) {
            strcpy(names[count], word);
            count++;
        }
    }
    int failed = pclose(out) != 0;
    qsort(names, count, sizeof names[0], compare_names);
    for (int i = 0; i < count; i++) {
        if (i == 0 || strcmp(names[i], names[i - 1]) != 0) {
            printf("%s\n", names[i]);
        }
    }
    return failed;
}
