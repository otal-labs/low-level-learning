#pragma once

#include <string>

// A tool that members of the club can borrow for a week.
class Tool {
public:
    explicit Tool(std::string name);

    const std::string& name() const { return name_; }
    const std::string& person() const { return person_; }
    bool is_lent() const { return !person_.empty(); }

    void lend(const std::string& person, int day);
    void take_back();

    // The last day on which a lent tool can be returned in time.
    int due_day() const;

    // By how many days a lent tool is late on a day, 0 if it is not.
    int days_late(int day) const;

private:
    std::string name_;
    std::string person_; // who has it, empty when it is free
    int lent_on_ = 0;
};
