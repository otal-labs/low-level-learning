#include <fcntl.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

#define BUFFER_SIZE 16

// Copies the standard input to the standard output and to the file. Returns 0, or 1 if something failed.
static int copy(const char *name, bool append) {
    // TODO: open the file, copy in a loop, close it
    (void)name;
    (void)append;
    return 0;
}

static int show_file(const char *name) {
    FILE *in = fopen(name, "r");
    if (in == NULL) {
        printf("there is no %s\n", name);
        return 1;
    }
    char text[1000];
    size_t count = fread(text, 1, sizeof text, in);
    fclose(in);
    printf("%s has %zu bytes:\n", name, count);
    fwrite(text, 1, count, stdout);
    return 0;
}

int main(int argc, char *argv[]) {
    FILE *diary = fopen("diary.txt", "w");
    if (diary == NULL) {
        return 1;
    }
    fprintf(diary, "old text\n");
    fclose(diary);

    bool append = argc == 3 && strcmp(argv[1], "-a") == 0;
    const char *name = argc > 1 ? argv[argc - 1] : "list.txt";
    if (copy(name, append) != 0) {
        return 0;
    }
    return show_file(name);
}
