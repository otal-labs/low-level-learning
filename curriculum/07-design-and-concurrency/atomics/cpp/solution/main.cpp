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
        for (int n = next_.fetch_add(1); n <= last_; n = next_.fetch_add(1)) {
            const int found = divisors(n);
            if (found == 2) {
                primes_++;
            }
            raise_most(found);
        }
    }

    int primes() const { return primes_; }
    int most() const { return most_; }

private:
    // Makes most_ as large as found, if it is smaller.
    void raise_most(int found) {
        int seen = most_.load();
        while (found > seen && !most_.compare_exchange_weak(seen, found)) {
            // seen holds the new value now, so look again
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
