#pragma once

#include <map>
#include <optional>
#include <string>

// The bookings of one meeting room on one day. Times are minutes since midnight. A booking from
// 540 to 600 includes 540 and not 600, so the next one can begin at 600.
class Room {
public:
    // Books the room. Returns false, and changes nothing, when it is taken at any moment in
    // between, or when the times make no sense: from is not before to, or they are not between 0
    // and 1440.
    bool book(int from, int to, const std::string& name);

    // Who has the room at this time? Nothing if nobody has.
    std::optional<std::string> who(int time) const;

    // The first moment from this time on at which the room is free. 1440 if it is taken until
    // midnight.
    int free_from(int time) const;

private:
    struct Booking {
        int to = 0;
        std::string name;
    };

    // The booking that includes this time, or nullptr.
    const Booking* booking_at(int time) const;

    std::map<int, Booking> bookings_;  // by the time at which they begin
};
