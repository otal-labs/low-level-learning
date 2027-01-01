#include <iostream>
#include <memory>
#include <string>

struct Tool {
    std::string name;
    int uses = 0;
};

// describe borrows the tool. It can be nullptr.
std::string describe(const Tool* tool) {
    // TODO: the name and the uses, like "saw (1)"
    (void)tool;
    return "nothing";
}

int main() {
    std::unique_ptr<Tool> alice;
    std::unique_ptr<Tool> bob;
    std::string command;
    while (std::cin >> command) {
        if (command == "buy") {
            std::string name;
            std::cin >> name;
            // TODO
        } else if (command == "pass") {
            // TODO
        } else if (command == "use") {
            // TODO
        } else if (command == "show") {
            std::cout << "Alice: " << describe(alice.get()) << ", Bob: " << describe(bob.get()) << "\n";
        }
    }
}
