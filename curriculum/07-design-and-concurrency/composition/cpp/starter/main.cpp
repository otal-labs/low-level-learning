#include <functional>
#include <iostream>
#include <optional>
#include <string>
#include <utility>

// Works out a price in cents from the minutes somebody has parked.
using Tariff = std::function<int(int minutes)>;

Tariff flat(int price) {
    return [price](int) { return price; };
}

// TODO: Tariff hourly(int price)
// TODO: Tariff capped(int most, Tariff inner)
// TODO: Tariff free_for(int first_minutes, Tariff inner)

// Reads one tariff, together with the one inside it. Nothing if it makes no sense.
std::optional<Tariff> read_tariff() {
    std::string kind;
    int number = 0;
    if (!(std::cin >> kind >> number)) {
        return std::nullopt;
    }
    if (kind == "flat") {
        return flat(number);
    }
    // TODO: the other kinds. For capped and free, read the inner tariff with read_tariff.
    return std::nullopt;
}

int main() {
    const std::optional<Tariff> tariff = read_tariff();
    if (!tariff) {
        std::cout << "no such tariff\n";
        return 0;
    }
    int minutes = 0;
    while (std::cin >> minutes) {
        std::cout << minutes << " min: " << (*tariff)(minutes) << "\n";
    }
}
