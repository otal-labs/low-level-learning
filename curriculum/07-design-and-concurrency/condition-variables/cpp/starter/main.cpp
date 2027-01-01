#include <algorithm>
#include <condition_variable>
#include <cstddef>
#include <iostream>
#include <mutex>
#include <optional>
#include <queue>
#include <string>
#include <thread>
#include <utility>
#include <vector>

// A queue between threads that holds at most so many items.
template <typename T>
class BoundedQueue {
public:
    explicit BoundedQueue(std::size_t capacity) : capacity_(capacity) {}

    // Puts an item in, and waits as long as the queue is full.
    void push(T item) {
        // TODO
        (void)item;
    }

    // Takes the oldest item out, and waits as long as there is none. Returns nothing when the
    // queue is closed and everything has been taken out.
    std::optional<T> pop() {
        // TODO
        return std::nullopt;
    }

    // Says that nothing more will come.
    void close() {
        // TODO
    }

    // The most items that were ever in it.
    std::size_t most() const {
        std::lock_guard guard(mutex_);
        return most_;
    }

private:
    const std::size_t capacity_;
    mutable std::mutex mutex_;  // protects everything below
    std::queue<T> items_;
    std::size_t most_ = 0;
    // TODO: what else?
};

struct Count {
    int words = 0;
    std::size_t letters = 0;
};

int main() {
    constexpr std::size_t capacity = 4;
    BoundedQueue<std::string> queue(capacity);
    std::vector<Count> counts(3);
    {
        std::vector<std::jthread> workers;
        for (Count& count : counts) {
            workers.emplace_back([&queue, &count] {
                while (const std::optional<std::string> word = queue.pop()) {
                    count.words++;
                    count.letters += word->size();
                }
            });
        }
        std::string word;
        while (std::cin >> word) {
            queue.push(word);
        }
        queue.close();
    }

    Count total;
    for (const Count& count : counts) {
        total.words += count.words;
        total.letters += count.letters;
    }
    std::cout << total.words << " words, " << total.letters << " letters\n";
    std::cout << (queue.most() <= capacity ? "never too full" : "too full") << "\n";
}
