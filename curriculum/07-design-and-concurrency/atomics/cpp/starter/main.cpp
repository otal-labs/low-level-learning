#include <atomic>
#include <iostream>
#include <thread>
#include <vector>

// How many numbers from 1 to n divide n without a rest.
int divisors(int n) {
    int count = 0;
    for (int d = 1; d <= n; d++) {
        if (n % d == 0) {
            count++;
        }
    }
    return count;
}

// Looks at all numbers from first to last. Several threads can call run() at the same time and
// share the work.
class Search {
public:
    Search(int first, int last) : next_(first), last_(last) {}

    void run() {
        // TODO: take numbers until there are none left. This looks at a single one.
        const int n = next_;
        const int found = divisors(n);
        if (found == 2) {
            primes_++;
        }
        raise_most(found);
    }

    int primes() const { return primes_; }
    int most() const { return most_; }

private:
    // Makes most_ as large as found, if it is smaller.
    void raise_most(int found) {
        // TODO: another thread can come between these two lines
        if (found > most_) {
            most_ = found;
        }
    }

    std::atomic<int> next_;  // the next number that nobody has looked at yet
    const int last_;
    std::atomic<int> primes_ = 0;
    std::atomic<int> most_ = 0;  // the most divisors that any number had so far
};

int main() {
    int first = 0;
    int last = 0;
    std::cin >> first >> last;

    Search search(first, last);
    {
        std::vector<std::jthread> threads;
        for (int i = 0; i < 4; i++) {
            threads.emplace_back([&search] { search.run(); });
        }
    }
    std::cout << "primes: " << search.primes() << "\n";
    std::cout << "most divisors: " << search.most() << "\n";
}
