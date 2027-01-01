# Files

When a program ends, all of its memory is gone. What should still be there tomorrow has to go into a file. The functions
for that look like the ones you know. What is new is that a file belongs to the world outside: it may be missing, full,
half written, or made by somebody who wants your program to fail.

## Open, write, close

```c run
#include <stdio.h>

int main(void) {
    FILE *out = fopen("diary.txt", "w");
    if (out == NULL) {
        printf("cannot write the diary\n");
        return 1;
    }
    fprintf(out, "Monday: rain\n");
    fprintf(out, "Tuesday: more rain\n");
    if (fclose(out) != 0) {
        printf("the diary was not saved\n");
        return 1;
    }

    FILE *in = fopen("diary.txt", "r");
    if (in == NULL) {
        printf("cannot read the diary\n");
        return 1;
    }
    char line[100];
    int number = 0;
    while (fgets(line, sizeof line, in) != NULL) {
        number++;
        printf("%d %s", number, line);
    }
    fclose(in);
    return 0;
}
```

```output
1 Monday: rain
2 Tuesday: more rain
```

`fopen` returns a `FILE *`, or `NULL`. You never look inside a `FILE`. You only hand its address to the other functions.
`stdin` and `stdout` are of the same type, and are open when your program starts. So `fprintf(out, ...)` and `fgets(...,
in)` are the functions you know, with a choice of the file.

The second argument is the mode:

| Mode | Meaning |
| --- | --- |
| `"r"` | read. The file must exist |
| `"w"` | write. **Whatever was in it is gone at once** |
| `"a"` | append. Everything goes to the end |

Every `fopen` that worked needs its `fclose`, as every `malloc` needs a `free`. For a file you have written, look at
what `fclose` returns. `fprintf` puts the text into a piece of memory first, a **buffer**, because many small trips to
the disk are slow. The last of it is written by `fclose`. If the disk is full, that may be the moment when you find out.

## Why did it fail?

`fopen` only says `NULL`. The reason is in `errno`, which you can use like a global variable. It holds the number of the
last error. `strerror` turns the number into a sentence.

```c run
#include <errno.h>
#include <stdio.h>
#include <string.h>

int main(void) {
    FILE *in = fopen("settings/colors.txt", "r");
    if (in == NULL) {
        printf("cannot open settings/colors.txt: %s\n", strerror(errno));
        return 0;
    }
    fclose(in);
    return 0;
}
```

```output
cannot open settings/colors.txt: No such file or directory
```

Say **what** you tried, on **which** file, and **why** it failed. "Error opening file" helps nobody.

Look at `errno` only after a function has told you that it failed, and before you call anything else. A function that
worked does not set it back to zero, so an old number may still be there.

## Bytes instead of text

`fprintf(out, "%d", 1000000)` writes seven characters. In memory the same number has four bytes. `fwrite` writes bytes
as they are, and `fread` reads them back.

```c run
#include <stdio.h>

int main(void) {
    int heights[4] = {12, 1000000, -7, 0};
    FILE *f = fopen("heights.bin", "wb");
    if (f == NULL) {
        return 1;
    }
    size_t written = fwrite(heights, sizeof heights[0], 4, f);
    if (fclose(f) != 0 || written != 4) {
        return 1;
    }

    int back[10];
    f = fopen("heights.bin", "rb");
    if (f == NULL) {
        return 1;
    }
    size_t count = fread(back, sizeof back[0], 10, f);
    fclose(f);
    printf("asked for 10, got %zu\n", count);
    printf("the second is %d\n", back[1]);
    return 0;
}
```

```output
asked for 10, got 4
the second is 1000000
```

Both take an address, the size of one element, how many, and the file. Both return how many whole elements it really
was. The `b` in the mode says "binary". On Linux it changes nothing. On Windows, a text file has its line ends
translated, and that would damage your bytes.

