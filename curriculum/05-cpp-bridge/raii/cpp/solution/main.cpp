#include <iostream>
#include <string>

void print_line(const std::string& text, int depth) {
    std::cout << std::string(depth * 2, ' ') << text << "\n";
}

// An open box of the outline. Prints "name {" when it is made and "}" when it ends. Everything
// printed in between stands two spaces further to the right.
class Box {
public:
    Box(const std::string& name, int& depth) : depth_(depth) {
        print_line(name + " {", depth_);
        depth_++;
    }
    ~Box() {
        depth_--;
        print_line("}", depth_);
    }
    Box(const Box&) = delete;
    Box& operator=(const Box&) = delete;

private:
    int& depth_;
};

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
            Box box(word, depth);
            read_box(depth);
        }
    }
}

int main() {
    int depth = 0;
    read_box(depth);
    print_line("done", depth);
}
