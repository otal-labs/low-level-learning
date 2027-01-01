#include "room.hpp"

#include <iterator>

const Room::Booking* Room::booking_at(int time) const {
    const auto next = bookings_.upper_bound(time);
    if (next == bookings_.begin()) {
        return nullptr;
    }
    const Booking& before = std::prev(next)->second;
    return time < before.to ? &before : nullptr;
}

bool Room::book(int from, int to, const std::string& name) {
    if (from < 0 || to > 1440 || from >= to || booking_at(from) != nullptr) {
        return false;
    }
    const auto next = bookings_.upper_bound(from);
    if (next != bookings_.end() && next->first < to) {
        return false;
    }
    bookings_[from] = {to, name};
    return true;
}

std::optional<std::string> Room::who(int time) const {
    if (const Booking* booking = booking_at(time)) {
        return booking->name;
    }
    return std::nullopt;
}

int Room::free_from(int time) const {
    while (const Booking* booking = booking_at(time)) {
        time = booking->to;
    }
    return time;
}
