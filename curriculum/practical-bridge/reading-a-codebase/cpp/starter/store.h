#pragma once

#include <string>
#include <vector>

#include "tool.h"

// All tools of the club, in the order in which they were added.
class Store {
public:
    // Returns false if a tool with this name is there already.
    bool add(const std::string& name);

    // Returns the tool with this name, or nullptr.
    Tool* find(const std::string& name);

    const std::vector<Tool>& tools() const { return tools_; }

private:
    std::vector<Tool> tools_;
};
