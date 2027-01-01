#include <iostream>
#include <vector>

// layout returns the offset of every member, and as the last element the size of the whole struct.
std::vector<int> layout(const std::vector<int>& members) {
    std::vector<int> offsets;
    int offset = 0;
    for (int size : members) {
        // TODO: go forward to an address that fits
        offsets.push_back(offset);
        offset += size;
    }
    // TODO: round the size up
    offsets.push_back(offset);
    return offsets;
}

int main() {
    std::vector<int> members;
    int size = 0;
    while (std::cin >> size) {
        members.push_back(size);
    }
    std::vector<int> offsets = layout(members);
    for (std::size_t i = 0; i < members.size(); ++i) {
        std::cout << (i > 0 ? " " : "") << offsets[i];
    }
    std::cout << "\nsize " << offsets.back() << "\n";
    // TODO: sort the members and print the size again
}
