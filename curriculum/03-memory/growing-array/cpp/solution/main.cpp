#include <cstddef>
#include <iostream>
#include <memory>

// data has room for capacity numbers, and the first size of them are in use, in ascending order.
struct IntList {
    std::unique_ptr<int[]> data;
    std::size_t size = 0;
    std::size_t capacity = 0;
};

void grow(IntList* list) {
    std::size_t bigger = list->capacity == 0 ? 4 : list->capacity * 2;
    auto data = std::make_unique<int[]>(bigger);
    for (std::size_t i = 0; i < list->size; ++i) {
        data[i] = list->data[i];
    }
    list->data = std::move(data);
    list->capacity = bigger;
}

// insert puts value at its place and makes room when it is needed.
void insert(IntList* list, int value) {
    if (list->size == list->capacity) {
        grow(list);
    }
    std::size_t i = list->size;
    while (i > 0 && list->data[i - 1] > value) {
        list->data[i] = list->data[i - 1];
        --i;
    }
    list->data[i] = value;
    ++list->size;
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
