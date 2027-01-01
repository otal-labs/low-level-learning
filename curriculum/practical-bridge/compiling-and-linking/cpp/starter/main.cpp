#include <iostream>
#include <string>
#include <vector>

struct Symbol {
    std::string file;
    char kind;
    std::string name;
};

int main() {
    std::vector<Symbol> symbols;
    Symbol next;
    while (std::cin >> next.file >> next.kind >> next.name) {
        symbols.push_back(next);
    }

    // TODO: go through the symbols and print a line for every problem.

    std::cout << "linked\n";
}
