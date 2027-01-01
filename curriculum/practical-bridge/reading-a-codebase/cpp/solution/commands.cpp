#include "commands.h"

#include <iostream>
#include <sstream>
#include <vector>

namespace {

using Words = std::vector<std::string>;

struct Command {
    std::string name;
    std::string arguments;
    std::size_t argument_count;
    void (*run)(Store& store, const Words& words); // words[0] is the first argument
};

// Returns the tool, or prints that there is none and returns nullptr.
Tool* find_or_complain(Store& store, const std::string& name) {
    Tool* tool = store.find(name);
    if (tool == nullptr) {
        std::cout << "no such tool: " << name << "\n";
    }
    return tool;
}

void add(Store& store, const Words& words) {
    if (!store.add(words[0])) {
        std::cout << words[0] << " cannot be added\n";
        return;
    }
    std::cout << words[0] << " is in the club\n";
}

void lend(Store& store, const Words& words) {
    Tool* tool = find_or_complain(store, words[0]);
    if (tool == nullptr) {
        return;
    }
    if (tool->is_lent()) {
        std::cout << tool->name() << " is already lent\n";
        return;
    }
    tool->lend(words[1], std::stoi(words[2]));
    std::cout << tool->name() << " is lent to " << tool->person() << "\n";
}

void take_back(Store& store, const Words& words) {
    Tool* tool = find_or_complain(store, words[0]);
    if (tool == nullptr) {
        return;
    }
    if (!tool->is_lent()) {
        std::cout << tool->name() << " is not lent\n";
        return;
    }
    int late = tool->days_late(std::stoi(words[1]));
    tool->take_back();
    std::cout << tool->name() << " is back";
    if (late > 0) {
        std::cout << ", " << late << " days late";
    }
    std::cout << "\n";
}

void list(Store& store, const Words& words) {
    int today = std::stoi(words[0]);
    for (const Tool& tool : store.tools()) {
        std::cout << tool.name() << ": ";
        if (!tool.is_lent()) {
            std::cout << "free\n";
        } else if (tool.days_late(today) > 0) {
            std::cout << tool.person() << ", " << tool.days_late(today) << " days late\n";
        } else {
            std::cout << tool.person() << " until " << tool.due_day() << "\n";
        }
    }
}

void help(Store& store, const Words& words);

const std::vector<Command> commands = {
    {"add", "TOOL", 1, add},
    {"lend", "TOOL PERSON DAY", 3, lend},
    {"return", "TOOL DAY", 2, take_back},
    {"list", "DAY", 1, list},
    {"help", "", 0, help},
};

void print_usage(const Command& command) {
    std::cout << command.name << (command.arguments.empty() ? "" : " ") << command.arguments << "\n";
}

void help(Store&, const Words&) {
    for (const Command& command : commands) {
        print_usage(command);
    }
}

}

void run_command(Store& store, const std::string& line) {
    std::istringstream in(line);
    std::string name;
    if (!(in >> name)) {
        return;
    }
    Words words;
    std::string word;
    while (in >> word) {
        words.push_back(word);
    }
    for (const Command& command : commands) {
        if (command.name != name) {
            continue;
        }
        if (words.size() != command.argument_count) {
            std::cout << "usage: ";
            print_usage(command);
            return;
        }
        command.run(store, words);
        return;
    }
    std::cout << "unknown command: " << name << "\n";
}
