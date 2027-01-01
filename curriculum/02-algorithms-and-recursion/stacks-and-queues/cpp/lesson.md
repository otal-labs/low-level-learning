# Stacks and queues

You go back in a web browser. Which page appears? The last one you were on. You go back again: the one before that. A
café gets five orders. Which is made first? The first that came. Both keep a row of things, and both are strict about
where things are added and taken out. Being strict is what makes them simple and quick.

- A **stack** is like a pile of plates: put on top, take from the top. Last in, first out.
- A **queue** is like the one at a counter: join at the end, leave at the front. First in, first out.

You have met a stack before. The frames of your function calls are one.

## A vector is a stack already

```cpp run
#include <iostream>
#include <string>
#include <vector>

int main() {
    std::vector<std::string> visited;
    visited.push_back("home");
    visited.push_back("news");
    visited.push_back("weather");
    while (!visited.empty()) {
        std::cout << visited.back() << "\n";
        visited.pop_back();
    }
}
```

```output
weather
news
home
```

Adding is called **push**, and taking out is called **pop**. `back()` looks at the last value and `pop_back()` removes
it. They are two steps on purpose: `pop_back` returns nothing. All three work only at the end of the vector, where
nothing has to move, so each costs O(1).

What if there is nothing to take?

```cpp crash
#include <iostream>
#include <vector>

int main() {
    std::vector<int> pages = {7};
    pages.pop_back();
    pages.pop_back();
    std::cout << pages.size() << "\n";
}
```

```
Assertion '!this->empty()' failed.
```

The assertion says what had to be true: not empty. As with an index that is too large, this check is on in this app and
usually off in a finished program. Then the size would silently become a gigantic number. So ask `empty()` before every
`back()` and `pop_back()`.

## Saying what you mean

If something is meant to be a stack, nobody should reach into the middle of it. `std::stack` is a box around a container
that leaves only the top open:

```cpp run
#include <iostream>
#include <queue>
#include <stack>

int main() {
    std::stack<int> pile;
    std::queue<int> line;
    for (int i = 1; i <= 3; ++i) {
        pile.push(i);
        line.push(i);
    }
    while (!pile.empty()) {
        std::cout << pile.top() << " " << line.front() << "\n";
        pile.pop();
        line.pop();
    }
}
```

```output
3 1
2 2
1 3
```

The same three numbers go in, and they come out in opposite order. That is the whole difference. A stack has `top()`,
and a queue has `front()`. There is no `pile[1]` and no loop over all of them, because then it would not be a stack any
more. A reader who sees `std::queue` knows at once what is going to happen.

## Matching brackets

Here is the problem that stacks were made for. In `(a[i] + b)` each closing bracket has to fit the **last one that is
still open**. Last opened, first closed. That is a stack:

```
read   stack           
(      (
[      ( [
]      (          fits the [ on top, take it off
)                 fits the ( on top, take it off
end               nothing is left: all is well
```

What can go wrong? A closing bracket that does not fit the one on top. A closing bracket when the stack is empty. And
something left over at the end. These three cases are everything there is, and you will write them in the exercise.

A simple counter would not be enough. In `(]` the number of opening and closing brackets is the same, and in `([)]` even
each kind is right.

## A queue that goes round

How do you build a queue on a row of boxes? Adding at the end is no problem. But taking out happens at the front, and a
vector would have to move everybody one box to the left. That costs O(n) for each departure. Let the people stand, and
move the front:

```memory
{"areas": [
  {"array": ["A", "B", "C", "", ""], "note": "`first` is 0, `count` is 3"},
  {"name": "A leaves", "below": true, "array": ["", "B", "C", "", ""], "note": "`first` is 1, `count` is 2"},
  {"name": "D, E and F come", "below": true, "array": ["F", "B", "C", "D", "E"], "note": "`first` is 1, `count` is 5"}
]}
```

Look at F. The boxes ended, but the one of A was free again, so F went there. The row goes on at the beginning, as on a
clock where 12 is followed by 1. This is a **ring buffer**. You know the calculation from the train that arrived after
midnight:

```cpp run
#include <array>
#include <cassert>
#include <iostream>

struct Orders {
    std::array<char, 5> items{};
    std::size_t first = 0;
    std::size_t count = 0;
};

void push(Orders& orders, char value) {
    assert(orders.count < orders.items.size());
    orders.items[(orders.first + orders.count) % orders.items.size()]
        = value;
    ++orders.count;
}

char pop(Orders& orders) {
    assert(orders.count > 0);
    const char value = orders.items[orders.first];
    orders.first = (orders.first + 1) % orders.items.size();
    --orders.count;
    return value;
}

int main() {
    Orders orders;
    for (char c : {'A', 'B', 'C'}) {
        push(orders, c);
    }
    std::cout << pop(orders) << "\n";
    for (char c : {'D', 'E', 'F'}) {
        push(orders, c);
    }
    while (orders.count > 0) {
        std::cout << pop(orders) << " ";
    }
    std::cout << "\n";
}
```

```output
A
B C D E F 
```

`first + count` is the box behind the last one, and `%` brings it back to the beginning when it goes past the end. No
loop anywhere: each operation is O(1), however long the queue is.

The size is fixed, so a full ring has to refuse, and here it does so with an `assert`. In many programs that is exactly
what you want. The sound on your computer goes through a ring buffer right now, and a buffer that grew without end would
be a bug. When the queue has to grow, `std::queue` does it for you. Inside it uses a `std::deque`, a container that is
quick at both ends.

## Which one?

Ask what should come next. The newest: undo, back, brackets, "finish what you began last". That is a stack. The oldest:
orders, messages, anything where it has to be fair. That is a queue. In the lesson on graphs you will see that this one
choice turns a search from "as deep as possible" into "the nearest first".

## Remember

- Stack: push and pop at the same end. Last in, first out. `std::stack`, or a vector with `push_back`, `back`,
  `pop_back`.
- Queue: in at the end, out at the front. First in, first out. `std::queue`.
- Looking and removing are two steps. Ask `empty()` before both.
- Do not take things from the front of a vector in a loop. Each time costs O(n).
- A ring buffer finds its boxes with `(first + count) % size` and moves nothing.
