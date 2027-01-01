#include "tool.h"

#include <algorithm>
#include <utility>

namespace {
constexpr int loan_days = 7;
}

Tool::Tool(std::string name) : name_(std::move(name)) {}

void Tool::lend(const std::string& person, int day) {
    person_ = person;
    lent_on_ = day;
}

void Tool::take_back() {
    person_.clear();
}

int Tool::due_day() const {
    return lent_on_ + loan_days;
}

int Tool::days_late(int day) const {
    return std::max(0, day - due_day());
}
