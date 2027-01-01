#include <iostream>
#include <queue>
#include <string>
#include <vector>

struct Place {
    int row = 0;
    int col = 0;
};

Place find(const std::vector<std::string>& maze, char wanted) {
    for (std::size_t row = 0; row < maze.size(); ++row) {
        const std::size_t col = maze[row].find(wanted);
        if (col != std::string::npos) {
            return {static_cast<int>(row), static_cast<int>(col)};
        }
    }
    return {-1, -1};
}

// The fewest steps from S to E, or -1 if there is no way.
int shortest_way(const std::vector<std::string>& maze) {
    const int rows = static_cast<int>(maze.size());
    const int cols = static_cast<int>(maze[0].size());
    std::vector<std::vector<int>> distance(rows, std::vector<int>(cols, -1));

    std::queue<Place> found;
    const Place start = find(maze, 'S');
    distance[start.row][start.col] = 0;
    found.push(start);

    while (!found.empty()) {
        const Place here = found.front();
        found.pop();
        if (maze[here.row][here.col] == 'E') {
            return distance[here.row][here.col];
        }
        for (const Place& step : {Place{-1, 0}, Place{1, 0}, Place{0, -1}, Place{0, 1}}) {
            const Place next{here.row + step.row, here.col + step.col};
            if (next.row < 0 || next.row >= rows || next.col < 0 || next.col >= cols) {
                continue;
            }
            if (maze[next.row][next.col] == '#' || distance[next.row][next.col] != -1) {
                continue;
            }
            distance[next.row][next.col] = distance[here.row][here.col] + 1;
            found.push(next);
        }
    }
    return -1;
}

int main() {
    std::vector<std::string> maze;
    std::string line;
    while (std::getline(std::cin, line)) {
        maze.push_back(line);
    }

    const int steps = shortest_way(maze);
    if (steps == -1) {
        std::cout << "no way\n";
    } else {
        std::cout << steps << " steps\n";
    }
}
