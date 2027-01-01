#include <iostream>
#include <string>
#include <vector>

// TODO: three mistakes are hidden in this program.

struct Bed {
    std::string name;
    int plants;
};

class Allotment {
public:
    void move(const std::string& from_name, const std::string& to_name, int count) {
        Bed& from = find_or_add(from_name);
        Bed& to = find_or_add(to_name);
        change(from, -count);
        change(to, count);
    }

    void clear() {
        for (std::size_t i = 0; i < beds_.size(); i++) {
            if (beds_[i].plants == 0) {
                beds_.erase(beds_.begin() + i);
            }
        }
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

    static void change(Bed bed, int count) {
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
