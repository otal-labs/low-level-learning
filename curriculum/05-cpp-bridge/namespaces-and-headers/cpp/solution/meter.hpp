#pragma once

namespace parking {

// A parking meter. It turns coins into minutes, and minutes run out.
class Meter {
public:
    // Takes a coin of so many cents. Returns false for a coin it does not know, or when the time
    // would go over the maximum. Then nothing changes.
    bool insert(int cents);

    // So many minutes go by. The time never goes below 0.
    void wait(int minutes);

    int minutes() const { return minutes_; }

private:
    int minutes_ = 0;
};

}  // namespace parking
