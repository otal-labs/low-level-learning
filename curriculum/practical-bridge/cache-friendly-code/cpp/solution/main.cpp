#include <array>
#include <iostream>
#include <string>

constexpr long line_size = 64;
constexpr long places = 8;

class Cache {
public:
    Cache() { flush(); }

    void flush() { lines_.fill(-1); }

    // Reads an address and returns true if it was a miss.
    bool misses(long address) {
        long line = address / line_size;
        long& place = lines_[line % places];
        if (place == line) {
            return false;
        }
        place = line;
        return true;
    }

private:
    std::array<long, places> lines_; // -1 is an empty place
};

int main() {
    Cache cache;
    std::string command;
    while (std::cin >> command) {
        long address = 0;
        long count = 0;
        long step = 0;
        if (command == "read" && std::cin >> address) {
            std::cout << (cache.misses(address) ? "miss" : "hit") << "\n";
        } else if (command == "walk" && std::cin >> address >> count >> step) {
            long missed = 0;
            for (long i = 0; i < count; i++) {
                missed += cache.misses(address + i * step);
            }
            std::cout << count << " reads, " << missed << " misses\n";
        } else if (command == "flush") {
            cache.flush();
        }
    }
}
