#include <iostream>
#include <string>
#include <vector>

struct Jumper {
    std::string name;
    int cm = 0;
};

// Sorts by height, the highest first. Equal heights keep their order.
void sort(std::vector<Jumper>& jumpers) {
    for (std::size_t i = 1; i < jumpers.size(); ++i) {
        const Jumper current = jumpers[i];
        std::size_t gap = i;
        while (gap > 0 && jumpers[gap - 1].cm < current.cm) {
            jumpers[gap] = jumpers[gap - 1];
            --gap;
        }
        jumpers[gap] = current;
    }
}

int main() {
    std::vector<Jumper> jumpers;
    Jumper next;
    while (std::cin >> next.name >> next.cm) {
        jumpers.push_back(next);
    }

    sort(jumpers);

    std::size_t place = 1;
    for (std::size_t i = 0; i < jumpers.size(); ++i) {
        if (i > 0 && jumpers[i].cm < jumpers[i - 1].cm) {
            place = i + 1;
        }
        std::cout << place << ". " << jumpers[i].name << " " << jumpers[i].cm << "\n";
    }
}
