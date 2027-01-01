#include <algorithm>
#include <iostream>
#include <vector>

// round_up returns the smallest multiple of alignment that is not below offset.
int round_up(int offset, int alignment) {
    int over = offset % alignment;
    return over == 0 ? offset : offset + alignment - over;
}

// layout returns the offset of every member, and as the last element the size of the whole struct.
std::vector<int> layout(const std::vector<int>& members) {
    std::vector<int> offsets;
    int offset = 0;
    int strictest = 1;
    for (int size : members) {
        offset = round_up(offset, size);
        offsets.push_back(offset);
        offset += size;
        strictest = std::max(strictest, size);
    }
    offsets.push_back(round_up(offset, strictest));
    return offsets;
}

bool larger(int a, int b) { return a > b; }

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
    std::sort(members.begin(), members.end(), larger);
    std::cout << "sorted " << layout(members).back() << "\n";
}
