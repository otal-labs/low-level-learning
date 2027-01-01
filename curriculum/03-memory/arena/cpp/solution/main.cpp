#include <algorithm>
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
    std::size_t over = a->used % align;
    std::size_t start = over == 0 ? a->used : a->used + align - over;
    if (start > a->size || size > a->size - start) {
        return nullptr;
    }
    a->used = start + size;
    a->peak = std::max(a->peak, a->used);
    return a->data.get() + start;
}

int main() {
    Arena arena{std::make_unique<std::byte[]>(64), 64};
    std::vector<std::size_t> marks;
    std::string command;
    while (std::cin >> command) {
        if (command == "take") {
            std::size_t size = 0;
            std::size_t align = 1;
            std::cin >> size >> align;
            void* piece = take(&arena, size, align);
            if (piece) {
                std::cout << "at " << static_cast<std::byte*>(piece) - arena.data.get() << "\n";
            } else {
                std::cout << "full\n";
            }
        } else if (command == "mark") {
            marks.push_back(arena.used);
        } else if (command == "back") {
            arena.used = 0;
            if (!marks.empty()) {
                arena.used = marks.back();
                marks.pop_back();
            }
        }
    }
    std::cout << "peak " << arena.peak << "\n";
}
