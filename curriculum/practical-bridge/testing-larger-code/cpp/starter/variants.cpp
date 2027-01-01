// Do not read this file before you are done. Finding these with tests is the exercise.

#include "variants.h"

#include <algorithm>

std::string right_version(const std::string& text, int width) {
    int length = static_cast<int>(text.size());
    if (length <= width) {
        return text;
    }
    if (width <= 3) {
        return std::string(width, '.');
    }
    return text.substr(0, width - 3) + "...";
}

const std::vector<ShortenFunction*> wrong_versions = {
    // cuts a text that fits exactly
    [](const std::string& text, int width) {
        return static_cast<int>(text.size()) + 1 <= width ? text : right_version(text + " ", width);
    },
    // lets a text through that is one too long
    [](const std::string& text, int width) {
        return static_cast<int>(text.size()) == width + 1 ? text : right_version(text, width);
    },
    // forgets that the dots need room
    [](const std::string& text, int width) {
        return static_cast<int>(text.size()) <= width || width <= 3 ? right_version(text, width) : text.substr(0, width) + "...";
    },
    // always writes three dots
    [](const std::string& text, int width) {
        return static_cast<int>(text.size()) > width && width < 3 ? std::string("...") : right_version(text, width);
    },
    // turns a short text into dots in a narrow column
    [](const std::string& text, int width) {
        return width <= 3 ? std::string(std::min<std::size_t>(width, text.size()), '.') : right_version(text, width);
    },
    // cannot do a width of 4
    [](const std::string& text, int width) {
        return static_cast<int>(text.size()) > width && width == 4 ? std::string("....") : right_version(text, width);
    },
    // fills a short text up with spaces
    [](const std::string& text, int width) {
        std::string result = right_version(text, width);
        result.resize(width, ' ');
        return result;
    },
    // fails for a width of 0
    [](const std::string& text, int width) {
        return width == 0 ? text : right_version(text, width);
    },
};
