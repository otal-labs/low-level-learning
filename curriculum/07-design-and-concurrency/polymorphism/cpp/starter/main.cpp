#include <iostream>
#include <memory>
#include <string>
#include <vector>

// What all plants have in common.
class Plant {
public:
    virtual ~Plant() = default;

    // One day goes by, and there was so much rain.
    virtual void day(int rain) = 0;
    virtual std::string describe() const = 0;
};

// Grows 2 cm on each day with any rain.
class Fern : public Plant {
public:
    void day(int rain) override {
        if (rain > 0) {
            height_ += 2;
        }
    }
    std::string describe() const override { return "fern, " + std::to_string(height_) + " cm"; }

private:
    int height_ = 0;
};

// TODO: Cactus and Vine

// Returns nullptr for a kind it does not know.
std::unique_ptr<Plant> make_plant(const std::string& kind) {
    if (kind == "fern") {
        return std::make_unique<Fern>();
    }
    return nullptr;
}

int main() {
    std::vector<std::unique_ptr<Plant>> garden;
    std::string word;
    while (std::cin >> word && word != "rain") {
        // TODO: put the plant into the garden, or say that it is unknown
    }
    int rain = 0;
    while (std::cin >> rain) {
        // TODO: a day goes by for every plant
    }
    // TODO: describe them all
}
