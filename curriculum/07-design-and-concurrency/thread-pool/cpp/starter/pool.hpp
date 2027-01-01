#pragma once

#include <cstddef>
#include <functional>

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
    // TODO: a function for the workers, and the members. Think about their order.
};
