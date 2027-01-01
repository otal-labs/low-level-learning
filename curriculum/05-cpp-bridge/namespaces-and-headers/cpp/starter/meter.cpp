#include "meter.hpp"

namespace parking {

// TODO: a helper in a namespace without a name that says how many minutes a coin buys

bool Meter::insert(int cents) {
    minutes_ += cents;
    return true;
}

void Meter::wait(int minutes) {
    minutes_ -= minutes;
}

}  // namespace parking
