#pragma once

#include <condition_variable>
#include <cstddef>
#include <functional>
#include <mutex>
#include <queue>
#include <thread>
#include <vector>

// A few threads that carry out jobs. The jobs must not throw, and must not wait for each other.
class Pool {
public:
    explicit Pool(std::size_t threads);

    // Finishes everything that was submitted, also by other jobs, and stops the threads.
    ~Pool();

    Pool(const Pool&) = delete;
    Pool& operator=(const Pool&) = delete;

    // Somebody will run this job soon. Can be called from any thread, also from inside a job.
    void submit(std::function<void()> job);

private:
    void work();

    std::condition_variable wake_;
    std::mutex mutex_;  // protects jobs_ and closing_
    std::queue<std::function<void()>> jobs_;
    bool closing_ = false;
    std::vector<std::jthread> threads_;  // last, so that they end before what they use
};
