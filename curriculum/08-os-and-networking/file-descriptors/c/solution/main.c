#include <fcntl.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

#define BUFFER_SIZE 16

// Writes everything, however many steps it takes. Returns false for an error.
static bool write_all(int fd, const char *data, size_t size) {
    while (size > 0) {
        ssize_t written = write(fd, data, size);
        if (written == -1) {
            return false;
        }
        data += written;
        size -= (size_t)written;
    }
    return true;
}

// Copies the standard input to the standard output and to the file. Returns 0, or 1 if something failed.
static int copy(const char *name, bool append) {
    int file = open(name, O_WRONLY | O_CREAT | (append ? O_APPEND : O_TRUNC), 0644);
    if (file == -1) {
        printf("cannot open %s\n", name);
        return 1;
    }
    char buffer[BUFFER_SIZE];
    ssize_t count = 0;
    bool ok = true;
    while (ok && (count = read(STDIN_FILENO, buffer, sizeof buffer)) > 0) {
        ok = write_all(STDOUT_FILENO, buffer, (size_t)count) && write_all(file, buffer, (size_t)count);
    }
    if (close(file) == -1) {
        ok = false;
    }
    return ok && count == 0 ? 0 : 1;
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
