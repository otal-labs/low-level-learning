#include <format>
#include <iostream>
#include <string>
#include <vector>

struct Bag {
    std::string owner;
    double kilos = 0;
};

// Returns how many kilos the bag is over the limit, or 0.
double over_limit(const Bag& bag) {
    const double limit = 23;
    return bag.kilos > limit ? bag.kilos - limit : 0;
}

int main() {
    std::vector<Bag> bags;
    Bag next;
    while (std::cin >> next.owner >> next.kilos) {
        bags.push_back(next);
    }

    double total = 0;
    for (const auto& bag : bags) {
        const double over = over_limit(bag);
        if (over > 0) {
            std::cout << std::format("{:<10}{:>6.1f}\n", bag.owner, over);
            total += over;
        }
    }
    std::cout << std::format("{} bags, {:.1f} kg over\n", bags.size(), total);
}
