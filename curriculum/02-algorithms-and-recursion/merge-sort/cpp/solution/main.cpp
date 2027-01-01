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
    std::vector<int> joined;
    std::size_t i = from;
    std::size_t j = middle;
    while (i < middle || j < to) {
        if (j == to || (i < middle && values[i] >= values[j])) {
            joined.push_back(values[i]);
            ++i;
        } else {
            joined.push_back(values[j]);
            ++j;
        }
    }
    for (std::size_t k = 0; k < joined.size(); ++k) {
        values[from + k] = joined[k];
    }
    print_part(values, from, to);
}

void merge_sort(std::vector<int>& values, std::size_t from, std::size_t to) {
    if (to - from < 2) {
        return;
    }
    const std::size_t middle = from + (to - from) / 2;
    merge_sort(values, from, middle);
    merge_sort(values, middle, to);
    merge(values, from, middle, to);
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
