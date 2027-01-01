# Templates

You write a function that returns the larger of two `int`s. Then you need it for `double`, then for `std::string`, and
each time the body is letter for letter the same. Only the type is different. A **template** is a function with a gap
for the type, and the compiler fills it.

```cpp run
#include <iostream>
#include <string>

template <typename T>
const T& larger(const T& a, const T& b) {
    return a < b ? b : a;
}

int main() {
    std::cout << larger(3, 8) << " " << larger(2.5, 1.5) << "\n";
    std::cout << larger(std::string("fig"), std::string("plum")) << "\n";
}
```

```output
8 2.5
plum
```

`template <typename T>` says: in what follows, `T` stands for some type. For each type you use, the compiler writes a
function of its own. After this program there are three: one for `int`, one for `double`, one for `std::string`. Each is
as fast as if you had written it by hand, because the result is the same code. Making such a function from the template
is called **instantiating** it.

You did not say which `T` you mean. The compiler looked at the arguments. This is **deduction**, and it is strict:

```cpp fails
#include <iostream>

template <typename T>
const T& larger(const T& a, const T& b) {
    return a < b ? b : a;
}

int main() {
    std::cout << larger(3, 2.5) << "\n";
}
```

```
main.cpp:9:24: error: no matching function for call to 'larger(int, double)'
main.cpp:9:24: note:   deduced conflicting types for parameter 'const T' ('int' and 'double')
```

From the 3 it follows that `T` is `int`, from the 2.5 that it is `double`. The compiler does not pick one. You can:
`larger<double>(3, 2.5)` names the type, and the 3 becomes 3.0.

Sometimes there is no argument to look at. `template <typename T> T read_one()` has `T` only in its result, so the call
always has to name it: `read_one<int>()`.

Text in quotes has its own trap. `larger("fig", "plum")` does not compile, because the two are arrays of different
lengths. With two words of equal length it would compile and compare addresses. Use `std::string` or `std::string_view`.

## Class templates

You have used class templates since the first stage. `std::vector<int>` is one, with the gap filled. Here is one of your
own. It remembers the lowest and the highest value it has seen, whatever a value is:

```cpp run
#include <iostream>
#include <string>

template <typename T>
class Extremes {
public:
    void add(const T& value) {
        if (count_ == 0 || value < lowest_) {
            lowest_ = value;
        }
        if (count_ == 0 || highest_ < value) {
            highest_ = value;
        }
        ++count_;
    }

    const T& lowest() const { return lowest_; }
    const T& highest() const { return highest_; }

private:
    T lowest_{};
    T highest_{};
    int count_ = 0;
};

int main() {
    Extremes<double> temperatures;
    for (double t : {18.5, 22.0, 17.25}) {
        temperatures.add(t);
    }
    std::cout << temperatures.lowest() << " to " << temperatures.highest()
              << "\n";

    Extremes<std::string> songs;
    songs.add("harbour");
    songs.add("attic");
    std::cout << songs.lowest() << " to " << songs.highest() << "\n";
}
```

```output
17.25 to 22
attic to harbour
```

`T` stands wherever the type of a value is meant, and only there: `count_` counts, so it is an `int` for every `T`.
`lowest_{}` with braces gives a member a first value. For a type you do not know, that is the way to say "whatever empty
means for you": 0 for a number, an empty text for a string.

A gap can also be a number that is known while compiling. `std::array<double, 3>` has one of each kind, and its first
line is `template <typename T, std::size_t N>`.

## Reading the errors

A template promises something it does not say out loud. `larger` uses `<`. What if the type has none?

```cpp fails
#include <algorithm>
#include <iostream>
#include <vector>

struct Song {
    int seconds = 0;
};

int main() {
    std::vector<Song> songs = {{210}, {185}};
    std::sort(songs.begin(), songs.end());
}
```

The compiler writes pages. This is the shape of it:

```
In file included from /usr/include/c++/13/bits/stl_algobase.h:71,
                 from /usr/include/c++/13/algorithm:60,
                 from main.cpp:1:
/usr/include/c++/13/bits/predefined_ops.h: In instantiation of ... :
/usr/include/c++/13/bits/stl_algo.h:1819:14:   required from ...
/usr/include/c++/13/bits/stl_algo.h:1859:25:   required from ...
/usr/include/c++/13/bits/stl_algo.h:1950:31:   required from ...
/usr/include/c++/13/bits/stl_algo.h:4861:18:   required from ...
main.cpp:11:14:   required from here
/usr/include/c++/13/bits/predefined_ops.h:45:23: error: no match for 'operator<' (operand types are 'Song' and 'Song')
```

Do not start at the top, and do not look for a bug in the library. Do two things.

1. Find the first line that says `error:`. It names what was missing: no match for `operator<`, with two `Song`s.
2. Go through the lines with `required from` until you see **your own file**. `main.cpp:11:14: required from here` is
   the call that caused it.

So: in line 11 you asked for something that needs `<` on `Song`. The cure is a `<=>` in `Song`, or a lambda as the third
argument of `std::sort`. Everything between those two lines is the inside of the library.

The next lesson shows how to write templates that say what they need, so that the message becomes short.

## Where the code has to be

The compiler can only fill the gap if it sees the whole template. So a template goes completely into the header, with
its body. If you put the body into a `.cpp` file, the other files see only the announcement, and the linker reports
`undefined reference`. Templates are one of the exceptions from the rule about function bodies in headers: many files
may contain the same one, and the linker keeps one.

The price is time and size. Each type makes a new copy of the code, and each file that uses it compiles it again.

## When to write one

Not at the first need. Write the function for the type you have. When the second type comes, and the body really is the
same, make it a template. You read and test code for `int` much better than code for `T`. Containers and algorithms are
the classic good cases, and the library has most of these.

## Remember

- `template <typename T>` makes a gap for a type. The compiler writes one function or class for each type you use.
- `T` is taken from the arguments. If they disagree, name it: `f<double>(3, 2.5)`.
- `template <typename T, std::size_t N>`: a gap can also be a number.
- In a long error, read the first `error:` and then the `required from here` in your own file.
- Templates belong completely into the header.
