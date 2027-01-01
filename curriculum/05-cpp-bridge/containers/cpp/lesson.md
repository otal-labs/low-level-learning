# Containers

You have built a growing array, a hash table and a tree with your own hands. The standard library has all of them,
tested by everybody for many years. The question is no longer how to build one, but which one to take. This lesson gives
you a way to decide, and shows the traps in the ones you will use most.

## Start with a vector

A `std::vector` is the right answer more often than you expect. Its elements stand side by side in memory, which is what
a processor likes best. For a few dozen elements, searching through a vector is often faster than anything clever.

What is it bad at? Two things: finding one element among many, and inserting or removing at the front, because
everything behind has to move. When one of these is what your program does all the time, look further.

## map: from a key to a value

"How many of each?" and "what belongs to this name?" are questions for a `std::map`. It holds pairs of a **key** and a
**value**, and finds a key fast.

```cpp run
#include <iostream>
#include <map>
#include <string>

int main() {
    std::map<std::string, int> sold;
    std::string fruit;
    while (std::cin >> fruit) {
        sold[fruit]++;
    }
    for (const auto& [name, count] : sold) {
        std::cout << name << " " << count << "\n";
    }
}
```

```input
plum apple plum fig plum apple
```

```output
apple 2
fig 1
plum 3
```

Two things to notice. `sold[fruit]` makes the entry when it is not there, with the value 0, so counting is one line. And
the loop goes through the keys in order, although they came in any order. A `std::map` is a balanced search tree inside,
and walking a tree in order is what you did in stage 2.

`const auto& [name, count]` takes the pair apart and gives both halves a name. It is called a **structured binding**. It
works for your own simple structs too.

## Asking without making

What does this print?

```cpp run
#include <iostream>
#include <map>
#include <string>

int main() {
    std::map<std::string, int> stock = {{"apple", 4}};
    if (stock["melon"] > 0) {
        std::cout << "melons!\n";
    }
    std::cout << stock.size() << " kinds of fruit\n";
}
```

```output
2 kinds of fruit
```

The question made an entry. `[]` on a map always does that. To look something up, use one of these:

```cpp run
#include <iostream>
#include <map>
#include <string>

int main() {
    const std::map<std::string, int> stock = {{"apple", 4}};
    if (stock.contains("melon")) {
        std::cout << "melons!\n";
    }
    if (auto found = stock.find("apple"); found != stock.end()) {
        std::cout << found->second << " apples\n";
    }
    std::cout << stock.size() << " kind of fruit\n";
}
```

```output
4 apples
1 kind of fruit
```

`contains` answers yes or no. `find` searches once and gives you an **iterator**, a kind of pointer to the pair: `first`
is the key, `second` the value. If there is nothing, it returns `end()`, a place behind the last element, which you must
not look into. The `if` with a semicolon makes `found` first and then tests it, and the variable lives only as long as
the `if`.

Here the map is `const`, and `[]` would not compile at all, because it might change the map. That is `const` earning its
place. `at("melon")` does work on a `const` map, and throws an exception when the key is missing.

## set: only the keys

If you only want to know *whether* something is there, a `std::set` is a map without values. Each element is in it once.

```cpp run
#include <iostream>
#include <set>
#include <string>

int main() {
    std::set<std::string> seen;
    for (const std::string name : {"dana", "bob", "dana", "alice"}) {
        const bool fresh = seen.insert(name).second;
        std::cout << name << (fresh ? " is new" : " again") << "\n";
    }
    std::cout << seen.size() << " people, first in the alphabet: "
              << *seen.begin() << "\n";
}
```

```output
dana is new
bob is new
dana again
alice is new
3 people, first in the alphabet: alice
```

`insert` returns a pair: where the element is, and whether it was really added.

## The unordered ones

`std::unordered_map` and `std::unordered_set` are hash tables. They have the same functions, and finding a key takes
about the same time no matter how many there are. The price: they have no order. The loop goes through the buckets, and
what comes out first depends on the library and can change with the next insert.

So never let the output of a program depend on the order in an `unordered_map`. If somebody sees it, use a `map`, or
copy the keys and sort them.

With a type of your own as the key, a `map` needs `<`, which you get from `<=>`. An `unordered_map` needs `==` and a
hash function that you have to write.

## Choosing

| You need | Take |
| --- | --- |
| a list, in the order things came | `std::vector` |
| a fixed number of elements, known now | `std::array` |
| to add and remove at both ends | `std::deque`, or `std::queue` and `std::stack` on top of it |
| look up by key, with output in order | `std::map` |
| look up by key, as fast as possible, order does not matter | `std::unordered_map` |
| "have I seen this?" | `std::set` or `std::unordered_set` |

You will also find `std::list`, a doubly linked list. It is rarely what you want. Each element is a jump to another
place in memory, and you know from the linked list lesson what that costs.

When you hesitate between two, take the simpler one, and measure when it matters.

## string_view: looking at text

One small type belongs here, although it holds nothing. A function that only reads some text could take a `const
std::string&`. But if you call it with text in quotes, a `std::string` is made for the call, with a copy of every
letter. A `std::string_view` is an address and a length. It fits both, and copies nothing.

```cpp run
#include <iostream>
#include <string>
#include <string_view>

std::string_view extension(std::string_view file) {
    const std::size_t dot = file.rfind('.');
    return dot == std::string_view::npos ? "" : file.substr(dot + 1);
}

int main() {
    const std::string photo = "beach.jpg";
    std::cout << extension(photo) << " " << extension("notes.md") << "\n";
}
```

```output
jpg md
```

`rfind` is `find` from the back. `substr` on a view makes no new text either. It gives you a smaller window on the same
letters. You know this from `std::span`, and you know the danger: the view owns nothing.

```cpp crash
#include <iostream>
#include <string>
#include <string_view>

int main() {
    std::string name = "a name that is quite a bit longer";
    std::string_view view = name;
    name += ", and it grows even more";
    std::cout << view << "\n";
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x…
```

Use a `string_view` for parameters. For anything you keep, use a `std::string`.

## Remember

- Begin with a `vector`. Change when you look things up by key, or work at the front.
- `m[key]` makes a missing entry. `contains`, `find` and `at` do not.
- `map` and `set` are in order. The `unordered_` ones are faster for many elements and have no order to rely on.
- `for (const auto& [key, value] : m)` walks through a map.
- `std::string_view` for parameters that only read text. Never keep one longer than the text.
