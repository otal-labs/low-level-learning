# Smart pointers

`std::unique_ptr` answers "who frees this?" with one name. Sometimes there is no single name. A picture is shown in
three windows, and the user closes them in any order. The last one closed should free the picture, and nobody knows
beforehand which one that will be. This lesson is about that case, and about the trap that comes with it.

## unique_ptr is still the first choice

A short look back. One owner, no copy, `std::move` hands it over, and the end of the owner frees the thing. It costs as
much as a raw pointer. One thing is new here: a `unique_ptr` can look after things that are not freed with `delete`.

```cpp run
#include <cstdio>
#include <iostream>
#include <memory>

struct CloseFile {
    void operator()(std::FILE* file) const {
        std::fclose(file);
        std::cout << "closed\n";
    }
};

using File = std::unique_ptr<std::FILE, CloseFile>;

int main() {
    File log(std::fopen("log.txt", "w"));
    if (log) {
        std::fputs("started\n", log.get());
    }
    std::cout << "end of main\n";
}
```

```output
end of main
closed
```

`CloseFile` is a **deleter**. Its `operator()` makes an object that can be called like a function, and `unique_ptr`
calls it instead of `delete`. In the lesson about RAII, a whole class was written for this. When you use a C library,
these few lines are all you need. `using File = ...` gives the long type a short name.

## Several owners

`std::shared_ptr` counts its owners. Every copy adds one, every end takes one away, and at zero the thing is freed.

```cpp run
#include <iostream>
#include <memory>
#include <string>

struct Picture {
    std::string file;
    explicit Picture(std::string f) : file(std::move(f)) {
        std::cout << "load " << file << "\n";
    }
    ~Picture() { std::cout << "free " << file << "\n"; }
};

int main() {
    std::shared_ptr<Picture> window
        = std::make_shared<Picture>("beach.png");
    std::cout << window.use_count() << " owner\n";
    {
        std::shared_ptr<Picture> preview = window;
        std::cout << window.use_count() << " owners, " << preview->file
                  << "\n";
    }
    std::cout << window.use_count() << " owner\n";
    window.reset();
    std::cout << "end of main\n";
}
```

```output
load beach.png
1 owner
2 owners, beach.png
1 owner
free beach.png
end of main
```

`preview = window` copies the pointer, not the picture. Both lead to the same one, and to the same counter:

```memory
{"areas": [
  {"name": "frame of `main`", "cells": [{"label": "window", "to": "heap"}, {"label": "preview", "to": "heap"}]},
  {"name": "heap", "cells": [{"label": "counter", "value": "2 owners"}, {"label": "Picture", "value": "beach.png"}]}
]}
```

`reset()` gives up the ownership before the variable ends. `make_shared` puts the counter and the picture into one piece
of memory, so prefer it to `std::shared_ptr<Picture>(new Picture(...))`.

What does it cost? A `shared_ptr` is two pointers wide. Each copy changes the counter, in a way that is safe with
several threads, and that is slower than copying an address. So do not pass it around everywhere. A function that
only looks takes `const Picture&`, as always. It takes a `shared_ptr` only when it wants to become an owner itself.

## Two that hold each other

Now the trap. Predict which lines this prints before you run it.

```cpp crash mac=run
#include <iostream>
#include <memory>
#include <string>

struct Person {
    std::string name;
    std::shared_ptr<Person> partner;
    ~Person() { std::cout << name << " leaves\n"; }
};

void dance() {
    auto alice = std::make_shared<Person>("Alice", nullptr);
    auto bob = std::make_shared<Person>("Bob", nullptr);
    alice->partner = bob;
    bob->partner = alice;
    std::cout << alice.use_count() << " " << bob.use_count() << "\n";
}

int main() {
    for (int evening = 1; evening <= 3; evening++) {
        dance();
    }
    std::cout << "the dance is over\n";
}
```

It prints `2 2` for each evening, then `the dance is over`, and nobody ever leaves. The sanitizer says why:

```
ERROR: LeakSanitizer: detected memory leaks
Indirect leak of 128 byte(s) in 2 object(s) allocated from:
```

<!-- mac: this program ends without a report. Apple's compiler does not look for memory that was never freed, and a check that passes does not mean that all of it was. -->

Each has two owners: the variable in `dance`, and the other person. When `dance` ends, the variables go and the counters
drop from 2 to 1. Not to zero, because Alice holds Bob and Bob holds Alice. Nobody can reach them any more, and nobody
frees them. That is a **cycle**, and counting cannot find it.

## weak_ptr: look, but do not hold

One of the two has to let go. A `std::weak_ptr` knows a thing that a `shared_ptr` owns, but does not count as an owner.

```cpp run
#include <iostream>
#include <memory>
#include <string>
#include <vector>

struct Folder {
    std::string name;
    std::vector<std::shared_ptr<Folder>> children;
    std::weak_ptr<Folder> parent;
    ~Folder() { std::cout << "free " << name << "\n"; }
};

std::string path(const Folder& folder) {
    if (std::shared_ptr<Folder> up = folder.parent.lock()) {
        return path(*up) + "/" + folder.name;
    }
    return folder.name;
}

int main() {
    auto music = std::make_shared<Folder>();
    music->name = "music";
    auto live = std::make_shared<Folder>();
    live->name = "live";
    live->parent = music;
    music->children.push_back(live);

    std::cout << path(*live) << "\n";
    music.reset();
    std::cout << path(*live) << "\n";
}
```

```output
music/live
free music
live
free live
```

A folder owns its children, and a child only knows its parent. Ownership goes in one direction, downwards, and there is
no circle any more.

You cannot use a `weak_ptr` directly, because the thing may be gone. `lock()` asks for it. You get a `shared_ptr` that
keeps the thing alive while you use it, or an empty one if it is too late. After `music.reset()` the parent no longer
exists, and `path` notices. With a raw pointer, this would have been a use after free.

## Which one?

Ask these questions in this order.

1. Can it be a plain value or an element of a vector? Then use no pointer at all.
2. Is there one owner? `unique_ptr`. The others borrow with `T&` or `T*`.
3. Can you really not say who will need it last? `shared_ptr`.
4. Would two shared owners form a circle, or do you only want to know whether the thing still exists? `weak_ptr` for
   that side.

Many people begin with number 3, because it seems to spare the thinking. What they get is a program in which nobody can
say when something ends. In the folder example, each folder really has one owner, its parent. `unique_ptr` for the
children and a raw `Folder*` for the parent would do as well, as long as nobody outside keeps a child.

One warning at the end. Make only one `shared_ptr` from a raw pointer. Two that were made separately from the same
address do not know of each other. There are two counters, and the thing is freed twice.

## Remember

- `unique_ptr`: one owner, no extra cost. With a deleter it closes anything.
- `shared_ptr`: counts its owners. The last one frees. Copying it is not free.
- Two things that own each other are never freed. Let one side be a `weak_ptr`.
- `weak.lock()` gives you a `shared_ptr`, or an empty one if the thing is gone.
- Try a value first, then `unique_ptr`, and `shared_ptr` last.
