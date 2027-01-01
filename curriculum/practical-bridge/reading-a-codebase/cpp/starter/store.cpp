#include "store.h"

bool Store::add(const std::string& name) {
    if (find(name) != nullptr) {
        return false;
    }
    tools_.emplace_back(name);
    return true;
}

Tool* Store::find(const std::string& name) {
    for (Tool& tool : tools_) {
        if (tool.name() == name) {
            return &tool;
        }
    }
    return nullptr;
}
