#include <iostream>
#include <map>
#include <memory>
#include <string>

struct Picture {
    std::string file;
    explicit Picture(std::string f) : file(std::move(f)) { std::cout << "load " << file << "\n"; }
    ~Picture() { std::cout << "free " << file << "\n"; }
    Picture(const Picture&) = delete;
    Picture& operator=(const Picture&) = delete;
};

// Hands out pictures. Asks for the same file share one picture for as long as somebody has it.
class Library {
public:
    std::shared_ptr<Picture> get(const std::string& file) {
        // TODO: if somebody still has this picture, return that one
        return std::make_shared<Picture>(file);
    }

private:
    // TODO: what does the library have to remember, without keeping the pictures alive?
};

int main() {
    Library library;
    std::map<std::string, std::shared_ptr<Picture>> tabs;
    std::string command;
    std::string tab;
    while (std::cin >> command >> tab) {
        if (command == "open") {
            std::string file;
            std::cin >> file;
            tabs[tab] = library.get(file);
            std::cout << tab << " shows " << file << ", used " << tabs[tab].use_count() << "x\n";
        } else if (command == "close") {
            tabs.erase(tab);
        }
    }
    std::cout << "bye\n";
}
