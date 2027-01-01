#include <stdint.h>
#include <stdio.h>
#include <string.h>

#define PATH "scores.bin"
#define ROOM 50

// put_u32 stores a value in 4 bytes, the lowest first.
static void put_u32(unsigned char *to, uint32_t value) {
    for (int i = 0; i < 4; i++) {
        to[i] = (value >> (8 * i)) & 0xff;
    }
}

// get_u32 makes the value out of the 4 bytes again.
static uint32_t get_u32(const unsigned char *from) {
    uint32_t value = 0;
    for (int i = 0; i < 4; i++) {
        value |= (uint32_t)from[i] << (8 * i);
    }
    return value;
}

// save writes the scores to path. It returns 1, or 0 when something failed.
int save(const char *path, const uint32_t *scores, uint32_t count) {
    FILE *f = fopen(path, "wb");
    if (f == NULL) {
        return 0;
    }
    unsigned char header[8] = {'S', 'C', 'R', '1'};
    put_u32(header + 4, count);
    int ok = fwrite(header, 1, sizeof header, f) == sizeof header;
    for (uint32_t i = 0; ok && i < count; i++) {
        unsigned char bytes[4];
        put_u32(bytes, scores[i]);
        ok = fwrite(bytes, 1, sizeof bytes, f) == sizeof bytes;
    }
    return fclose(f) == 0 && ok;
}

// read_scores does the work of load, with a file that is open.
static int read_scores(FILE *f, uint32_t *scores, uint32_t room) {
    unsigned char header[8];
    if (fread(header, 1, sizeof header, f) != sizeof header || memcmp(header, "SCR1", 4) != 0) {
        return -1;
    }
    uint32_t count = get_u32(header + 4);
    if (count > room) {
        return -1;
    }
    for (uint32_t i = 0; i < count; i++) {
        unsigned char bytes[4];
        if (fread(bytes, 1, sizeof bytes, f) != sizeof bytes) {
            return -1;
        }
        scores[i] = get_u32(bytes);
    }
    return count;
}

// load reads the scores from path. It returns how many there are, or -1 when the file is not good.
int load(const char *path, uint32_t *scores, uint32_t room) {
    FILE *f = fopen(path, "rb");
    if (f == NULL) {
        return -1;
    }
    int count = read_scores(f, scores, room);
    fclose(f);
    return count;
}

// copy_file copies the first size bytes of path to another file.
static void copy_file(const char *path, const char *to, size_t size, unsigned char first) {
    unsigned char bytes[8 + 4 * ROOM];
    FILE *in = fopen(path, "rb");
    FILE *out = fopen(to, "wb");
    if (in != NULL && out != NULL && fread(bytes, 1, size, in) == size) {
        bytes[0] = first;
        fwrite(bytes, 1, size, out);
    }
    if (in != NULL) {
        fclose(in);
    }
    if (out != NULL) {
        fclose(out);
    }
}

// next_number returns the number of the next file to be opened. The system always takes the lowest that is free, so every
// file that is still open moves it up by one.
static int next_number(void) {
    FILE *f = fopen(PATH, "rb");
    if (f == NULL) {
        return -1;
    }
    int number = fileno(f);
    fclose(f);
    return number;
}

int main(void) {
    uint32_t scores[ROOM];
    uint32_t count = 0;
    while (count < ROOM && scanf("%u", &scores[count]) == 1) {
        count++;
    }
    if (!save(PATH, scores, count)) {
        printf("not saved\n");
        return 1;
    }

    unsigned char bytes[8 + 4 * ROOM];
    FILE *f = fopen(PATH, "rb");
    if (f == NULL) {
        return 1;
    }
    size_t size = fread(bytes, 1, sizeof bytes, f);
    fclose(f);
    printf("saved %u scores in %zu bytes\n", count, size);
    for (size_t i = 0; i < size && i < 12; i++) {
        printf("%s%02x", i > 0 ? " " : "", bytes[i]);
    }

    uint32_t back[ROOM];
    int before = next_number();
    int loaded = load(PATH, back, ROOM);
    printf("\nloaded:");
    for (int i = 0; i < loaded; i++) {
        printf(" %u", back[i]);
    }
    printf("\n");

    copy_file(PATH, "cut.bin", size - 1, 'S');
    printf("cut off: %s\n", load("cut.bin", back, ROOM) == -1 ? "refused" : "accepted");
    copy_file(PATH, "wrong.bin", size, 'X');
    printf("wrong magic: %s\n", load("wrong.bin", back, ROOM) == -1 ? "refused" : "accepted");
    if (count > 0) {
        printf("no room: %s\n", load(PATH, back, count - 1) == -1 ? "refused" : "accepted");
    }
    printf("left open: %d\n", next_number() - before);
    return 0;
}
