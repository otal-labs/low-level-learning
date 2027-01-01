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

    // TODO: remove what does not fit, sort the rest, and count the bargains
    for (const Flat& flat : flats) {
        std::cout << flat.street << " " << flat.rent << " " << flat.rooms << "\n";
    }
}
