#include <iostream>
#include <memory>
#include <string>

struct Tool {
    std::string name;
    int uses = 0;
};

// describe borrows the tool. It can be nullptr.
std::string describe(const Tool* tool) {
    if (!tool) {
        return "nothing";
    }
    return tool->name + " (" + std::to_string(tool->uses) + ")";
}

int main() {
    std::unique_ptr<Tool> alice;
    std::unique_ptr<Tool> bob;
    std::string command;
    while (std::cin >> command) {
        if (command == "buy") {
            alice = std::make_unique<Tool>();
            std::cin >> alice->name;
        } else if (command == "pass") {
            if (alice) {
                bob = std::move(alice);
            }
        } else if (command == "use") {
            if (alice) {
                ++alice->uses;
            }
            if (bob) {
                ++bob->uses;
            }
        } else if (command == "show") {
            std::cout << "Alice: " << describe(alice.get()) << ", Bob: " << describe(bob.get()) << "\n";
        }
    }
}
