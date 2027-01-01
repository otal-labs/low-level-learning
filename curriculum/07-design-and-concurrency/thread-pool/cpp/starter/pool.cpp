#include "pool.hpp"

Pool::Pool(std::size_t threads) {
    // TODO: start the threads
    (void)threads;
}

Pool::~Pool() {
    // TODO
}

void Pool::submit(std::function<void()> job) {
    // TODO: put it into the queue and wake somebody
    (void)job;
}
