#include <iostream>
#include <string>
#include <vector>

struct Function {
    std::string name;
    int self = 0;
    int total = 0;
};

int main() {
    std::vector<Function> functions;
    std::string stack;
    int samples = 0;
    while (std::cin >> stack >> samples) {
        // TODO: cut the stack into names, and add the samples to their functions
    }

    for (const Function& f : functions) {
        std::cout << f.name << " " << f.self << " " << f.total << "\n";
    }
    // TODO: the hottest function, or "no samples"
}
