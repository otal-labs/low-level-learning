#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

struct Flat {
    std::string street;
    int rent = 0;
    int rooms = 0;
};

int main() {
    int max_rent = 0;
    int min_rooms = 0;
    std::cin >> max_rent >> min_rooms;

    std::vector<Flat> flats;
    Flat next;
    while (std::cin >> next.street >> next.rent >> next.rooms) {
        flats.push_back(next);
    }

    std::erase_if(flats, [max_rent, min_rooms](const Flat& flat) {
        return flat.rent > max_rent || flat.rooms < min_rooms;
    });
    std::sort(flats.begin(), flats.end(), [](const Flat& a, const Flat& b) {
        if (a.rooms != b.rooms) {
            return a.rooms > b.rooms;
        }
        if (a.rent != b.rent) {
            return a.rent < b.rent;
        }
        return a.street < b.street;
    });
    const auto bargains = std::count_if(flats.begin(), flats.end(), [max_rent](const Flat& flat) {
        return flat.rent <= max_rent / 2;
    });

    for (const Flat& flat : flats) {
        std::cout << flat.street << " " << flat.rent << " " << flat.rooms << "\n";
    }
    std::cout << flats.size() << " fit, " << bargains << " at half the price or less\n";
}
