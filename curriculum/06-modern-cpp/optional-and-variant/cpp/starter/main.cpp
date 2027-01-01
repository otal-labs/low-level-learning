#include <iostream>
#include <optional>
#include <string>
#include <variant>

struct Forward {
    int steps = 0;
};
struct Turn {
    bool left = false;
};
struct Say {
    std::string word;
};

using Order = std::variant<Forward, Turn, Say>;

// Reads one order from the rest of a line. Returns nothing if it makes no sense.
std::optional<Order> read_order(const std::string& verb, const std::string& what) {
    // TODO: forward NUMBER, turn left, turn right, say WORD
    if (verb == "say") {
        return Say{what};
    }
    return std::nullopt;
}

struct Robot {
    int x = 0;
    int y = 0;
    int direction = 0;  // 0 north, 1 east, 2 south, 3 west

    // TODO: one operator() for each kind of order. Then main can call std::visit(robot, *order).
};

int main() {
    Robot robot;
    std::string verb;
    std::string what;
    while (std::cin >> verb >> what) {
        std::optional<Order> order = read_order(verb, what);
        if (!order) {
            std::cout << "what does " << verb << " " << what << " mean?\n";
            continue;
        }
        // TODO: carry it out
    }
    std::cout << "at " << robot.x << " " << robot.y << "\n";
}
