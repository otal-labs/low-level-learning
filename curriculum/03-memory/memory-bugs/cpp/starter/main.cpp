#include <iostream>
#include <string>
#include <vector>

struct Guest {
    std::string name;
    int brings;
};

struct Summary {
    Guest most;
    int people;
};

Summary* summarise(const std::vector<Guest>& guests) {
    Summary* summary = new Summary;
    summary->most = guests[0];
    for (std::size_t i = 0; i <= guests.size(); ++i) {
        summary->people += 1 + guests[i].brings;
        if (guests[i].brings > summary->most.brings) {
            summary->most = guests[i];
        }
    }
    return summary;
}

int main() {
    std::vector<Guest> guests;
    Guest* first = nullptr;
    Guest guest;
    while (std::cin >> guest.name >> guest.brings) {
        guests.push_back(guest);
        if (first == nullptr) {
            first = &guests[0];
        }
    }
    if (first != nullptr) {
        std::cout << "first: " << first->name << " brings " << first->brings << "\n";
    }
    Summary* summary = summarise(guests);
    if (!guests.empty()) {
        std::cout << "most: " << summary->most.name << " brings " << summary->most.brings << "\n";
    }
    std::cout << "people: " << summary->people << "\n";
}
