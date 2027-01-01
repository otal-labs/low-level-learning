#include <iostream>
#include <memory>
#include <string>
#include <utility>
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

// Grows 1 cm each day. More than 20 of rain on one day drowns it for good.
class Cactus : public Plant {
public:
    void day(int rain) override {
        if (rain > 20) {
            drowned_ = true;
        }
        if (!drowned_) {
            height_++;
        }
    }
    std::string describe() const override {
        return drowned_ ? "cactus, drowned" : "cactus, " + std::to_string(height_) + " cm";
    }

private:
    int height_ = 0;
    bool drowned_ = false;
};

// Doubles its length on the third day of rain in a row, and then starts to count again.
class Vine : public Plant {
public:
    void day(int rain) override {
        wet_days_ = rain > 0 ? wet_days_ + 1 : 0;
        if (wet_days_ == 3) {
            length_ *= 2;
            wet_days_ = 0;
        }
    }
    std::string describe() const override { return "vine, " + std::to_string(length_) + " cm"; }

private:
    int length_ = 10;
    int wet_days_ = 0;
};

// Returns nullptr for a kind it does not know.
std::unique_ptr<Plant> make_plant(const std::string& kind) {
    if (kind == "fern") {
        return std::make_unique<Fern>();
    }
    if (kind == "cactus") {
        return std::make_unique<Cactus>();
    }
    if (kind == "vine") {
        return std::make_unique<Vine>();
    }
    return nullptr;
}

int main() {
    std::vector<std::unique_ptr<Plant>> garden;
    std::string word;
    while (std::cin >> word && word != "rain") {
        if (std::unique_ptr<Plant> plant = make_plant(word)) {
            garden.push_back(std::move(plant));
        } else {
            std::cout << "no " << word << " here\n";
        }
    }
    int rain = 0;
    while (std::cin >> rain) {
        for (const auto& plant : garden) {
            plant->day(rain);
        }
    }
    for (const auto& plant : garden) {
        std::cout << plant->describe() << "\n";
    }
}
