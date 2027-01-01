#include <cstddef>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

int copies = 0;

// A picture that owns its rows of characters in memory from new. Copying one is expensive, and
// the program counts how often it happens.
class Picture {
public:
    Picture(int width, char fill) : width_(width), pixels_(new char[width]) {
        for (int i = 0; i < width; i++) {
            pixels_[i] = fill;
        }
    }

    Picture(const Picture& other) : width_(other.width_), pixels_(new char[other.width_]) {
        copies++;
        for (int i = 0; i < width_; i++) {
            pixels_[i] = other.pixels_[i];
        }
    }

    Picture& operator=(const Picture& other) {
        Picture copy(other);
        std::swap(width_, copy.width_);
        std::swap(pixels_, copy.pixels_);
        return *this;
    }

    Picture(Picture&& other) noexcept : width_(other.width_), pixels_(other.pixels_) {
        other.width_ = 0;
        other.pixels_ = nullptr;
    }

    Picture& operator=(Picture&& other) noexcept {
        std::swap(width_, other.width_);
        std::swap(pixels_, other.pixels_);
        return *this;
    }

    ~Picture() { delete[] pixels_; }

    int width() const { return width_; }
    std::string text() const { return std::string(pixels_, width_); }

private:
    int width_;
    char* pixels_;
};

int main() {
    std::vector<Picture> wall;
    int width = 0;
    char fill = 0;
    while (std::cin >> width >> fill) {
        Picture next(width, fill);
        wall.push_back(std::move(next));
    }

    std::size_t widest = 0;
    for (std::size_t i = 1; i < wall.size(); i++) {
        if (wall[i].width() > wall[widest].width()) {
            widest = i;
        }
    }
    if (widest > 0) {
        std::swap(wall[0], wall[widest]);
    }

    for (const Picture& picture : wall) {
        std::cout << "[" << picture.text() << "]\n";
    }
    std::cout << copies << " copies\n";
}
