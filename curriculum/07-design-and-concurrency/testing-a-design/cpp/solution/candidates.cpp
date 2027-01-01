// Several versions of parse_time. Two of them are right. Write your tests from the description in
// the header first, and only read this file when you are done.
#include "candidates.hpp"

#include <algorithm>
#include <map>

namespace {

using Time = std::optional<int>;

bool digit(char c) {
    return c >= '0' && c <= '9';
}

bool shape(std::string_view t) {
    return t.size() == 5 && digit(t[0]) && digit(t[1]) && t[2] == ':' && digit(t[3]) && digit(t[4]);
}

int hours(std::string_view t) {
    return (t[0] - '0') * 10 + (t[1] - '0');
}

int minutes(std::string_view t) {
    return (t[3] - '0') * 10 + (t[4] - '0');
}

Time amber(std::string_view t) {
    if (!shape(t) || hours(t) > 23 || minutes(t) > 59) {
        return std::nullopt;
    }
    return hours(t) * 60 + minutes(t);
}

Time birch(std::string_view t) {
    if (!shape(t) || hours(t) > 24 || minutes(t) > 59) {
        return std::nullopt;
    }
    return hours(t) * 60 + minutes(t);
}

Time cedar(std::string_view t) {
    if (!shape(t) || hours(t) > 23 || minutes(t) > 60) {
        return std::nullopt;
    }
    return hours(t) * 60 + minutes(t);
}

Time dune(std::string_view t) {
    constexpr std::string_view largest = "29:59";
    if (t.size() != largest.size() || t[2] != ':') {
        return std::nullopt;
    }
    for (std::size_t i = 0; i < t.size(); i++) {
        if (i != 2 && (t[i] < '0' || t[i] > largest[i])) {
            return std::nullopt;
        }
    }
    const int time = hours(t) * 60 + minutes(t);
    return time < 24 * 60 ? Time(time) : std::nullopt;
}

Time ember(std::string_view t) {
    return amber(t.substr(0, 5));
}

Time fjord(std::string_view t) {
    const int time = amber(t).value_or(0);
    return time == 0 ? std::nullopt : Time(time);
}

Time grove(std::string_view t) {
    if (t.size() != 5 || std::count_if(t.begin(), t.end(), digit) != 4 || digit(t[2])) {
        return std::nullopt;
    }
    return hours(t) > 23 || minutes(t) > 59 ? std::nullopt : Time(hours(t) * 60 + minutes(t));
}

Time haze(std::string_view t) {
    return amber(t).value_or(-1);
}

Time iris(std::string_view t) {
    const Time time = amber(t);
    return time ? Time(hours(t) * 60 + (t[4] - '0')) : time;
}

}  // namespace

ParseTime find_candidate(std::string_view name) {
    static const std::map<std::string_view, ParseTime> candidates = {
        {"amber", amber}, {"birch", birch}, {"cedar", cedar}, {"dune", dune}, {"ember", ember},
        {"fjord", fjord}, {"grove", grove}, {"haze", haze},   {"iris", iris},
    };
    const auto found = candidates.find(name);
    return found == candidates.end() ? nullptr : found->second;
}
