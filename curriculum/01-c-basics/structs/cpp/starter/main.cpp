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
    // TODO: what all pieces of this item cost together
    return item.price;
}

Level level_of(const Item& item) {
    // TODO
    return item.quantity == 0 ? Level::empty : Level::fine;
}

std::string to_text(Level level) {
    // TODO: the word for the level
    return level == Level::low ? "?" : "??";
}

int main() {
    std::vector<Item> items;

    // TODO: read the items

    // TODO: print one line for each item, then the last line
    const Item item;
    std::cout << std::format("{} {:.2f} {}\n", items.size(), worth(item), to_text(level_of(item)));
}
