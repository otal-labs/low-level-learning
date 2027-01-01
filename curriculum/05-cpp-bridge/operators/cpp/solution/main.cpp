#include <algorithm>
#include <compare>
#include <iomanip>
#include <iostream>
#include <vector>

// The time of a lap, in seconds. Read and printed as minutes:seconds, like 1:05.
class Lap {
public:
    Lap() = default;
    explicit Lap(int seconds) : seconds_(seconds) {}
    int seconds() const { return seconds_; }

    auto operator<=>(const Lap&) const = default;

    Lap& operator+=(Lap other) {
        seconds_ += other.seconds_;
        return *this;
    }

private:
    int seconds_ = 0;
};

std::ostream& operator<<(std::ostream& out, Lap lap) {
    return out << lap.seconds() / 60 << ":" << std::setw(2) << std::setfill('0') << lap.seconds() % 60;
}

// Reads 1:05. The char takes the colon.
std::istream& operator>>(std::istream& in, Lap& lap) {
    int minutes = 0;
    char colon = 0;
    int seconds = 0;
    if (in >> minutes >> colon >> seconds) {
        lap = Lap(minutes * 60 + seconds);
    }
    return in;
}

int main() {
    std::vector<Lap> laps;
    Lap next;
    while (std::cin >> next) {
        laps.push_back(next);
    }
    if (laps.empty()) {
        std::cout << "no laps\n";
        return 0;
    }

    Lap total;
    for (const Lap& lap : laps) {
        total += lap;
    }
    std::sort(laps.begin(), laps.end());
    std::cout << "sorted";
    for (const Lap& lap : laps) {
        std::cout << " " << lap;
    }
    std::cout << "\ntotal " << total << "\n";
    std::cout << "best " << laps.front() << (laps.front() == laps.back() ? ", all the same" : "") << "\n";
}
