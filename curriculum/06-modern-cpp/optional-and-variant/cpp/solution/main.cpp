#include <cctype>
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

// Returns the number, or nothing if the text is not made of one to four digits.
std::optional<int> read_number(const std::string& text) {
    if (text.empty() || text.size() > 4) {
        return std::nullopt;
    }
    int number = 0;
    for (unsigned char c : text) {
        if (!std::isdigit(c)) {
            return std::nullopt;
        }
        number = number * 10 + (c - '0');
    }
    return number;
}

// Reads one order from the rest of a line. Returns nothing if it makes no sense.
std::optional<Order> read_order(const std::string& verb, const std::string& what) {
    if (verb == "say") {
        return Say{what};
    }
    if (verb == "turn" && (what == "left" || what == "right")) {
        return Turn{what == "left"};
    }
    if (verb == "forward") {
        if (std::optional<int> steps = read_number(what)) {
            return Forward{*steps};
        }
    }
    return std::nullopt;
}

struct Robot {
    int x = 0;
    int y = 0;
    int direction = 0;  // 0 north, 1 east, 2 south, 3 west

    void operator()(const Forward& order) {
        switch (direction) {
        case 0:
            y += order.steps;
            break;
        case 1:
            x += order.steps;
            break;
        case 2:
            y -= order.steps;
            break;
        default:
            x -= order.steps;
        }
    }
    void operator()(const Turn& order) { direction = (direction + (order.left ? 3 : 1)) % 4; }
    void operator()(const Say& order) { std::cout << "\"" << order.word << "\"\n"; }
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
        std::visit(robot, *order);
    }
    std::cout << "at " << robot.x << " " << robot.y << "\n";
}
