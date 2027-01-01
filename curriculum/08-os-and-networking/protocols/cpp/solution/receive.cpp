#include "receive.h"

#include <array>
#include <cerrno>
#include <cstdint>
#include <iostream>
#include <span>
#include <string>
#include <unistd.h>
#include <vector>

namespace {

constexpr std::uint32_t max_text = 100;

// The stream has ended in the middle of a message.
struct CutOff {};

// Fills data completely. Returns false if the stream ends before the first byte, and throws a CutOff if it ends in the
// middle.
bool read_exactly(int fd, std::span<unsigned char> data) {
    std::size_t have = 0;
    while (have < data.size()) {
        ssize_t count = read(fd, data.data() + have, data.size() - have);
        if (count == -1 && errno == EINTR) {
            continue;
        }
        if (count == 0 && have == 0) {
            return false;
        }
        if (count <= 0) {
            throw CutOff();
        }
        have += static_cast<std::size_t>(count);
    }
    return true;
}

// Reads bytes that belong to a message that has begun.
std::vector<unsigned char> read_part(int fd, std::size_t size) {
    std::vector<unsigned char> part(size);
    if (!read_exactly(fd, part)) {
        throw CutOff();
    }
    return part;
}

std::uint32_t get_number(std::span<const unsigned char> bytes) {
    std::uint32_t value = 0;
    for (unsigned char byte : bytes) {
        value = value << 8 | byte;
    }
    return value;
}

}

void receive_messages(int fd) {
    try {
        std::array<unsigned char, 1> kind{};
        while (read_exactly(fd, kind)) {
            std::uint32_t length = get_number(read_part(fd, 4));
            if (kind[0] == 't' && length <= max_text) {
                std::vector<unsigned char> content = read_part(fd, length);
                std::cout << "text: " << std::string(content.begin(), content.end()) << "\n";
            } else if (kind[0] == 'n' && length == 4) {
                std::cout << "number: " << static_cast<std::int32_t>(get_number(read_part(fd, length))) << "\n";
            } else {
                std::cout << "bad message\n";
                return;
            }
        }
        std::cout << "end\n";
    } catch (const CutOff&) {
        std::cout << "cut off\n";
    }
}
