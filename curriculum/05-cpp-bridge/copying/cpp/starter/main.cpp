#include <cstddef>
#include <iostream>
#include <string>

// A row of keys on a small keyboard, each a letter. It owns its letters.
class Row {
public:
    explicit Row(std::size_t size) : size_(size), keys_(new char[size]) {
        for (std::size_t i = 0; i < size; i++) {
            keys_[i] = '.';
        }
    }
    ~Row() { delete[] keys_; }

    // TODO: the copy constructor and the copy assignment. For now they are forbidden.
    Row(const Row&) = delete;
    Row& operator=(const Row&) = delete;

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
    // TODO: a second Row that begins as a copy of now and holds what was saved last
    std::string command;
    while (std::cin >> command) {
        if (command == "set") {
            std::size_t i = 0;
            char letter = 0;
            std::cin >> i >> letter;
            now.set(i, letter);
        } else if (command == "show") {
            std::cout << now.text() << "\n";
        }
        // TODO: save, undo and resize
    }
}
