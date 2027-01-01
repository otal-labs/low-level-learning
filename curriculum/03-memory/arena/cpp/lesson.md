# An arena

A game draws sixty pictures a second. For each it needs thousands of small things: sparks, sounds to start, bits of
text. With `new` and `delete` for each one, the program spends its time in the allocator. Yet all of them begin during
the same picture, and none is needed after it. Can they not be freed in one step?

They can. The tool is called an **arena**, and it takes about ten lines.

## Slices of one block

Ask for one large block. Keep a number that says how much of it is used. To hand out a piece, return the address where
the free part begins, and move the number forward.

```memory
{"areas": [
  {"name": "the arena", "cells": [
    {"label": "data", "to": "block"},
    {"label": "used", "value": "32"},
    {"label": "size", "value": "64"}]},
  {"name": "block", "row": true, "cells": [
    {"value": "piece 1", "bytes": 16},
    {"value": "piece 2", "bytes": 16},
    {"value": "free", "bytes": 32, "free": true}], "note": "The next piece begins at byte `used`."}
]}
```

From the last lesson you know the catch. If the first piece has one byte, the second would begin at an odd address, and
an `int` must not be there. So the caller says which alignment it needs, and the arena goes forward to the next address
that fits, as the compiler does in a struct.

```cpp run
#include <cstddef>
#include <iostream>
#include <memory>

struct Arena {
    std::unique_ptr<std::byte[]> data;
    std::size_t size = 0;
    std::size_t used = 0;
};

// Returns size bytes at a multiple of align, or nullptr when the arena is
// full.
void* take(Arena* a, std::size_t size, std::size_t align) {
    std::size_t over = a->used % align;
    std::size_t start = over == 0 ? a->used : a->used + align - over;
    if (start > a->size || size > a->size - start) {
        return nullptr;
    }
    a->used = start + size;
    return a->data.get() + start;
}

int main() {
    Arena arena{std::make_unique<std::byte[]>(100), 100};
    take(&arena, 1, 1);
    std::cout << arena.used << " used\n";
    take(&arena, 4, 4);
    std::cout << arena.used << " used\n";
    std::cout << "93 more: " << (take(&arena, 93, 1) ? "yes" : "no")
              << "\n";
}
```

```output
1 used
8 used
93 more: no
```

One byte, three of padding, four more: 8 bytes. From there 92 are left, so 93 do not fit.

`take` counts from the beginning of the block and not from address 0. That is enough, because a row of `std::byte` from
`new` begins at an address that fits every ordinary type.

`std::byte` is a type for raw memory: one byte that is not a letter and not a number. `void*` is an address without a
type, which fits, because the arena does not know what you will put there.

Why does the test say `size > a->size - start` and not `start + size > a->size`? They mean the same as long as the
numbers are small. But `std::size_t` has a largest value, and a sum that goes past it begins again at zero. A gigantic
`size` would then look as if it fitted. The subtraction cannot go wrong, because the first half of the condition has
made sure that `start` is not too large.

## Making a thing in a place you choose

`take` gives you bytes, and you want a `Spark`. Ordinary `new` does two jobs: it finds memory, and it makes the thing
there. **Placement new** does only the second, in the memory you hand it.

