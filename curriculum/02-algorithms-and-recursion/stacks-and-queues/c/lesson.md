# Stacks and queues

You press undo in a text editor. Which change is taken back? The last one. You press it again: the one before that. A
printer gets five documents. Which is printed first? The first that came. Both programs keep a row of things, and both
are strict about where things are added and taken out. Being strict is what makes them simple and quick.

- A **stack** is like a pile of plates: put on top, take from the top. Last in, first out.
- A **queue** is like the one at a counter: join at the end, leave at the front. First in, first out.

You have met a stack before. The frames of your function calls are one.

## A stack is an array and a count

```c run
#include <stdio.h>

int main(void) {
    int items[10];
    int count = 0;

    items[count++] = 4;   // push 4
    items[count++] = 8;   // push 8
    items[count++] = 15;  // push 15
    while (count > 0) {
        printf("%d ", items[--count]);  // pop
    }
    printf("\n");
    return 0;
}
```

```output
15 8 4 
```

Adding is called **push**, and taking out is called **pop**. `count` is the number of things, and so it is also the
index of the next free box. `items[count++] = 4` uses the old value of `count` as the index and then adds one. `--count`
takes one off first and then uses the new value. The place of the two signs decides about it, before or after the name.

Nothing is erased by a pop. The 15 is still in its box, but it lies above `count`, and nobody looks there.

## Functions that change a struct

An array and a count that belong together: that asks for a struct, and for functions `push` and `pop`. But a struct is
copied when it goes into a function. A `push` that works on a copy is useless.

You know the way out. `scanf` had the same problem, and you solved it with `&`: hand over the **place** of the variable
and not its value. Now you write the other side of it:

```c run
#include <stdio.h>

struct stack {
    int items[100];
    int count;
};

void push(struct stack *s, int value) {
    s->items[s->count] = value;
    s->count++;
}

int pop(struct stack *s) {
    s->count--;
    return s->items[s->count];
}

int main(void) {
    struct stack undo = {.count = 0};
    push(&undo, 4);
    push(&undo, 8);
    printf("%d\n", pop(&undo));
    printf("%d left\n", undo.count);
    return 0;
}
```

```output
8
1 left
```

Three signs belong together:

```
struct stack *s     s holds the place of a stack
&undo               the place of undo
s->count            go to that place, and there to the member count
```

`undo.count` with a dot is for the struct itself. `s->count` with an arrow is for its place. There is only one stack
here. Both names lead to it, so what `push` does is seen in `main`. The stage about memory looks at such places,
called **pointers**, much more closely. For now the pattern is enough: `*` in the parameter, `&` in the call, `->`
inside.

## The two ends

Every stack has two edges: popping when it is empty, and pushing when it is full. Nobody checks here:

```c crash
#include <stdio.h>

struct stack {
    int items[100];
    int count;
};

int pop(struct stack *s) {
    s->count--;
    return s->items[s->count];
}

int main(void) {
    struct stack undo = {.count = 0};
    printf("%d\n", pop(&undo));
    return 0;
}
```

```
main.c:10:20: runtime error: index -1 out of bounds for type 'int [100]'
```

Is this a mistake in `pop` or in `main`? You have to decide, and then say so. If popping an empty stack can only come
from a mistake in the program, write `assert(s->count > 0);` at the top. If it is normal, like a user who presses undo
too often, let the caller ask first: `if (undo.count > 0)`. The same goes for a full stack and `push`.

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

Now the queue. You add at the end, as with a stack. But taking out happens at the front. If you moved everybody one box
to the left each time, one departure would cost O(n) steps. Let the people stand, and move the front:

```memory
{"areas": [
  {"array": ["A", "B", "C", "", ""], "note": "`first` is 0, `count` is 3"},
  {"name": "A leaves", "below": true, "array": ["", "B", "C", "", ""], "note": "`first` is 1, `count` is 2"},
  {"name": "D, E and F come", "below": true, "array": ["F", "B", "C", "D", "E"], "note": "`first` is 1, `count` is 5"}
]}
```

Look at F. The array ended, but the box of A was free again, so F went there. The row goes on at the beginning, as on a
clock where 12 is followed by 1. This is a **ring buffer**. You know the calculation from the train that arrived after
midnight:

```c run
#include <assert.h>
#include <stdio.h>

#define SIZE 5

struct queue {
    char items[SIZE];
    int first;
    int count;
};

void enqueue(struct queue *q, char value) {
    assert(q->count < SIZE);
    int end = (q->first + q->count) % SIZE;
    q->items[end] = value;
    q->count++;
}

char dequeue(struct queue *q) {
    assert(q->count > 0);
    char value = q->items[q->first];
    q->first = (q->first + 1) % SIZE;
    q->count--;
    return value;
}

int main(void) {
    struct queue jobs = {.count = 0};
    for (char c = 'A'; c <= 'C'; c++) {
        enqueue(&jobs, c);
    }
    printf("%c\n", dequeue(&jobs));
    for (char c = 'D'; c <= 'F'; c++) {
        enqueue(&jobs, c);
    }
    while (jobs.count > 0) {
        printf("%c ", dequeue(&jobs));
    }
    printf("\n");
    return 0;
}
```

```output
A
B C D E F 
```

`first + count` is the box behind the last one, and `% SIZE` brings it back to the beginning when it goes past the end.
No loop anywhere: each operation is O(1), however long the queue is. The sound on your computer goes through a ring
buffer like this one right now, and so do the keys you type.

## Remember

- Stack: push and pop at the same end. Last in, first out.
- Queue: in at the end, out at the front. First in, first out.
- To let a function change a struct: `struct stack *s` in the function, `&undo` in the call, `s->count` inside.
- Decide what happens when it is empty and when it is full, and check it.
- A ring buffer finds its boxes with `(first + count) % SIZE` and moves nothing.
