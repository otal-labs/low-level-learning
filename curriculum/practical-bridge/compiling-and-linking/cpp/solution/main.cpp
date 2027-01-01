#include <iostream>
#include <string>
#include <vector>

struct Symbol {
    std::string file;
    char kind;
    std::string name;
};

// Returns the index of the first symbol with this name and letter, or -1.
int find_symbol(const std::vector<Symbol>& symbols, const std::string& name, char kind) {
    for (int i = 0; i < static_cast<int>(symbols.size()); i++) {
        if (symbols[i].kind == kind && symbols[i].name == name) {
            return i;
        }
    }
    return -1;
}

int main() {
    std::vector<Symbol> symbols;
    Symbol next;
    while (std::cin >> next.file >> next.kind >> next.name) {
        symbols.push_back(next);
    }

    bool linked = true;
    for (int i = 0; i < static_cast<int>(symbols.size()); i++) {
        const Symbol& s = symbols[i];
        int first = find_symbol(symbols, s.name, 'T');
        if (s.kind == 'U' && first == -1 && find_symbol(symbols, s.name, 'W') == -1) {
            std::cout << "undefined reference to " << s.name << " in " << s.file << "\n";
            linked = false;
        } else if (s.kind == 'T' && first < i) {
            std::cout << "multiple definition of " << s.name << " in " << s.file << ", first in " << symbols[first].file << "\n";
            linked = false;
        }
    }
    if (find_symbol(symbols, "main", 'T') == -1) {
        std::cout << "undefined reference to main\n";
        linked = false;
    }
    if (linked) {
        std::cout << "linked\n";
    }
}
