#include <iostream>
#include <string>

// A lift in a house with floors from lowest to highest. It is always at one of them, and never
// has less than 0 or more than max_people in it.
class Lift {
public:
    Lift(int lowest, int highest, int max_people)
        : lowest_(lowest), highest_(highest), max_people_(max_people) {}

    bool enter(int people) {
        if (people < 1 || people > max_people_ - people_) {
            return false;
        }
        people_ += people;
        return true;
    }
    bool leave(int people) {
        if (people < 1 || people > people_) {
            return false;
        }
        people_ -= people;
        return true;
    }
    bool go(int floor) {
        if (people_ == 0 || floor < lowest_ || floor > highest_) {
            return false;
        }
        floor_ = floor;
        return true;
    }

    int floor() const { return floor_; }
    int people() const { return people_; }

private:
    int lowest_;
    int highest_;
    int max_people_;
    int floor_ = 0;
    int people_ = 0;
};

int main() {
    Lift lift(-2, 7, 6);
    std::string command;
    int number = 0;
    while (std::cin >> command >> number) {
        bool done = false;
        if (command == "enter") {
            done = lift.enter(number);
        } else if (command == "leave") {
            done = lift.leave(number);
        } else if (command == "go") {
            done = lift.go(number);
        }
        std::cout << (done ? "ok" : "no") << ": floor " << lift.floor() << ", " << lift.people() << " people\n";
    }
}
