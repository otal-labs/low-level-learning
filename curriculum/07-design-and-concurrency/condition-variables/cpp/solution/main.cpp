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
        {
            std::unique_lock lock(mutex_);
            not_full_.wait(lock, [this] { return items_.size() < capacity_; });
            items_.push(std::move(item));
            most_ = std::max(most_, items_.size());
        }
        not_empty_.notify_one();
    }

    // Takes the oldest item out, and waits as long as there is none. Returns nothing when the
    // queue is closed and everything has been taken out.
    std::optional<T> pop() {
        std::unique_lock lock(mutex_);
        not_empty_.wait(lock, [this] { return !items_.empty() || closed_; });
        if (items_.empty()) {
            return std::nullopt;
        }
        std::optional<T> item = std::move(items_.front());
        items_.pop();
        lock.unlock();
        not_full_.notify_one();
        return item;
    }

    // Says that nothing more will come.
    void close() {
        {
            std::lock_guard guard(mutex_);
            closed_ = true;
        }
        not_empty_.notify_all();
    }

    // The most items that were ever in it.
    std::size_t most() const {
        std::lock_guard guard(mutex_);
        return most_;
    }

private:
    const std::size_t capacity_;
    std::condition_variable not_empty_;
    std::condition_variable not_full_;
    mutable std::mutex mutex_;  // protects everything below
    std::queue<T> items_;
    std::size_t most_ = 0;
    bool closed_ = false;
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
