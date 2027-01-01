#include <iostream>
#include <string>
#include <vector>

struct Guest {
    std::string name;
    int brings = 0;
};

struct Summary {
    Guest most;
    int people = 0;
};

Summary summarise(const std::vector<Guest>& guests) {
    Summary summary;
    for (std::size_t i = 0; i < guests.size(); ++i) {
        summary.people += 1 + guests[i].brings;
        if (i == 0 || guests[i].brings > summary.most.brings) {
            summary.most = guests[i];
        }
    }
    return summary;
}

int main() {
    std::vector<Guest> guests;
    Guest guest;
    while (std::cin >> guest.name >> guest.brings) {
        guests.push_back(guest);
    }
    Summary summary = summarise(guests);
    if (!guests.empty()) {
        std::cout << "first: " << guests[0].name << " brings " << guests[0].brings << "\n";
        std::cout << "most: " << summary.most.name << " brings " << summary.most.brings << "\n";
    }
    std::cout << "people: " << summary.people << "\n";
}
