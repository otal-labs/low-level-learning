# Linked lists

A vector keeps its values side by side. That is its strength, because you get to number 500 in one step. It is also its
weakness. To put something in at the front, every value has to move one box to the right. A **linked list** gives up the
order in memory. Each value stands wherever there is room, and carries a note that says who comes next.

It works like a relay race in which nobody knows the whole order. Each runner knows one thing only: whom to hand the
baton to.

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Node {
    std::string name;
    int next = -1;
};

int main() {
    const std::vector<Node> nodes = {{"Aino", 2}, {"Dora", -1}, {"Ben", 3},
        {"Cleo", 1}};
    const int first = 0;

    for (int at = first; at != -1; at = nodes[at].next) {
        std::cout << nodes[at].name << "\n";
    }
}
```

```output
Aino
Ben
Cleo
Dora
```

One element with its note is called a **node**. Here `next` is the index of the node that follows, and -1 means that
nobody does. That is why it is an `int` and not a `std::size_t`, which could not be -1. The vector is only the storage.
The order of the race is in the notes:

```memory
{"areas": [
  {"cells": [{"label": "first", "value": "0", "to": "nodes[0]"}]},
  {"name": "`nodes`", "cells": [
    {"label": "0", "value": "Aino, next 2", "to": "nodes[2]"},
    {"label": "1", "value": "Dora, next -1"},
    {"label": "2", "value": "Ben, next 3", "to": "nodes[3]"},
    {"label": "3", "value": "Cleo, next 1", "to": "nodes[1]"}]}
]}
```

Look at the loop, because every list loop looks like this. Begin at the first. As long as there is a node, use it. Then
do not add 1, but go where the note says.

## Putting something in between

Mia joins and runs between Aino and Ben. In a vector you would move everybody after her. Here you write two notes:

```memory
{"steps": [
  {"title": "before", "areas": [
    {"name": "Aino", "cells": [{"value": "next 2", "to": "Ben"}]},
    {"name": "Ben", "cells": [{"value": "next 3"}]}]},
  {"title": "after", "areas": [
    {"name": "Aino", "cells": [{"value": "next 4", "to": "Mia"}], "note": "written second"},
    {"name": "Mia", "cells": [{"value": "next 2", "to": "Ben"}], "note": "written first"},
    {"name": "Ben", "cells": [{"value": "next 3"}]}]}
]}
```

The order of the two matters. First Mia gets the note that Aino had, so she points to Ben. Then Aino gets the index of
Mia. Do it the other way round, and Aino's old note is gone before anybody has copied it. The rest of the list is still
in the vector, and nothing leads there any more.

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Node {
    std::string name;
    int next = -1;
};

struct Team {
    std::vector<Node> nodes;
    int first = -1;
};

int new_node(Team& team, const std::string& name, int next) {
    team.nodes.push_back({name, next});
    return static_cast<int>(team.nodes.size()) - 1;
}

void insert_first(Team& team, const std::string& name) {
    team.first = new_node(team, name, team.first);
}

void insert_after(Team& team, int before, const std::string& name) {
    const int added = new_node(team, name, team.nodes[before].next);
    team.nodes[before].next = added;
}

int find(const Team& team, const std::string& name) {
    for (int at = team.first; at != -1; at = team.nodes[at].next) {
        if (team.nodes[at].name == name) {
            return at;
        }
    }
    return -1;
}

void print(const Team& team) {
    for (int at = team.first; at != -1; at = team.nodes[at].next) {
        std::cout << team.nodes[at].name << " ";
    }
    std::cout << "\n";
}

int main() {
    Team team;
    insert_first(team, "Ben");
    insert_first(team, "Aino");
    print(team);
    insert_after(team, find(team, "Aino"), "Mia");
    print(team);
}
```

```output
Aino Ben 
Aino Mia Ben 
```

`new_node` always appends to the vector, at the end, where it is cheap. The new node is made with the old note already
in it, so the first of the two steps cannot be forgotten.

Inserting costs O(1), however long the list is. But `find` has to walk, and that is O(n). Often you know the place
already, and then the list wins.

