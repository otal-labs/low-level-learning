# Hash tables

A library has a wall of 500 numbered letterboxes, and every reader has a name, not a number. If the staff could work out
the box number from the name itself, always the same number for the same name, nobody would ever have to search. A
vector is quick for the same reason. If you know the index, you are there in one step. A **hash table** calculates that
index out of the key.

First we build one, to see what is inside. Then we use the one from the library.

## From a word to a number

The function that makes a number out of a key is called a **hash function**. It has to give the same number for the same
key every time, and it should spread different keys well. A first try: take the length of the name. The second function
uses every letter:

```cpp run
#include <format>
#include <iostream>
#include <string>

std::size_t by_length(const std::string& key) {
    return key.size();
}

std::size_t by_letters(const std::string& key) {
    std::size_t h = 0;
    for (unsigned char c : key) {
        h = h * 31 + c;
    }
    return h;
}

int main() {
    for (const std::string name : {"Hana", "Omar", "Lisa", "Finn", "Noah",
            "Juno"}) {
        std::cout << std::format("{:<6}{} {}\n", name, by_length(name) % 8,
            by_letters(name) % 8);
    }
}
```

```output
Hana  4 4
Omar  4 7
Lisa  4 3
Finn  4 3
Noah  4 0
Juno  4 4
```

With the length, everybody lands in box 4. The second function multiplies what it has by 31 and adds the next letter, so
the order of the letters counts too. Any odd number of about that size works. In the end `%` brings the big number into
the range of the boxes, 0 to 7.

For a long name `h` gets so large that it does not fit. With an `int` that would be an error, as you have seen. But a
`std::size_t` is never negative, and for such **unsigned** types the language makes a promise: past the largest value it
goes on at 0, like a car's odometer. For a hash that is fine, since any number will do as long as it is always the same.

## Two names, one box

There are 8 boxes and any number of names. So two different names will get the same box sooner or later. This is called
a **collision**, and it is not a mistake. It is normal, and the table has to live with it.

The usual answer: a box, called a **bucket**, holds not one value but a short list. To find a name, calculate its
bucket, and look only there.

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Entry {
    std::string name;
    int books = 0;
};

struct Table {
    std::vector<std::vector<Entry>> buckets{8};
    std::size_t count = 0;
};

std::size_t bucket_of(const Table& table, const std::string& name) {
    std::size_t h = 0;
    for (unsigned char c : name) {
        h = h * 31 + c;
    }
    return h % table.buckets.size();
}

// The number of books that belongs to the name. A new name begins with 0.
int& books_of(Table& table, const std::string& name) {
    std::vector<Entry>& bucket = table.buckets[bucket_of(table, name)];
    for (Entry& entry : bucket) {
        if (entry.name == name) {
            return entry.books;
        }
    }
    bucket.push_back({name, 0});
    ++table.count;
    return bucket.back().books;
}

int main() {
    Table readers;
    books_of(readers, "Hana") += 2;
    books_of(readers, "Omar") += 1;
    books_of(readers, "Hana") += 3;
    std::cout << books_of(readers, "Hana") << " " << readers.count << "\n";
}
```

```output
5 2
```

`std::vector<std::vector<Entry>>` is a row of buckets, each of which is a row of entries. We begin with eight empty
ones.

`books_of` returns an `int&`, a reference to the number inside the table. That is why the caller can write `+= 2` behind
the call and change the table itself.

The name is stored in the entry, next to the number. It has to be, because the hash alone cannot tell two names in the
same bucket apart.

## How full is too full?

With 8 buckets and 8 names, each bucket has about one entry, and finding costs one or two steps. With 8 buckets and 8000
names, each has about 1000. That is linear search again, only divided by 8. So the number of buckets has to **grow**
with the number of entries.

A good rule: when there are as many entries as buckets, double the buckets. Every name then needs a new place, because
`% 8` has become `% 16`:

```cpp
void grow(Table& table) {
    Table bigger;
    bigger.buckets.resize(table.buckets.size() * 2);
    for (const std::vector<Entry>& bucket : table.buckets) {
        for (const Entry& entry : bucket) {
            books_of(bigger, entry.name) = entry.books;
        }
    }
    table = bigger;
}
```

`resize` gives a vector as many boxes as you ask for. Growing once costs O(n). But it happens at 8, 16, 32 and so on,
less and less often. Spread over all the names, it is a small constant cost for each. So finding and adding both take
O(1) on average. On average, because there is no promise: if all names land in one bucket, it is O(n). With a decent
hash function that does not happen by accident.

## `std::unordered_map`

The library has all of this ready:

```cpp run
#include <iostream>
#include <string>
#include <unordered_map>

int main() {
    std::unordered_map<std::string, int> books;
    books["Hana"] += 2;
    books["Omar"] += 1;
    books["Hana"] += 3;

    std::cout << books["Hana"] << " " << books.size() << "\n";
    std::cout << books.contains("Lisa") << "\n";
    std::cout << books["Lisa"] << " " << books.size() << "\n";
}
```

```output
5 2
0
0 3
```

A **map** goes from a key to a value. In the angle brackets stands the type of the key first, then that of the value.
`books["Hana"]` does what our `books_of` did, with everything that follows from it. Look at the last line. We only
wanted to **look** at Lisa, and now there are 3 readers. `[]` makes an entry if there is none.

To look without adding, ask `contains`, or use `at`. It insists that the key is there:

```cpp crash
#include <iostream>
#include <string>
#include <unordered_map>

int main() {
    const std::unordered_map<std::string, int> books = {{"Hana", 5}};
    std::cout << books.at("Hana") << "\n";
    std::cout << books.at("Lisa") << "\n";
}
```

```
terminate called after throwing an instance of 'std::out_of_range'
```

The program stops, because there is nothing to return. This is what you want when a missing key can only be a mistake.
When it is normal, ask first.

If you need only the keys, without values, take `std::unordered_set`. "Have I seen this before?" is its favourite
question.

## Walking through

```cpp run
#include <algorithm>
#include <iostream>
#include <string>
#include <unordered_map>
#include <vector>

int main() {
    const std::unordered_map<std::string, int> books
        = {{"Hana", 5}, {"Omar", 1}, {"Finn", 8}};
    std::vector<std::string> names;
    int total = 0;
    for (const auto& [name, count] : books) {
        names.push_back(name);
        total += count;
    }
    std::sort(names.begin(), names.end());
    std::cout << names[0] << " " << total << "\n";
}
```

```output
Finn 14
```

`const auto& [name, count]` takes each entry apart into its key and its value. The order in which they come means
nothing. It may even change when the table grows. That is what "unordered" says. If you need them in order, sort the
keys, as here, or use the structure of the next lesson.

A hash table answers one question, and nearly nothing beats it: **is this key there, and what belongs to it?**

## Remember

- A hash function turns a key into a number, always the same one, spread as evenly as possible.
- Collisions are normal. Each bucket holds a few entries, and you compare the keys themselves.
- The buckets are doubled when the table gets full. That keeps find and add at O(1) on average.
- `std::unordered_map<Key, Value>`: `[]` adds a missing key, `contains` only asks, `at` insists.
- There is no order. Sort the keys if you print them.
