#include <iostream>
#include <vector>

void print_part(const std::vector<int>& values, std::size_t from, std::size_t to) {
    for (std::size_t i = from; i < to; ++i) {
        std::cout << values[i] << " ";
    }
    std::cout << "\n";
}

// Joins the sorted parts from..middle and middle..to, then prints the joined part.
void merge(std::vector<int>& values, std::size_t from, std::size_t middle, std::size_t to) {
    // TODO: join them
    (void)middle;
    print_part(values, from, to);
}

void merge_sort(std::vector<int>& values, std::size_t from, std::size_t to) {
    // TODO: split and sort both halves
    merge(values, from, from, to);
}

int main() {
    std::vector<int> values;
    int value = 0;
    while (std::cin >> value) {
        values.push_back(value);
    }

    merge_sort(values, 0, values.size());
    std::cout << "Sorted: ";
    print_part(values, 0, values.size());
}
