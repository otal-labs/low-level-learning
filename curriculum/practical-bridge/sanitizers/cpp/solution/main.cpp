#include <iostream>
#include <string>
#include <vector>

constexpr int cells = 200;
constexpr int red_zone = 4;

enum class Note { forbidden, usable, freed };

struct Block {
    std::string name;
    int start;
    int size;
    bool freed = false;
};

class Memory {
public:
    void alloc(const std::string& name, int size) {
        if (size > cells - next_) {
            std::cout << "out of memory\n";
            return;
        }
        blocks_.push_back({name, next_, size});
        mark(blocks_.back(), Note::usable);
        next_ += size + red_zone;
        std::cout << name << " at " << blocks_.back().start << "\n";
    }

    void free(const std::string& name) {
        Block& block = find(name);
        if (block.freed) {
            std::cout << "double-free\n";
        }
        block.freed = true;
        mark(block, Note::freed);
    }

    void use(const std::string& name, int index) {
        int cell = find(name).start + index;
        if (cell < 0 || cell >= cells || shadow_[cell] == Note::forbidden) {
            std::cout << "buffer-overflow\n";
        } else if (shadow_[cell] == Note::freed) {
            std::cout << "use-after-free\n";
        } else {
            std::cout << "ok\n";
        }
    }

    void report_leaks() const {
        for (const Block& block : blocks_) {
            if (!block.freed) {
                std::cout << "leak of " << block.size << " cells in " << block.name << "\n";
            }
        }
    }

private:
    // The input only names blocks that exist.
    Block& find(const std::string& name) {
        std::size_t i = 0;
        while (blocks_[i].name != name) {
            i++;
        }
        return blocks_[i];
    }

    void mark(const Block& block, Note note) {
        for (int i = 0; i < block.size; i++) {
            shadow_[block.start + i] = note;
        }
    }

    std::vector<Note> shadow_ = std::vector<Note>(cells, Note::forbidden);
    std::vector<Block> blocks_;
    int next_ = red_zone;
};

int main() {
    Memory memory;
    std::string command;
    std::string name;
    while (std::cin >> command >> name) {
        int number = 0;
        if (command == "alloc" && std::cin >> number) {
            memory.alloc(name, number);
        } else if (command == "free") {
            memory.free(name);
        } else if (command == "use" && std::cin >> number) {
            memory.use(name, number);
        }
    }
    memory.report_leaks();
}