**The number that `fread` returns is the most important thing in this lesson.** You asked for ten and got four, and that
is no error. `back[4]` to `back[9]` have never been written. Whoever ignores the return value works with rubbish. It can
be smaller because the file is over or because reading failed. `feof(f)` and `ferror(f)` tell you which of the two it
was, afterwards.

They tell you **afterwards**. This loop is a classic mistake:

```c
while (!feof(f)) {          // wrong
    fread(&value, sizeof value, 1, f);
    use(value);
}
```

`feof` is true only after a read has hit the end. So the loop runs once more after the last value and uses it twice. Let
the read itself be the condition: `while (fread(&value, sizeof value, 1, f) == 1)`.

## A format of your own

A file of raw `int`s says nothing about itself. Give your program a photo by mistake, and it reads the photo as heights.
So file formats begin with a **header** (the same word as for a `.h` file, and another thing): a few fixed bytes that
say what this is, called the **magic**, then a version or a count, then the data.

```memory
{"areas": [
  {"row": true, "cells": [
    {"value": "H G T 1", "bytes": 4},
    {"value": "04 00 00 00", "bytes": 4},
    {"value": "the first value ...", "bytes": 5}], "note": "Bytes 0 to 3 are the magic, bytes 4 to 7 the count, here 4. The values begin at byte 8."}
]}
```

You can look at any file like this. The tool is called `xxd`, or `hexdump -C`.

In which order do the four bytes of the count stand? An ordinary PC keeps the lowest byte first, which is called
**little endian**. Some computers do it the other way round. When you write an `int` with `fwrite`, you write it the way
your computer keeps it. If others should be able to read the file, do not leave that open. Decide on an order, and write
byte by byte with the shifts you know:

```c run
#include <stdint.h>
#include <stdio.h>

// Stores value in 4 bytes, the lowest first, on every computer.
void put_u32(unsigned char *to, uint32_t value) {
    for (int i = 0; i < 4; i++) {
        to[i] = (value >> (8 * i)) & 0xff;
    }
}

uint32_t get_u32(const unsigned char *from) {
    uint32_t value = 0;
    for (int i = 0; i < 4; i++) {
        value |= (uint32_t)from[i] << (8 * i);
    }
    return value;
}

int main(void) {
    unsigned char bytes[4];
    put_u32(bytes, 1000);
    printf("%02x %02x %02x %02x\n", bytes[0], bytes[1], bytes[2], bytes[3]);
    printf("%u\n", get_u32(bytes));
    return 0;
}
```

```output
e8 03 00 00
1000
```

1000 is `0x3e8`, so `e8` is the low byte. For the same reason, and because of the padding, do not write a whole struct
with `fwrite` into a file that should last.

## Do not believe the file

The count in the header comes from outside. Suppose it says four thousand million, or 4 when only two values follow. A
program that trusts it asks for a gigantic piece of memory, or reads past the end of an array. So check everything:

1. Did you get the whole header? Is the magic right?
2. Is the count within a limit that makes sense for you?
3. Did `fread` return as many values as the header promised?

The first two look like this for the file of heights. `memcmp` compares bytes, and gives 0 when they are equal:

```c
unsigned char header[8];
if (fread(header, 1, sizeof header, f) != sizeof header
        || memcmp(header, "HGT1", 4) != 0) {
    return -1;    // not one of our files
}
uint32_t count = get_u32(header + 4);
if (count > room) {
    return -1;    // more than the array can take
}
```

If the answer is no, say so and stop. And close the file on this way out too. A file that was cut off in the middle is not rare. It is what is left when the
power fails while a program is writing.

## Remember

- `fopen` can fail. Report the file and `strerror(errno)`.
- `"w"` empties the file at once.
- Always use what `fread` and `fwrite` return. For `fread`, less than you asked for is normal.
- Never loop on `!feof(f)`. Loop on the read.
- A header with a magic and a count, bytes in an order you chose, and no trust in any of it.
