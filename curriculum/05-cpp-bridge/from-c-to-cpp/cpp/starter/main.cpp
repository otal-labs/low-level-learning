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
    // TODO
    (void)bag;
    return 0;
}

int main() {
    std::vector<Bag> bags;
    // TODO: read the bags, then print the table and the last line
    std::cout << std::format("{} bags, {:.1f} kg over\n", bags.size(), 0.0);
}
