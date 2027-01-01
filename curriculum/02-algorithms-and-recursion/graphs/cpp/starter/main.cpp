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
    // TODO
    const Place start = find(maze, 'S');
    return start.row;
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