```cpp run
#include <cstddef>
#include <iostream>
#include <memory>
#include <new>

struct Arena {
    std::unique_ptr<std::byte[]> data;
    std::size_t size = 0;
    std::size_t used = 0;
};

struct Spark {
    double energy = 0;
    Spark* next = nullptr;
};

void* take(Arena* a, std::size_t size, std::size_t align) {
    std::size_t over = a->used % align;
    std::size_t start = over == 0 ? a->used : a->used + align - over;
    if (start > a->size || size > a->size - start) {
        return nullptr;
    }
    a->used = start + size;
    return a->data.get() + start;
}

// Makes a spark in front of list, or returns list as it is when there is no
// room.
Spark* add_spark(Arena* a, Spark* list, double energy) {
    void* place = take(a, sizeof(Spark), alignof(Spark));
    if (!place) {
        return list;
    }
    return new (place) Spark{energy, list};
}

int main() {
    Arena arena{std::make_unique<std::byte[]>(4096), 4096};
    for (int picture = 1; picture <= 2; ++picture) {
        Spark* sparks = nullptr;
        for (int i = 1; i <= 3; ++i) {
            sparks = add_spark(&arena, sparks, picture * 10 + i);
        }
        std::cout << "picture " << picture << ":";
        for (Spark* s = sparks; s; s = s->next) {
            std::cout << " " << s->energy;
        }
        std::cout << ", " << arena.used << " bytes\n";
        arena.used = 0;
    }
}
```

```output
picture 1: 13 12 11, 48 bytes
picture 2: 23 22 21, 48 bytes
```

`new (place) Spark{energy, list}` makes a `Spark` at the address `place`. You never write `delete` for it, because it
did not get its memory from `new`. The sparks form a linked list. `next` is the address of the next one and no longer an
index, and `nullptr` takes the place of -1.

Now look at what is missing. No loop walks through the list to delete it. `arena.used = 0` ends all of them at once, and
the same block serves the next picture. The raw pointers are fine here, and they follow the rule: the arena owns, and
everybody else borrows.

## Things that own something do not belong here

Setting `used` to 0 ends the memory. It does not tell the things in it. A `Spark` does not care. A `std::string` does,
because a long text lives in a piece of memory of its own:

```cpp crash mac=run
#include <cstddef>
#include <iostream>
#include <new>
#include <string>

int main() {
    alignas(std::string) std::byte block[64];
    auto* title = new (block)
        std::string("a title too long to fit inside the string itself");
    std::cout << title->size() << "\n";
}
```

```
ERROR: LeakSanitizer: detected memory leaks
Direct leak of 57 byte(s) in 1 object(s) allocated from:
```

<!-- mac: this program ends without a report. Apple's compiler does not look for memory that was never freed, and a check that passes does not mean that all of it was. -->

The string never got the chance to free its characters. So put only simple things into an arena: numbers, pointers into
the same arena, and structs of those. For text, take bytes from the arena and copy the characters there.

## The library has one

The standard library brings an arena too, and it knows how to work with vectors and strings:

```cpp run
#include <array>
#include <cstddef>
#include <iostream>
#include <memory_resource>
#include <vector>

int main() {
    std::array<std::byte, 1024> block;
    std::pmr::monotonic_buffer_resource arena(block.data(), block.size());
    std::pmr::vector<int> scores(&arena);
    for (int i = 0; i < 20; ++i) {
        scores.push_back(i);
    }
    std::cout << scores.size() << " scores\n";
}
```

```output
20 scores
```

`std::pmr::vector` is a vector that asks the arena for its memory instead of calling `new`. When the block is full, this
arena gets a further one from the heap. In a real project, begin with this one. Now you know what is inside.

## What you give up

The pieces end together. If you keep a pointer after `used = 0`, it leads to memory that the next piece will use. That
is a use after free, and the sanitizer does not see it: to the sanitizer the block is one piece of memory, and it is
still allocated. An overflow from one slice into the next goes unnoticed too. You take over the work of the allocator,
and with it the responsibility. So keep arenas for groups of things with a clear common end: one request, one file, one
picture.

If you want to go further, Ginger Bill's articles about memory allocators, which the optional tracks link to, build
several other kinds.

## Remember

- An arena is a block, its size, and how much is used. Taking a piece moves one number.
- Go forward to a multiple of the alignment first, then check whether it fits.
- `new (place) T{...}` makes a `T` in memory you already have. Never `delete` it.
- Everything ends at once, and nothing is told. Put only simple things in there.
- The sanitizer cannot see mistakes between slices.
