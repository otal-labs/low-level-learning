# Linked lists

An array keeps its values side by side. That is its strength, because you get to number 500 in one step. It is also its
weakness. To put something in at the front, every value has to move one box to the right. A **linked list** gives up the
order in memory. Each value stands wherever there is room, and carries a note that says who comes next.

It works like a paper chase. The first note tells you where the second is hidden, the second leads to the third, and the
last says "the end".

```c run
#include <stdio.h>

struct node {
    char stop[20];
    int next;
};

int main(void) {
    struct node nodes[4] = {
        {"Harbour", 2},
        {"Airport", -1},
        {"Museum", 3},
        {"Station", 1},
    };
    int first = 0;

    for (int at = first; at != -1; at = nodes[at].next) {
        printf("%s\n", nodes[at].stop);
    }
    return 0;
}
```

```output
Harbour
Museum
Station
Airport
```

One element with its note is called a **node**. Here `next` is the index of the node that follows, and -1 means that
nobody does. The array is only the storage. The order of the tram line is in the notes:

```memory
{"areas": [
  {"cells": [{"label": "first", "value": "0", "to": "nodes[0]"}]},
  {"name": "`nodes`", "cells": [
    {"label": "0", "value": "Harbour, next 2", "to": "nodes[2]"},
    {"label": "1", "value": "Airport, next -1"},
    {"label": "2", "value": "Museum, next 3", "to": "nodes[3]"},
    {"label": "3", "value": "Station, next 1", "to": "nodes[1]"}]}
]}
```

Look at the loop, because every list loop looks like this. Begin at the first. As long as there is a node, use it. Then
do not add 1, but go where the note says.

## Putting something in between

A new stop, Market, comes between Harbour and Museum. In an array you would move everything after it. Here you write two
notes:

```memory
{"steps": [
  {"title": "before", "areas": [
    {"name": "Harbour", "cells": [{"value": "next 2", "to": "Museum"}]},
    {"name": "Museum", "cells": [{"value": "next 3"}]}]},
  {"title": "after", "areas": [
    {"name": "Harbour", "cells": [{"value": "next 4", "to": "Market"}], "note": "written second"},
    {"name": "Market", "cells": [{"value": "next 2", "to": "Museum"}], "note": "written first"},
    {"name": "Museum", "cells": [{"value": "next 3"}]}]}
]}
```

The order of the two matters. First Market gets the note that Harbour had, so it points to Museum. Then Harbour gets the
index of Market. Do it the other way round, and Harbour's old note is gone before anybody has copied it. The rest of the
list is still in the array, and nothing leads there any more.

```c run
#include <stdio.h>
#include <string.h>

struct node {
    char stop[20];
    int next;
};

struct line {
    struct node nodes[50];
    int used;
    int first;
};

int new_node(struct line *l, const char stop[]) {
    int at = l->used;
    l->used++;
    snprintf(l->nodes[at].stop, sizeof l->nodes[at].stop, "%s", stop);
    l->nodes[at].next = -1;
    return at;
}

void insert_first(struct line *l, const char stop[]) {
    int at = new_node(l, stop);
    l->nodes[at].next = l->first;
    l->first = at;
}

void insert_after(struct line *l, int before, const char stop[]) {
    int at = new_node(l, stop);
    l->nodes[at].next = l->nodes[before].next;
    l->nodes[before].next = at;
}

int find(const struct line *l, const char stop[]) {
    for (int at = l->first; at != -1; at = l->nodes[at].next) {
        if (strcmp(l->nodes[at].stop, stop) == 0) {
            return at;
        }
    }
    return -1;
}

void print(const struct line *l) {
    for (int at = l->first; at != -1; at = l->nodes[at].next) {
        printf("%s ", l->nodes[at].stop);
    }
    printf("\n");
}

int main(void) {
    struct line tram = {.first = -1};
    insert_first(&tram, "Museum");
    insert_first(&tram, "Harbour");
    print(&tram);
    insert_after(&tram, find(&tram, "Harbour"), "Market");
    print(&tram);
    return 0;
}
```

```output
Harbour Museum 
Harbour Market Museum 
```

`struct line *l` is the place of the list, as with the stack in the last lesson. `new_node` takes the next box of the
storage that has never been used. An empty list has -1 as its `first`. Note that this is not 0, because 0 is a real
node.

Inserting costs O(1), however long the list is. But `find` has to walk, and that is O(n). Often you know the place
already, and then the list wins.

## Taking something out

To remove Market, you do not touch Market. You tell the one **before** it to skip it:

```memory
{"steps": [
  {"title": "before", "areas": [
    {"name": "Harbour", "cells": [{"value": "next 4", "to": "Market"}]},
    {"name": "Market", "cells": [{"value": "next 2", "to": "Museum"}]},
    {"name": "Museum", "cells": [{"value": "next 3"}]}]},
  {"title": "after", "areas": [
    {"name": "Harbour", "cells": [{"value": "next 2", "to": "Museum"}]},
    {"name": "Market", "below": true, "cells": [{"value": "next 2", "to": "Museum"}], "note": "still in the array, but nobody leads there"},
    {"name": "Museum", "cells": [{"value": "next 3"}]}]}
]}
```

So while you search you have to remember where you came from. And there is a special case that everybody forgets once:
the first node has nobody before it. There it is `first` that has to change.

```c
int before = -1;
int at = l->first;
while (at != -1 && strcmp(l->nodes[at].stop, stop) != 0) {
    before = at;
    at = l->nodes[at].next;
}
```

When this loop ends, `at` is the node you want, or -1 if there is none. `before` is the one in front of it, or -1 if
`at` is the first. That gives three cases, and you will handle them in the exercise.

## Walking off the end

What happens if you ask for the next one without asking whether there is one?

```c crash
#include <stdio.h>

struct node {
    int value;
    int next;
};

int main(void) {
    struct node nodes[3] = {{7, 1}, {8, 2}, {9, -1}};
    int at = 0;
    while (nodes[at].value != 10) {
        at = nodes[at].next;
    }
    printf("found at %d\n", at);
    return 0;
}
```

```
main.c:11:17: runtime error: index -1 out of bounds for type 'node [3]'
```

The 10 is not in the list. After the 9 comes -1, and the loop looks into a node that does not exist. Put the check in
front: `while (at != -1 && nodes[at].value != 10)`. If you ever see an index of -1 in a report, think of the end of a
list.

## Pointers later, the same idea

In most C programs a node does not hold an index but the place in memory of the next node, a pointer. Then the nodes
need no array, and can be made one by one when you need them. Everything else is the same: the walk, the two notes, the
special first node. You will build that in the memory stage. Lists with indexes are not only for practice, though. They
are used where everything has to stay in one block of memory.

## Which one?

| | Array | Linked list |
| --- | --- | --- |
| get to number i | O(1) | O(i), walk there |
| insert or remove at a known place | O(n), move the rest | O(1), change notes |
| walk through all | very quick | slower, because the nodes lie scattered |
| memory | the values only | the values and the notes |

In practice, the array wins far more often than this table suggests. Computers are very good at reading memory from left
to right and bad at jumping around, so moving a few hundred values is quicker than you would think. Take a list when you
insert and remove a lot at places you already hold. You will soon need one, inside a hash table.

## Remember

- A node holds a value and says where the next one is. The list knows the first.
- Walk with `for (int at = first; at != -1; at = nodes[at].next)`.
- Insert: first give the new node the old note, then change the one before.
- Remove: the one before skips it. The first node is a special case.
- Always ask whether there is a node before you look into it.
