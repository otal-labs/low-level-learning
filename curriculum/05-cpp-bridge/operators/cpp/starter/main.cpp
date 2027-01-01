#include <iostream>
#include <vector>

// The time of a lap, in seconds. Read and printed as minutes:seconds, like 1:05.
class Lap {
public:
    Lap() = default;
    explicit Lap(int seconds) : seconds_(seconds) {}
    int seconds() const { return seconds_; }

    // TODO: the comparisons, and +=

private:
    int seconds_ = 0;
};

// TODO: print it as 1:05
std::ostream& operator<<(std::ostream& out, Lap lap) {
    return out << lap.seconds();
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
    // TODO: sort, and print the three lines
    std::cout << "best " << laps[0] << "\n";
}
