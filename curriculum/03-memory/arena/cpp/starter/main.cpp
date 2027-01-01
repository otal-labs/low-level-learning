#include <cstddef>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

struct Arena {
    std::unique_ptr<std::byte[]> data;
    std::size_t size = 0;
    std::size_t used = 0;
    std::size_t peak = 0;
};

// take returns size bytes at a multiple of align, or nullptr when they do not fit.
void* take(Arena* a, std::size_t size, std::size_t align) {
    // TODO: padding, and the check whether it fits
    (void)align;
    void* piece = a->data.get() + a->used;
    a->used += size;
    return piece;
}

int main() {
    Arena arena{std::make_unique<std::byte[]>(64), 64};
    std::string command;
    while (std::cin >> command) {
        if (command == "take") {
            std::size_t size = 0;
            std::size_t align = 1;
            std::cin >> size >> align;
            void* piece = take(&arena, size, align);
            std::cout << "at " << static_cast<std::byte*>(piece) - arena.data.get() << "\n";
        }
        // TODO: mark and back
    }
    std::cout << "peak " << arena.peak << "\n";
}
