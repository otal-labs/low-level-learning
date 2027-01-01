#include <format>
#include <iostream>
#include <string>
#include <vector>

enum class Level { empty, low, fine };

struct Item {
    std::string name;
    int quantity = 0;
    double price = 0;
};

double worth(const Item& item) {
    return item.quantity * item.price;
}

Level level_of(const Item& item) {
    if (item.quantity == 0) {
        return Level::empty;
    }
    if (item.quantity < 10) {
        return Level::low;
    }
    return Level::fine;
}

std::string to_text(Level level) {
    switch (level) {
    case Level::empty:
        return "empty";
    case Level::low:
        return "low";
    case Level::fine:
        return "fine";
    }
    return "";
}

int main() {
    std::vector<Item> items;
    Item next;
    while (std::cin >> next.name >> next.quantity >> next.price) {
        items.push_back(next);
    }
    if (items.empty()) {
        std::cout << "No items\n";
        return 0;
    }

    std::size_t best = 0;
    for (std::size_t i = 0; i < items.size(); ++i) {
        std::cout << std::format("{} {:.2f} {}\n", items[i].name, worth(items[i]), to_text(level_of(items[i])));
        if (worth(items[i]) > worth(items[best])) {
            best = i;
        }
    }
    std::cout << std::format("Most valuable: {}\n", items[best].name);
}
