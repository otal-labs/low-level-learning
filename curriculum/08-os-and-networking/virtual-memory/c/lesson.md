# Virtual memory

After a `fork`, parent and child print the address of the same variable. It is the same number. They write different
values to it, and both read back their own. How can one place in memory hold two values? It cannot. The addresses that
your program sees are not places in the memory chips. They are **virtual** addresses, and the processor translates
every one of them, at every access.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## Pages

A table with an entry for every byte would be larger than the memory. So memory is divided into **pages**, usually of
4096 bytes. Each process has a table that says, for each page that it uses, in which **frame** of the real memory it
lies.

```memory
{"areas": [
  {"name": "process A", "cells": [{"label": "page 5", "value": "912", "to": "frame 912"}, {"label": "page 6", "value": "77", "to": "frame 77"}, {"label": "page 7", "value": "not there", "bad": true}]},
  {"name": "process B", "below": true, "cells": [{"label": "page 5", "value": "340", "to": "frame 340"}, {"label": "page 6", "value": "77", "to": "frame 77"}]},
  {"name": "real memory", "cells": [{"label": "frame 912", "value": "data of A"}, {"label": "frame 77", "value": "the same code, shared"}, {"label": "frame 340", "value": "data of B"}]}
]}
```

An address is cut into two parts. The number of the page is translated, and the place inside of the page stays as it
is. With pages of 4096 bytes, the address 20490 is page 5, place 10:

```c run
#include <stdio.h>
#include <unistd.h>

int main(void) {
    long page_size = sysconf(_SC_PAGESIZE);
    long address = 20490;
    printf("a page has %ld bytes\n", page_size);
    printf("%ld is in page %ld at %ld\n", address, address / page_size,
        address % page_size);
    return 0;
}
```

```output mac=other windows=other
a page has 4096 bytes
20490 is in page 5 at 10
```

(On some computers, for example a Mac with Apple's processor, a page has 16384 bytes, and programs of this stage
see 65536 on Windows. So ask, and do not write 4096
into your program.)

This one idea explains a surprising number of things:

- Processes cannot disturb each other. B has no page that leads to frame 912, so it cannot even name it.
- The same library lies in memory once, and a hundred processes have it in their tables.
- Every process believes that it has a large memory of its own, in one piece.

## What a segmentation fault is

Now you can say exactly what happens when a program crashes. The processor looks into the table and finds one of two
things: there is **no entry** for the page, or there is one that **does not permit** this access. Each entry has
permissions: read, write, execute. The processor then stops, and calls the system. The system sees that there is no
good reason for this access, and sends `SIGSEGV`.

A null pointer crashes because page 0 is left empty on purpose. Text in quotes lies in pages that may only be read:

```c crash
#include <stdio.h>

int main(void) {
    char *greeting = "hello";
    greeting[0] = 'J';
    printf("%s\n", greeting);
    return 0;
}
```

```
ERROR: AddressSanitizer: SEGV on unknown address 0x5e02510b0060 …
The signal is caused by a WRITE memory access.
    #0 … in main main.c:5
```

And you see why so many wrong accesses do **not** crash. The system thinks in pages. Behind a small array, the rest of
the page is still yours, as far as the table is concerned. That is the gap the address sanitizer fills.

## Asking for pages

`malloc` has to get its memory from somewhere. For large pieces it calls `mmap`, and so can you:

```c run
#include <stdio.h>
#include <sys/mman.h>

int main(void) {
    size_t size = 1L << 30;
    unsigned char *memory = mmap(NULL, size, PROT_READ | PROT_WRITE,
        MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
    if (memory == MAP_FAILED) {
        perror("mmap");
        return 1;
    }
    printf("the last byte is %d\n", memory[size - 1]);
    memory[size - 1] = 7;
    printf("and now %d\n", memory[size - 1]);
    munmap(memory, size);
    return 0;
}
```

```output
the last byte is 0
and now 7
```

