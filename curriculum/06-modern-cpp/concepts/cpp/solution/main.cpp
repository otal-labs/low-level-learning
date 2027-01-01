#include <concepts>
#include <iostream>
#include <string>
#include <vector>

template <typename T>
concept Shipment = requires(const T& item) {
    { item.weight() } -> std::convertible_to<double>;
    { item.label() } -> std::convertible_to<std::string>;
};

struct Letter {
    std::string to;

    double weight() const { return 0.02; }
    std::string label() const { return "letter to " + to; }
};

struct Crate {
    int number = 0;
    double kilos = 0;

    double weight() const { return kilos; }
    std::string label() const { return "crate " + std::to_string(number); }
};

static_assert(Shipment<Letter>);
static_assert(Shipment<Crate>);
static_assert(!Shipment<std::string>);

// Prints the label of the heaviest one, and the weight of all together.
template <Shipment T>
void report(const std::vector<T>& items) {
    if (items.empty()) {
        std::cout << "nothing\n";
        return;
    }
    const T* heaviest = &items[0];
    double total = 0;
    for (const T& item : items) {
        if (item.weight() > heaviest->weight()) {
            heaviest = &item;
        }
        total += item.weight();
    }
    std::cout << "heaviest: " << heaviest->label() << ", total " << total << " kg\n";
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
    report(letters);
    report(crates);
}
