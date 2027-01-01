#include <concepts>
#include <iostream>
#include <string>
#include <vector>

// TODO: a concept Shipment. A type is one if a const object of it has
// - weight(), which gives something that can become a double, and
// - label(), which gives something that can become a std::string.

struct Letter {
    std::string to;
    // TODO: a letter always weighs 0.02 kg. Its label is "letter to " and the name.
};

struct Crate {
    int number = 0;
    double kilos = 0;
    // TODO: a crate weighs what it weighs. Its label is "crate " and the number.
};

// TODO: static_assert that both are a Shipment and that a std::string is not

// Prints the label of the heaviest one, and the weight of all together.
// TODO: a template that accepts a vector of any Shipment
void report(const std::vector<int>& items) {
    std::cout << "heaviest: ?, total " << items.size() << " kg\n";
}

int main() {
    std::vector<Letter> letters;
    std::vector<Crate> crates;
    std::string kind;
    while (std::cin >> kind) {
        if (kind == "letter") {
            Letter next;
            std::cin >> next.to;
            letters.push_back(next);
        } else if (kind == "crate") {
            Crate next;
            std::cin >> next.number >> next.kilos;
            crates.push_back(next);
        }
    }
    // TODO: report the letters, then the crates
}
