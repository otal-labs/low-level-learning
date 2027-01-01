#include "room.hpp"

bool Room::book(int from, int to, const std::string& name) {
    // TODO
    return from < to && !name.empty();
}

std::optional<std::string> Room::who(int time) const {
    // TODO
    (void)time;
    return std::nullopt;
}

int Room::free_from(int time) const {
    // TODO
    return time;
}
