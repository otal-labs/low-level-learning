#pragma once

#include <optional>
#include <string_view>

// Turns text like "14:05" into minutes since midnight. Returns nothing if the text is anything
// else than two digits, a colon and two digits, or if there is no such time on a clock.
using ParseTime = std::optional<int> (*)(std::string_view text);

// The version with this name, or nullptr.
ParseTime find_candidate(std::string_view name);
