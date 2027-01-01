# Graphs

Six islands, and ferries between some of them. Can you get from island 0 to island 4? With how few ferries? In a tree
there is one way down to each node. Here you can go in circles, there are several ways to the same place, and one island
has no ferry at all. Things with connections between them are called a **graph**. The things are **nodes**, and the
connections are **edges**.

```
   0 ─── 1
   │     │
   2 ─── 3 ─── 4        5
```

Roads and towns, people who know each other, web pages with links, the fields of a chess board and the moves between
them: once you see it as a graph, the same two programs solve them all.

## Writing it down

For every node we keep the list of its neighbours. This is called an **adjacency list**.

```c run
#include <stdio.h>

#define MAX 10

struct graph {
    int neighbours[MAX][MAX];
    int degree[MAX];
};

void connect(struct graph *g, int a, int b) {
    g->neighbours[a][g->degree[a]++] = b;
    g->neighbours[b][g->degree[b]++] = a;
}

int main(void) {
    struct graph ferries = {0};
    connect(&ferries, 0, 1);
    connect(&ferries, 0, 2);
    connect(&ferries, 1, 3);
    connect(&ferries, 2, 3);
    connect(&ferries, 3, 4);

    for (int island = 0; island < 6; island++) {
        printf("%d:", island);
        for (int i = 0; i < ferries.degree[island]; i++) {
            printf(" %d", ferries.neighbours[island][i]);
        }
        printf("\n");
    }
    return 0;
}
```

```output
0: 1 2
1: 0 3
2: 0 3
3: 1 2 4
4: 3
5:
```

`int neighbours[MAX][MAX]` is an array of arrays. `neighbours[3]` is the row for island 3, and `neighbours[3][2]` the
box number 2 in this row. `degree[3]` says how many boxes of the row are in use. It is the array with a count that you
know, once for every island.

`g->degree[a]++` in the brackets uses the old count as the index and then adds one, like a push. A ferry goes both ways,
so `connect` writes it down on both islands. For one-way streets you would leave out the second line.

## Going wide

How many ferries do you need at least to each island? Spread out in waves. First the island where you are. Then all that
are one ferry away. Then everything that is one ferry from those, and so on.

To do this you need a list of islands that you have found but not yet looked at, and you must take the **oldest** first.
That is a queue. The search is called **breadth first search**.

```c run
#include <stdio.h>

#define N 6

int main(void) {
    int neighbours[N][3] = {{1, 2}, {0, 3}, {0, 3}, {1, 2, 4}, {3}, {0}};
    int degree[N] = {2, 2, 2, 3, 1, 0};

    int distance[N];
    for (int i = 0; i < N; i++) {
        distance[i] = -1;
    }

    int queue[N];
    int first = 0;
    int end = 0;
    distance[0] = 0;
    queue[end++] = 0;

    while (first < end) {
        int here = queue[first++];
        for (int i = 0; i < degree[here]; i++) {
            int next = neighbours[here][i];
            if (distance[next] == -1) {
                distance[next] = distance[here] + 1;
                queue[end++] = next;
            }
        }
    }

    for (int i = 0; i < N; i++) {
        printf("island %d: %d\n", i, distance[i]);
    }
    return 0;
}
```

```output
island 0: 0
island 1: 1
island 2: 1
island 3: 2
island 4: 3
island 5: -1
```

(No ferry goes to island 5. Something has to stand between its braces, and `degree[5]` is 0, so nobody looks at it.)

`distance` has two jobs. It holds the answer, and -1 means "not found yet". So an island gets into the queue only once,
at the moment it is found. That is also why a plain array with N boxes is enough as the queue, without going round.

Why is the first distance always the shortest? Because of the queue. Everything at distance 1 leaves it before anything
at distance 2, and so on. When island 3 is found for the first time, nobody can come later with a shorter way.

Every node goes through the queue once, and every edge is looked at twice, once from each side. So the whole search is
O(nodes + edges). Island 5 still has -1 at the end: there is no way.

## Going deep

The other plan: go on as far as you can, and only turn back when there is nothing new. That is **depth first search**,
and it is recursion once more:

```c run
#include <stdio.h>

#define N 6

void visit(const int neighbours[N][3], const int degree[N], int visited[N],
        int here) {
    visited[here] = 1;
    printf("%d ", here);
    for (int i = 0; i < degree[here]; i++) {
        int next = neighbours[here][i];
        if (!visited[next]) {
            visit(neighbours, degree, visited, next);
        }
    }
}

int main(void) {
    const int neighbours[N][3] = {{1, 2}, {0, 3}, {0, 3}, {1, 2, 4}, {3},
        {0}};
    const int degree[N] = {2, 2, 2, 3, 1, 0};
    int visited[N] = {0};
    visit(neighbours, degree, visited, 0);
    printf("\n");
    return 0;
}
```

```output
0 1 3 2 4 
```

From 0 to 1, on to 3, on to 2. From 2 you could go to 0 or 3, but both are visited, so back to 3 and on to 4. It reaches
everything that can be reached, but it says nothing about the shortest way: it came to 2 by way of 1 and 3, although a
ferry goes there directly.

Use it for questions like "can I get there at all?", "which nodes belong together?", or "is there a circle?".

## Do not go in circles

In a tree you never come back to where you were. In a graph you do. Forget to write down who has been visited, and 0
calls 1, 1 calls 0, 0 calls 1:

```c crash
#include <stdio.h>

void visit(int here) {
    int other = here == 0 ? 1 : 0;
    if (other != here) {
        visit(other);
    }
}

int main(void) {
    visit(0);
    printf("done\n");
    return 0;
}
```

It ends in a `stack-overflow`, and with a queue in place of the recursion it would never end at all. So in every graph
search, two questions come first. How do I know that I have been here? And do I write it down at the moment I **find**
the node, before anybody else can find it again?

## A maze is a graph

There is no list of neighbours in a maze:

```
S.#
..#
#.E
```

But you can calculate them. Every free field is a node, and it is connected to the fields above, below, left and right
of it, if they are free and inside. Four small steps, kept in two arrays:

```c
int row_step[4] = {-1, 1, 0, 0};
int col_step[4] = {0, 0, -1, 1};

for (int d = 0; d < 4; d++) {
    int r = row + row_step[d];
    int c = col + col_step[d];
    if (r < 0 || r >= rows || c < 0 || c >= cols) {
        continue; // outside
    }
    // look at maze[r][c]
}
```

Check the borders before you look at the field, for the same reason as always. Everything else stays: a distance for
every field, a queue, waves from the start. A place in the queue is now a row and a column, so make a small struct for
it. The first time the wave reaches the exit, you have the shortest way.

## Remember

- A graph is nodes and edges. An adjacency list keeps the neighbours of each node.
- Breadth first search uses a queue and finds the fewest steps.
- Depth first search uses recursion, and finds out what can be reached.
- Mark a node when you find it, or you will go in circles.
- In a grid, calculate the four neighbours, and check the borders first.
