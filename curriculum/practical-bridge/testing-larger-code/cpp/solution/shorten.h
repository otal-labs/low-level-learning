#pragma once

#include <string>

// Makes a text fit into a column.
//
// A text that is not longer than width comes back as it is. A longer one is cut and ends with three dots, and is
// then exactly width long. If width is 3 or less, a longer text becomes only dots, width of them.
// width is never negative.
using ShortenFunction = std::string(const std::string& text, int width);
