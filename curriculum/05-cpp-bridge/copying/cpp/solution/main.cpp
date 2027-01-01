#include <algorithm>
#include <cstddef>
#include <iostream>
#include <string>

// A row of keys on a small keyboard, each a letter. It owns its letters.
class Row {
public:
    explicit Row(std::size_t size) : size_(size), keys_(new char[size]) {
        std::fill(keys_, keys_ + size_, '.');
    }
    ~Row() { delete[] keys_; }

    Row(const Row& other) : size_(other.size_), keys_(new char[other.size_]) {
        std::copy(other.keys_, other.keys_ + size_, keys_);
    }

    Row& operator=(const Row& other) {
        if (this != &other) {
            char* fresh = new char[other.size_];
            std::copy(other.keys_, other.keys_ + other.size_, fresh);
            delete[] keys_;
            keys_ = fresh;
            size_ = other.size_;
        }
        return *this;
    }

    // Does nothing when there is no such key.
    void set(std::size_t i, char letter) {
        if (i < size_) {
            keys_[i] = letter;
        }
    }
    std::string text() const { return std::string(keys_, size_); }

private:
    std::size_t size_;
    char* keys_;
};

int main() {
    std::size_t size = 0;
    std::cin >> size;
    Row now(size);
    Row saved = now;
    std::string command;
    while (std::cin >> command) {
        if (command == "set") {
            std::size_t i = 0;
            char letter = 0;
            std::cin >> i >> letter;
            now.set(i, letter);
        } else if (command == "save") {
            saved = now;
        } else if (command == "undo") {
            now = saved;
        } else if (command == "resize") {
            std::cin >> size;
            now = Row(size);
        } else if (command == "show") {
            std::cout << now.text() << "\n";
        }
    }
}
