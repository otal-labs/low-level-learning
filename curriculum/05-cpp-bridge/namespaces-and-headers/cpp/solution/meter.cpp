#include "meter.hpp"

#include <algorithm>

namespace parking {

namespace {

const int max_minutes = 120;

// Returns how many minutes a coin buys, or 0 for a coin the meter does not know.
int minutes_for(int cents) {
    switch (cents) {
    case 20:
        return 10;
    case 50:
        return 30;
    case 100:
        return 60;
    default:
        return 0;
    }
}

}  // namespace

bool Meter::insert(int cents) {
    const int bought = minutes_for(cents);
    if (bought == 0 || minutes_ + bought > max_minutes) {
        return false;
    }
    minutes_ += bought;
    return true;
}

void Meter::wait(int minutes) {
    minutes_ -= std::min(minutes, minutes_);
}

}  // namespace parking
