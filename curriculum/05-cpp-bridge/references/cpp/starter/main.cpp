#include <algorithm>
#include <iostream>
#include <map>
#include <string>

struct Tank {
    int capacity = 0;
    int litres = 0;
};

// Pours from one tank into the other, as much as is wanted, is there, and fits.
// Returns how many litres were poured.
int pour(Tank from, Tank to, int wanted) {
    // TODO: this works on copies, and does not look at the capacity
    from.litres -= wanted;
    to.litres += wanted;
    return wanted;
}

int main() {
    std::map<std::string, Tank> tanks = {{"a", {50, 0}}, {"b", {30, 0}}, {"c", {10, 0}}};
    std::cin >> tanks["a"].litres >> tanks["b"].litres >> tanks["c"].litres;

    std::string from;
    std::string to;
    int wanted = 0;
    while (std::cin >> from >> to >> wanted) {
        std::cout << "poured " << pour(tanks[from], tanks[to], wanted) << "\n";
    }
    std::cout << "a " << tanks["a"].litres << ", b " << tanks["b"].litres << ", c " << tanks["c"].litres << "\n";
}
