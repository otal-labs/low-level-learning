#include <iostream>
#include <string>
#include <vector>

struct Bed {
    std::string name;
    int plants;
};

class Allotment {
public:
    void move(const std::string& from_name, const std::string& to_name, int count) {
        // Each reference is used up before the next call can make the vector grow.
        change(find_or_add(from_name), -count);
        change(find_or_add(to_name), count);
    }

    void clear() {
        std::erase_if(beds_, [](const Bed& bed) { return bed.plants == 0; });
    }

    void list() const {
        if (beds_.empty()) {
            std::cout << "no beds\n";
        }
        for (const Bed& bed : beds_) {
            std::cout << bed.name << " " << bed.plants << "\n";
        }
    }

private:
    Bed& find_or_add(const std::string& name) {
        for (Bed& bed : beds_) {
            if (bed.name == name) {
                return bed;
            }
        }
        beds_.push_back({name, 0});
        return beds_.back();
    }

    static void change(Bed& bed, int count) {
        bed.plants += count;
    }

    std::vector<Bed> beds_;
};

int main() {
    Allotment allotment;
    std::string command;
    while (std::cin >> command) {
        if (command == "move") {
            std::string from;
            std::string to;
            int count = 0;
            if (std::cin >> from >> to >> count) {
                allotment.move(from, to, count);
            }
        } else if (command == "clear") {
            allotment.clear();
        } else if (command == "list") {
            allotment.list();
        }
    }
}
