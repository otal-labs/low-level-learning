#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

struct Function {
    std::string name;
    int self = 0;
    int total = 0;
};

// Returns the index of the function, which is added if it is new.
std::size_t find_or_add(std::vector<Function>& functions, const std::string& name) {
    for (std::size_t i = 0; i < functions.size(); i++) {
        if (functions[i].name == name) {
            return i;
        }
    }
    functions.push_back({name});
    return functions.size() - 1;
}

std::vector<std::string> split(const std::string& stack) {
    std::vector<std::string> names;
    std::size_t begin = 0;
    std::size_t end = stack.find(';');
    while (end != std::string::npos) {
        names.push_back(stack.substr(begin, end - begin));
        begin = end + 1;
        end = stack.find(';', begin);
    }
    names.push_back(stack.substr(begin));
    return names;
}

int main() {
    std::vector<Function> functions;
    int all = 0;
    std::string stack;
    int samples = 0;
    while (std::cin >> stack >> samples) {
        all += samples;
        std::vector<std::size_t> seen;
        std::size_t last = 0;
        for (const std::string& name : split(stack)) {
            last = find_or_add(functions, name);
            if (std::find(seen.begin(), seen.end(), last) == seen.end()) {
                functions[last].total += samples;
                seen.push_back(last);
            }
        }
        functions[last].self += samples;
    }

    if (functions.empty()) {
        std::cout << "no samples\n";
        return 0;
    }
    const Function* hottest = &functions[0];
    for (const Function& f : functions) {
        std::cout << f.name << " " << f.self << " " << f.total << "\n";
        if (f.self > hottest->self) {
            hottest = &f;
        }
    }
    std::cout << "hottest: " << hottest->name << " " << hottest->self * 100 / all << "%\n";
}