## Taking something out

To remove Mia, you do not touch Mia. You tell the one **before** her to skip her:

```memory
{"steps": [
  {"title": "before", "areas": [
    {"name": "Aino", "cells": [{"value": "next 4", "to": "Mia"}]},
    {"name": "Mia", "cells": [{"value": "next 2", "to": "Ben"}]},
    {"name": "Ben", "cells": [{"value": "next 3"}]}]},
  {"title": "after", "areas": [
    {"name": "Aino", "cells": [{"value": "next 2", "to": "Ben"}]},
    {"name": "Mia", "below": true, "cells": [{"value": "next 2", "to": "Ben"}], "note": "still in the vector, but nobody leads there"},
    {"name": "Ben", "cells": [{"value": "next 3"}]}]}
]}
```

So while you search you have to remember where you came from. And there is a special case that everybody forgets once:
the first node has nobody before it. There it is `first` that has to change.

```cpp
int before = -1;
int at = team.first;
while (at != -1 && team.nodes[at].name != name) {
    before = at;
    at = team.nodes[at].next;
}
```

When this loop ends, `at` is the node you want, or -1 if there is none. `before` is the one in front of it, or -1 if
`at` is the first. That gives three cases, and you will handle them in the exercise.

## Walking off the end

What happens if you ask for the next one without asking whether there is one?

```cpp crash
#include <iostream>
#include <vector>

struct Node {
    int value = 0;
    int next = -1;
};

int main() {
    const std::vector<Node> nodes = {{7, 1}, {8, 2}, {9, -1}};
    int at = 0;
    while (nodes[at].value != 10) {
        at = nodes[at].next;
    }
    std::cout << "found at " << at << "\n";
}
```

```
Assertion '__n < this->size()' failed.
```

The 10 is not in the list. After the 9 comes -1, and the loop looks into a node that does not exist. A vector's index is
never negative, so the -1 turns into a gigantic number, and that is surely not less than the size. Put the check in
front: `while (at != -1 && nodes[at].value != 10)`.

## The library's list

`std::list` is a linked list in which every node knows its neighbours on **both** sides. You do not see the notes. You
hold a place in the list instead, an **iterator**:

```cpp run
#include <algorithm>
#include <iostream>
#include <list>
#include <string>

int main() {
    std::list<std::string> team = {"Aino", "Ben", "Cleo"};
    const auto ben = std::find(team.begin(), team.end(), "Ben");
    if (ben != team.end()) {
        team.insert(ben, "Mia");
        team.erase(ben);
    }
    for (const std::string& name : team) {
        std::cout << name << " ";
    }
    std::cout << "\n";
}
```

```output
Aino Mia Cleo 
```

`std::find` walks and returns the place. If there is nothing, it returns `team.end()`, the place behind the last, which
plays the part of our -1. `insert` puts the new one **before** the place you name. `auto` lets the compiler write the
type, which is long here. Because each node knows the one before it, `erase` needs no help from you.

In the list, each node is a small piece of memory of its own, linked by its place in memory and not by an index. How
that works belongs to the stage about memory. The walk, the two notes and the first node are the same.

## Which one?

| | Vector | Linked list |
| --- | --- | --- |
| get to number i | O(1) | O(i), walk there |
| insert or remove at a known place | O(n), move the rest | O(1), change notes |
| walk through all | very quick | slower, because the nodes lie scattered |
| memory | the values only | the values and the notes |

In practice, the vector wins far more often than this table suggests. Computers are very good at reading memory from
left to right and bad at jumping around, so moving a few hundred values is quicker than you would think. Take a list
when you insert and remove a lot at places you already hold. When in doubt, take a vector.

## Remember

- A node holds a value and says where the next one is. The list knows the first.
- Walk with `for (int at = first; at != -1; at = nodes[at].next)`.
- Insert: first give the new node the old note, then change the one before.
- Remove: the one before skips it. The first node is a special case.
- `std::list` has all this. A `std::vector` is still the better first choice.
