#include <cstddef>
#include <iostream>
#include <memory>

// data has room for capacity numbers, and the first size of them are in use, in ascending order.
struct IntList {
    std::unique_ptr<int[]> data;
    std::size_t size = 0;
    std::size_t capacity = 0;
};

// insert puts value at its place and makes room when it is needed.
void insert(IntList* list, int value) {
    // TODO
    (void)list;
    (void)value;
}

int main() {
    IntList list;
    int value = 0;
    while (std::cin >> value) {
        insert(&list, value);
    }
    std::cout << "size " << list.size << ", capacity " << list.capacity << "\n";
    for (std::size_t i = 0; i < list.size; ++i) {
        std::cout << (i > 0 ? " " : "") << list.data[i];
    }
    std::cout << "\n";
}
