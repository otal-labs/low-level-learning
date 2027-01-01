#include <iostream>
#include <string>
#include <vector>

struct Jumper {
    std::string name;
    int cm = 0;
};

// Sorts by height, the highest first. Equal heights keep their order.
void sort(std::vector<Jumper>& jumpers) {
    // TODO: insertion sort, without <algorithm>
    (void)jumpers;
}

int main() {
    std::vector<Jumper> jumpers;
    Jumper next;
    while (std::cin >> next.name >> next.cm) {
        jumpers.push_back(next);
    }

    sort(jumpers);

    // TODO: print the place, too. Equal heights share a place.
    for (const Jumper& jumper : jumpers) {
        std::cout << jumper.name << " " << jumper.cm << "\n";
    }
}
