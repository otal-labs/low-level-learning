#include <iostream>
#include <string>
#include <vector>

// Counts how often each value was added, and remembers the values in the order they first came.
template <typename T>
class Tally {
public:
    void add(const T& value) {
        for (Entry& entry : entries_) {
            if (entry.value == value) {
                entry.count++;
                return;
            }
        }
        entries_.push_back({value, 1});
    }

    // Prints one line for each value: the value, a colon, and how often it came.
    void print() const {
        for (const Entry& entry : entries_) {
            std::cout << entry.value << ": " << entry.count << "\n";
        }
    }

private:
    struct Entry {
        T value;
        int count = 0;
    };
    std::vector<Entry> entries_;
};

template <typename T>
Tally<T> read_all() {
    Tally<T> tally;
    T value{};
    while (std::cin >> value) {
        tally.add(value);
    }
    return tally;
}

int main() {
    std::string kind;
    std::cin >> kind;
    if (kind == "numbers") {
        read_all<int>().print();
    } else if (kind == "words") {
        read_all<std::string>().print();
    } else if (kind == "letters") {
        read_all<char>().print();
    }
}
