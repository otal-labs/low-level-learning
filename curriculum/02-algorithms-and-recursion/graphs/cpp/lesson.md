# Graphs

In a school, news travels from friend to friend. Ada tells her friends, they tell theirs. Who will never hear of it? And
after how many steps does it reach Eli? In a tree there is one way down to each node. Here you can go in circles, there
are several ways to the same person, and somebody may have no connection at all. Things with connections between them
are called a **graph**. The things are **nodes**, and the connections are **edges**.

```
   0 ─── 1
   │     │
   2 ─── 3 ─── 4        5
```

Roads and towns, web pages with links, the fields of a chess board and the moves between them: once you see it as a
graph, the same two programs solve them all.

## Writing it down

For every node we keep the list of its neighbours. This is called an **adjacency list**. A vector of vectors is just
right for it:

```cpp run
#include <iostream>
#include <vector>

using Graph = std::vector<std::vector<int>>;

void connect(Graph& graph, int a, int b) {
    graph[a].push_back(b);
    graph[b].push_back(a);
}

int main() {
    Graph friends(6);
    connect(friends, 0, 1);
    connect(friends, 0, 2);
    connect(friends, 1, 3);
    connect(friends, 2, 3);
    connect(friends, 3, 4);

    for (std::size_t person = 0; person < friends.size(); ++person) {
        std::cout << person << ":";
        for (int other : friends[person]) {
            std::cout << " " << other;
        }
        std::cout << "\n";
    }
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

`using Graph = ...;` gives a long type a short name. `Graph friends(6)` begins with six empty rows, one for each person.
`friends[3]` is the row of person 3.

Friendship goes both ways, so `connect` writes it down on both sides. For one-way streets you would leave out the second
line.

## Going wide

After how many steps does the news reach each person? It spreads in waves. First Ada, person 0. Then all who are one
step away. Then everybody who is one step from those, and so on.

To do this you need a list of people that you have found but whose friends you have not looked at yet, and you must take
the **oldest** first. That is a queue. The search is called **breadth first search**.

```cpp run
#include <iostream>
#include <queue>
#include <vector>

using Graph = std::vector<std::vector<int>>;

std::vector<int> distances(const Graph& graph, int start) {
    std::vector<int> distance(graph.size(), -1);
    std::queue<int> found;
    distance[start] = 0;
    found.push(start);

    while (!found.empty()) {
        const int here = found.front();
        found.pop();
        for (int next : graph[here]) {
            if (distance[next] == -1) {
                distance[next] = distance[here] + 1;
                found.push(next);
            }
        }
    }
    return distance;
}

int main() {
    const Graph friends = {{1, 2}, {0, 3}, {0, 3}, {1, 2, 4}, {3}, {}};
    for (int steps : distances(friends, 0)) {
        std::cout << steps << " ";
    }
    std::cout << "\n";
}
```

```output
0 1 1 2 3 -1 
```

`distance` has two jobs. It holds the answer, and -1 means "not found yet". (`distance(graph.size(), -1)` makes a vector
of that size filled with -1.) So a person gets into the queue only once, at the moment they are found.

Why is the first distance always the shortest? Because of the queue. Everybody at distance 1 leaves it before anybody at
distance 2, and so on. When person 3 is found for the first time, nobody can come later with a shorter way.

Every node goes through the queue once, and every edge is looked at twice, once from each side. So the whole search is
O(nodes + edges). Person 5 still has -1 at the end. The news never gets there.

## Going deep

The other plan: go on as far as you can, and only turn back when there is nothing new. That is **depth first search**,
and it is recursion once more:

```cpp run
#include <iostream>
#include <vector>

using Graph = std::vector<std::vector<int>>;

void visit(const Graph& graph, int here, std::vector<bool>& visited) {
    visited[here] = true;
    std::cout << here << " ";
    for (int next : graph[here]) {
        if (!visited[next]) {
            visit(graph, next, visited);
        }
    }
}

int main() {
    const Graph friends = {{1, 2}, {0, 3}, {0, 3}, {1, 2, 4}, {3}, {}};
    std::vector<bool> visited(friends.size(), false);
    visit(friends, 0, visited);
    std::cout << "\n";
}
```

```output
0 1 3 2 4 
```

From 0 to 1, on to 3, on to 2. From 2 you could go to 0 or 3, but both are visited, so back to 3 and on to 4. It reaches
everything that can be reached, but it says nothing about the shortest way: it came to 2 by way of 1 and 3, although 0
and 2 are friends.

`visited` is a reference. All the calls have to write on the same list. With a copy, each call would only know its own
way.

Use it for questions like "can I get there at all?", "which nodes belong together?", or "is there a circle?". And note
how little separates the two. Swap the queue for a stack, and the first program goes deep instead of wide.

## Do not go in circles

In a tree you never come back to where you were. In a graph you do. Forget to write down who has been visited, and 0
calls 1, 1 calls 0, 0 calls 1:

```cpp crash
#include <iostream>
#include <vector>

using Graph = std::vector<std::vector<int>>;

int count(const Graph& graph, int here) {
    int total = 1;
    for (int next : graph[here]) {
        total += count(graph, next);
    }
    return total;
}

int main() {
    const Graph friends = {{1}, {0}};
    std::cout << count(friends, 0) << "\n";
}
```

This function counts the nodes of a tree correctly. In a graph it ends in a `stack-overflow`, and with a queue in place
of the recursion it would never end at all. So in every graph search, two questions come first. How do I know that I
have been here? And do I write it down at the moment I **find** the node, before anybody else can find it again?

## A maze is a graph

There is no list of neighbours in a maze:

```
S.#
..#
#.E
```

But you can calculate them. Every free field is a node, and it is connected to the fields above, below, left and right
of it, if they are free and inside:

```cpp
struct Place {
    int row = 0;
    int col = 0;
};

for (const Place& step : {Place{-1, 0}, Place{1, 0}, Place{0, -1},
        Place{0, 1}}) {
    const Place next{here.row + step.row, here.col + step.col};
    if (next.row < 0 || next.row >= rows || next.col < 0
            || next.col >= cols) {
        continue; // outside
    }
    // look at maze[next.row][next.col]
}
```

Check the borders before you look at the field, for the same reason as always. Everything else stays: a distance for
every field, a queue, now of places, and waves from the start. The first time the wave reaches the exit, you have the
shortest way.

## Remember

- A graph is nodes and edges. An adjacency list, a vector of vectors, keeps the neighbours of each node.
- Breadth first search uses a queue and finds the fewest steps.
- Depth first search uses recursion, and finds out what can be reached.
- Mark a node when you find it, or you will go in circles.
- In a grid, calculate the four neighbours, and check the borders first.