The arguments: at which address (`NULL`: the system chooses), how much, what is permitted, which kind, and for files a
descriptor and a position. **Anonymous** means that no file stands behind it. It fails with `MAP_FAILED`, which is not
`NULL`.

That was a whole gigabyte. How long did it take, and how much memory does the program use now? Almost nothing, and
about one page. `mmap` only made a note: "these addresses are fine". The frame came at the moment of the first access.
The processor found no entry and called the system, as in a crash. But this time there was a good reason. The system
took an empty frame, filled it with zeros, put it into the table and let the instruction run again. This is a **page
fault**, and it is quite normal. Even a tiny program has dozens of them.

It is also the reason why `malloc` can succeed although the memory is not there, and the trouble only begins when you
use it.

## Copy on write

`fork` copies the whole memory, you read. For a program with four gigabytes, that would take a second, and then `exec`
throws it all away. In truth, `fork` copies only the **table**. Both processes point to the same frames, and all of
them are marked "read only". When one of the two writes, there is a page fault. The system sees that it is a shared
frame, copies this one page, and lets the write go on.

```memory
{"steps": [
  {"title": "after `fork`", "areas": [
    {"name": "parent", "cells": [{"label": "page 5", "value": "912", "to": "frame 912"}]},
    {"name": "child", "below": true, "cells": [{"label": "page 5", "value": "912", "to": "frame 912"}]},
    {"name": "real memory", "cells": [{"label": "frame 912", "value": "the page"}]}]},
  {"title": "after the child writes to page 5", "areas": [
    {"name": "parent", "cells": [{"label": "page 5", "value": "912", "to": "frame 912"}]},
    {"name": "child", "below": true, "cells": [{"label": "page 5", "value": "340", "to": "frame 340"}]},
    {"name": "real memory", "cells": [{"label": "frame 912", "value": "the page"}, {"label": "frame 340", "value": "a copy"}]}]}
]}
```

Only what is changed is copied. For both, it looks as if they had their own memory from the start.

## Sharing on purpose

Sometimes two processes should see the same page. `MAP_SHARED` instead of `MAP_PRIVATE` switches the copying off:

```c run
#include <stdio.h>
#include <sys/mman.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    int *shared = mmap(NULL, sizeof *shared, PROT_READ | PROT_WRITE,
        MAP_SHARED | MAP_ANONYMOUS, -1, 0);
    if (shared == MAP_FAILED) {
        perror("mmap");
        return 1;
    }
    int own = 0;
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        *shared = 42;
        own = 42;
        _exit(own != 42);
    }
    waitpid(child, NULL, 0);
    printf("shared %d, own %d\n", *shared, own);
    munmap(shared, sizeof *shared);
    return 0;
}
```

```output
shared 42, own 0
```

It is faster than a pipe, because nothing has to be copied. But a pipe also makes the reader wait, and shared memory
does not. Here `waitpid` does it. If both sides write to the same place, you have all the problems of threads.

## A file as an array

With a descriptor instead of -1, the pages come from a file:

```c
int fd = open("prices.dat", O_RDONLY);
const int *prices = mmap(NULL, size, PROT_READ, MAP_PRIVATE, fd, 0);
printf("%d\n", prices[1000000]);
```

No `read`, no buffer. The first access to a page fetches it from the disk, with some of its neighbours. If you look at
three places in a file of ten gigabytes, only those three surroundings are read. Databases and linkers work like this,
and so does the system when it starts your program: `app` itself is mapped, page by page, when it is needed. The price
is that an error of the disk arrives as a signal in the middle of a calculation. For reading a file from the beginning
to the end, `read` is just as good and simpler.

## Remember

- A program sees virtual addresses. A table for each process leads from pages of usually 4096 bytes to frames of real
  memory.
- Segmentation fault: no entry in the table, or no permission. The system thinks in pages, so many wrong accesses go
  unnoticed.
- `mmap` promises memory. A frame comes with the first access.
- `fork` shares all frames and copies a page when somebody writes to it.
- `MAP_SHARED` memory from before the `fork` is seen by both. Wait for the other one before you read it.
