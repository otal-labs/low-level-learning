#include <algorithm>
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

Tariff hourly(int price) {
    return [price](int minutes) { return (minutes + 59) / 60 * price; };
}

Tariff capped(int most, Tariff inner) {
    return [most, inner = std::move(inner)](int minutes) { return std::min(most, inner(minutes)); };
}

Tariff free_for(int first_minutes, Tariff inner) {
    return [first_minutes, inner = std::move(inner)](int minutes) {
        return minutes <= first_minutes ? 0 : inner(minutes - first_minutes);
    };
}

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
    if (kind == "hourly") {
        return hourly(number);
    }
    if (kind == "capped" || kind == "free") {
        std::optional<Tariff> inner = read_tariff();
        if (!inner) {
            return std::nullopt;
        }
        return kind == "capped" ? capped(number, std::move(*inner)) : free_for(number, std::move(*inner));
    }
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
