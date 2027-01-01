# Small interfaces

You know how to make members private. That alone does not make a good class. A class can hide all of its data and still
force everybody who uses it to know how it works. This lesson is about the choice that matters more than `private`:
which functions to offer at all.

## A class that hides nothing

A phone keeps the numbers that were called last. Here is a class for it, with every member private:

```cpp
class History {
public:
    const std::vector<std::string>& numbers() const;
    void insert_at_front(const std::string& number);
    void remove_at(std::size_t index);
    void set_max_size(std::size_t size);
    std::size_t max_size() const;
    void cut_to_max_size();

private:
    std::vector<std::string> numbers_;
    std::size_t max_size_ = 4;
};
```

To add a number, a caller has to look for it in `numbers()`, remove it if it is there, insert it at the front, and cut
the rest. The rules of the class, *newest first*, *no number twice*, *not more than four*, are not in the class. They
are in the heads of the callers. And because `numbers()` hands out a `std::vector`, you can never store them in any
other way.

Ask what the callers want to say. They want to say "this number was called":

```cpp run
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <span>
#include <string>
#include <vector>

// The numbers called last, newest first, each only once.
class History {
public:
    // Remembers that a number was called just now.
    void called(const std::string& number) {
        std::erase(numbers_, number);
        numbers_.insert(numbers_.begin(), number);
        numbers_.resize(std::min(numbers_.size(), max_size));
    }

    // Good until the next call of called().
    std::span<const std::string> newest_first() const { return numbers_; }

private:
    static constexpr std::size_t max_size = 4;
    std::vector<std::string> numbers_;
};

int main() {
    History history;
    for (const std::string number : {"555-01", "555-02", "555-03",
            "555-01", "555-04", "555-05"}) {
        history.called(number);
    }
    for (const std::string& number : history.newest_first()) {
        std::cout << number << "\n";
    }
}
```

```output
555-05
555-04
555-01
555-03
```

Six functions became two. The same work is done, but on the inside, in three lines that are always run together. Nobody
can forget one. The user of the class has to know three sentences.

`static constexpr` makes one constant for the class, not one for each object.

## Deep and shallow

Picture a class as a box. The top edge is what a user has to learn: functions, parameters, rules. The area is what it
does for them.

```
 shallow                          deep
┌──────────────────────────┐     ┌───────┐
│ insert remove set cut... │     │called │
└──────────────────────────┘     │newest │
 much to learn, little done      │       │
                                 │       │
                                 └───────┘
                                  little to learn, much done
```

A good class is **deep**. `std::vector` is: behind `push_back` stand allocation, growing, moving and cleaning up, and
you used it in your first week. `std::string` is.

The opposite is a class with a `get_x` and a `set_x` for every member, and functions that only pass their parameters on.
Each adds something to learn and saves nothing.

## What to hide: decisions

What belongs together in a class? Not "everything that happens first" and "everything that happens second". Put a
**decision** in each: a thing that could have been done differently and may change one day. How is the history stored?
How many does it keep? What does the file look like? What counts as the same number?

Then test yourself: *if I change this decision, how many files do I have to open?* If the answer is one, the decision is
hidden. If the number 4 stands in the class and also in the menu that draws the list, it has leaked.

Types leak decisions too. Compare these three:

```cpp
// stored in a vector, for ever
const std::vector<std::string>& numbers() const;
// stored side by side somehow
std::span<const std::string> newest_first() const;
// stored in any way
void for_each(const std::function<void(const std::string&)>& f) const;
```

Each hides more than the one before, and is a little less comfortable. The middle one is a good compromise here. There
is no prize for hiding the most. Hide what is likely to change.

Another leak that is easy to miss: a function returns a time as text, `"14:05"`. Now everyone who wants to compare two
times has to take the text apart, and they all know the format. Return a number, or a small type with `<=>`, and make
text of it at the last moment, where it is shown.

## Names

A name is the shortest piece of documentation, and the only one that everybody reads. Some tests:

- Can you guess from the call what happens? `history.called(number)` says what took place. `history.update(number,
  true)` says nothing.
- Is it hard to find a name? Then the function probably does two things. `check_and_store` is two functions.
- Does a yes or no parameter appear? `draw(menu, true, false)` cannot be read. Make two functions, or use an `enum
  class`.
- Does the class end in `Manager`, `Helper` or `Handler`? Ask what it really does. Often no single decision is in it.

The unit is part of the name when the type does not say it: `timeout_ms`. Better still, let the type say it.

## The comment comes first

Write the comment of a function before its body. If you cannot say in one or two sentences what it does for the caller,
the function is not right yet, and at this moment it costs you nothing to change it.

Say what the declaration cannot: what happens at the edges, what the caller has to respect. Do not say how it is done.
"Searches the vector from the front" is a decision you wanted to hide. "Does nothing if it is not there" is something
the caller needs. And do not repeat the name: `// Returns the size` above `size()` helps nobody.

## One reason to change

A last test. Think about who could ask for a change. If the designer of the screen and the person who does the accounts
both make you edit the same class, it has two jobs. A class that works out a price *and* prints it changes when the tax
changes, and when somebody wants wider columns. Split it: one calculates and returns, the other prints. As a present,
you can now test the calculation without reading output.

Not everything has to be a member, either. A function that can do its work with the public functions of a class is
better off outside, as a free function next to it. Then the part that can break the private rules stays small.

Do not overdo it. Twenty classes with one tiny function each are as hard to understand as a single large one, because
now the difficulty is in how they fit together. Split when there are two decisions, not when there are forty lines.

## Remember

- A good class does much and asks its user to learn little.
- `private` is not enough. The functions must not make the caller do the steps.
- Put each decision that may change into one place. Count the files you would have to open.
- If a function is hard to name, it does two things.
- Write the comment first: what it does for the caller, and what happens at the edges.
