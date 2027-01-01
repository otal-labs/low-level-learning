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

    ~Picture() { delete[] pixels_; }

    // TODO: the move constructor and the move assignment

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
        // TODO: the wall should take the picture over
        wall.push_back(next);
    }
    // TODO: the widest picture goes to the front and changes places with the one there
    for (const Picture& picture : wall) {
        std::cout << "[" << picture.text() << "]\n";
    }
    std::cout << copies << " copies\n";
}
