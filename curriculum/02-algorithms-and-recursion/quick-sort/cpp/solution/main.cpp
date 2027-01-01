#include <algorithm>
#include <format>
#include <iostream>
#include <string>
#include <vector>

struct Offer {
    std::string shop;
    int cents = 0;
    int days = 0;
};

// Cheapest first. The same price: the quicker one first. That is the same too: by name.
bool better(const Offer& a, const Offer& b) {
    if (a.cents != b.cents) {
        return a.cents < b.cents;
    }
    if (a.days != b.days) {
        return a.days < b.days;
    }
    return a.shop < b.shop;
}

int main() {
    std::vector<Offer> offers;
    Offer next;
    while (std::cin >> next.shop >> next.cents >> next.days) {
        offers.push_back(next);
    }

    std::sort(offers.begin(), offers.end(), better);

    for (const Offer& offer : offers) {
        std::cout << std::format("{} {}.{:02} in {} days\n", offer.shop, offer.cents / 100, offer.cents % 100, offer.days);
    }
}
