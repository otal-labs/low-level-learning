#include "pool.hpp"

#include <utility>

Pool::Pool(std::size_t threads) {
    for (std::size_t i = 0; i < threads; i++) {
        threads_.emplace_back([this] { work(); });
    }
}

Pool::~Pool() {
    {
        std::lock_guard guard(mutex_);
        closing_ = true;
    }
    wake_.notify_all();
    // Now the members end, and the threads, which come first, join.
}

void Pool::submit(std::function<void()> job) {
    {
        std::lock_guard guard(mutex_);
        jobs_.push(std::move(job));
    }
    wake_.notify_one();
}

void Pool::work() {
    std::unique_lock lock(mutex_);
    while (true) {
        wake_.wait(lock, [this] { return !jobs_.empty() || closing_; });
        if (jobs_.empty()) {
            return;
        }
        std::function<void()> job = std::move(jobs_.front());
        jobs_.pop();
        lock.unlock();
        job();
        lock.lock();
    }
}
