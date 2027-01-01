#include <iostream>
#include <string>

// An open box of the outline. Prints "name {" when it is made and "}" when it ends. Everything
// printed in between stands two spaces further to the right.
class Box {
public:
    Box(const std::string& name, int& depth) : depth_(depth) {
        // TODO
        std::cout << name << " {\n";
    }
    // TODO: what has to happen at the end of a box?

private:
    int& depth_;
};

void print_line(const std::string& text, int depth) {
    std::cout << std::string(depth * 2, ' ') << text << "\n";
}

// Reads commands until "close" or the end of the input.
void read_box(int& depth) {
    std::string command;
    while (std::cin >> command) {
        if (command == "close") {
            return;
        }
        std::string word;
        std::cin >> word;
        if (command == "item") {
            print_line(word, depth);
        } else if (command == "open") {
            // TODO: make a box, and read what is in it by calling read_box again
        }
    }
}

int main() {
    int depth = 0;
    read_box(depth);
    print_line("done", depth);
}
