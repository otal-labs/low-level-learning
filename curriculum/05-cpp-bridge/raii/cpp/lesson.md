# Scope ends everything

In C, whatever you open you have to close, on every way out of the function. With three things open and four places that
can fail, the closing soon takes more lines than the work. You have already seen C++ avoid it once: a vector frees
its memory at the closing brace, and nobody asked it to. This lesson shows how it does that, and how you make any thing
behave the same way.

## The function that is called at the end

A class can have a **destructor**. Its name is `~` and the name of the class. You do not call it. It runs when the
object ends.

```cpp run
#include <iostream>
#include <string>

class Guest {
public:
    explicit Guest(const std::string& name) : name_(name) {
        std::cout << name_ << " comes in\n";
    }
    ~Guest() {
        std::cout << name_ << " leaves\n";
    }

private:
    std::string name_;
};

int main() {
    Guest alice("Alice");
    {
        Guest bob("Bob");
        std::cout << "two guests\n";
    }
    Guest chidi("Chidi");
    std::cout << "end of main\n";
}
```

Predict the order of the last three lines before you look.

```output
Alice comes in
Bob comes in
two guests
Bob leaves
Chidi comes in
end of main
Chidi leaves
Alice leaves
```

Bob leaves at the closing brace of the inner block, because that is where the variable `bob` ends. At the end of `main`,
Chidi leaves before Alice. Objects end in the opposite order in which they were made. That is on purpose: a later one
may use an earlier one, so the earlier one has to live longer.

This works because C++ knows exactly when a local variable ends. There is no collector that comes by at some time. The
compiler puts the call at the brace.

## A file that closes itself

Now use it, for a file. We take the functions that C++ has from C, because they close nothing by themselves.
`std::fopen(path, "w")` opens a file for writing and returns a pointer to it, or `nullptr` if that is not possible.
`std::fprintf` writes a line into it, and `std::fclose` closes it. They do not know `std::string`, so `c_str()` gives
them the address of its letters.

The class has one rule: when the object ends, the file is closed.

```cpp run
#include <cstdio>
#include <iostream>
#include <string>

class File {
public:
    File(const std::string& path, const char* mode)
        : file_(std::fopen(path.c_str(), mode)) {}

    ~File() {
        if (file_) {
            std::fclose(file_);
            std::cout << "closed\n";
        }
    }

    File(const File&) = delete;
    File& operator=(const File&) = delete;

    bool is_open() const { return file_ != nullptr; }

    void write(const std::string& line) {
        std::fprintf(file_, "%s\n", line.c_str());
    }

private:
    std::FILE* file_;
};

bool save(const std::string& path, int temperature) {
    File file(path, "w");
    if (!file.is_open()) {
        return false;
    }
    if (temperature < -273) {
        return false;
    }
    file.write(std::to_string(temperature));
    return true;
}

int main() {
    std::cout << save("today.txt", 21) << "\n";
    std::cout << save("today.txt", -400) << "\n";
    std::cout << save("no/such/folder.txt", 21) << "\n";
}
```

```output
closed
1
closed
0
0
```

`save` has three ways out, and not one word about closing. On the second, the `return` stands in the middle, and still
the file is closed. That is the part you cannot forget any more. If a colleague adds a fourth `return` next year, it
will be right too. And when an exception passes through the function, the destructors run as well.

The two lines with `= delete` forbid copying. Two `File` objects with the same `file_` would close it twice. The next
lesson looks at copying in detail. Until then, take it as a rule: a class that closes or frees something in its
destructor gets these two lines.

People call this idea **RAII**, "resource acquisition is initialisation". It is a famous idea with a bad name. It means:
get the thing in the constructor, give it back in the destructor, and let the scope do the rest. A resource can be
anything that has to be given back: memory, a file, a network connection, a lock.

You will not need this `File` often. The library has `std::ifstream` and `std::ofstream`, which close themselves:

```cpp run
#include <fstream>
#include <iostream>
#include <string>

int main() {
    {
        std::ofstream out("notes.txt");
        out << "water the plants\n";
    }
    std::ifstream in("notes.txt");
    std::string line;
    while (std::getline(in, line)) {
        std::cout << "[" << line << "]\n";
    }
}
```

```output
[water the plants]
```

The inner block is there for a reason. What you write to a file waits in a buffer first. When `out` ends, it writes the
rest and closes. Without the block, `in` could read a file that is still empty.

## A bracket around anything

A destructor may do more than free. It fits everything that comes in pairs: switch off and on again, begin and end,
change and put back.

```cpp run
#include <iostream>

class Quiet {
public:
    explicit Quiet(int& volume) : volume_(volume), before_(volume) {
        volume_ = 0;
    }
    ~Quiet() {
        volume_ = before_;
    }
    Quiet(const Quiet&) = delete;
    Quiet& operator=(const Quiet&) = delete;

private:
    int& volume_;
    int before_;
};

void announce(int& volume, bool urgent) {
    Quiet quiet(volume);
    std::cout << "music at " << volume << "\n";
    if (!urgent) {
        return;
    }
    std::cout << "the train is late\n";
}

int main() {
    int volume = 8;
    announce(volume, false);
    announce(volume, true);
    std::cout << "music at " << volume << "\n";
}
```

```output
music at 0
music at 0
the train is late
music at 8
```

Such an object is called a **guard**. You will meet one again when several threads want the same lock.

## The guard without a name

There is one mistake that everybody makes once with guards. What is wrong here?

```cpp run
#include <iostream>

struct Guard {
    explicit Guard(int number) { std::cout << "begin " << number << "\n"; }
    ~Guard() { std::cout << "end\n"; }
};

int main() {
    Guard(1);
    std::cout << "work\n";
    Guard named(2);
    std::cout << "work\n";
}
```

```output
begin 1
end
work
begin 2
work
end
```

`Guard(1);` has no name. It makes a temporary, and a temporary ends at the semicolon. The first piece of work was not
guarded at all. The compiler says nothing, because it is legal. You can make it speak. Write `[[nodiscard]]` in front of
the constructor, and GCC 13 warns about each `Guard(1);`. In front of the class, it stays silent.

## Things in things

When an object ends, its own destructor runs first. Then the members end, last one first. So a class whose members all
clean up after themselves needs no destructor of its own. A struct with two strings and a vector frees everything, and
you wrote nothing. That is the best case, and in good C++ code it is the usual one. Write a destructor only for a class
whose single job is to look after one resource.

One warning. A destructor runs at the end of an *object*, not at the end of a pointer. If you write `new File(...)` and
never `delete`, nothing is closed. That is one more reason to leave `new` alone.

## Remember

- `~Name()` runs when the object ends: at the brace, at a `return`, when an exception passes.
- Objects end in the opposite order in which they were made.
- Get it in the constructor, give it back in the destructor, forbid copying.
- A guard needs a name, or it ends at once.
- Members clean up by themselves. Most classes need no destructor.
