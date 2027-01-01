#include <iostream>
#include <string>
#include <vector>

// Counts how often each value was added, and remembers the values in the order they first came.
// TODO: make it work for any type that has ==. For now it only knows int.
class Tally {
public:
    void add(int value) {
        // TODO: this counts nothing yet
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
        int value;
        int count = 0;
    };
    std::vector<Entry> entries_;
};

// TODO: a function template read_all<T>() that reads values until the input ends and returns
// a Tally of them

int main() {
    std::string kind;
    std::cin >> kind;
    if (kind == "numbers") {
        Tally tally;
        int value = 0;
        while (std::cin >> value) {
            tally.add(value);
        }
        tally.print();
    }
    // TODO: words, and letters
}
