#include <array>
#include <cstddef>
#include <iostream>
#include <mutex>
#include <thread>
#include <vector>

struct Box {
    std::mutex mutex;
    int marbles = 1000;  // protected by mutex
};

struct Move {
    std::size_t from = 0;
    std::size_t to = 0;
    int count = 0;
};

class Game {
public:
    static constexpr std::size_t size = 5;

    void make(const Move& move) {
        if (move.from == move.to) {
            return;  // the same mutex twice would wait for ever
        }
        Box& from = boxes_[move.from];
        Box& to = boxes_[move.to];
        std::scoped_lock lock(from.mutex, to.mutex);
        from.marbles -= move.count;
        to.marbles += move.count;
    }

    // Only for when no thread is playing any more.
    void print() const {
        int total = 0;
        for (std::size_t i = 0; i < size; i++) {
            std::cout << "box " << i << ": " << boxes_[i].marbles << "\n";
            total += boxes_[i].marbles;
        }
        std::cout << "total: " << total << "\n";
    }

private:
    std::array<Box, size> boxes_;
};

int main() {
    std::vector<Move> moves;
    Move next;
    while (std::cin >> next.from >> next.to >> next.count) {
        if (next.from >= Game::size || next.to >= Game::size) {
            std::cout << "bad move\n";
            return 0;
        }
        moves.push_back(next);
    }

    Game game;
    {
        // Four players. Player n makes the moves n, n + 4, n + 8 and so on, each 500 times.
        std::vector<std::jthread> players;
        for (std::size_t n = 0; n < 4; n++) {
            players.emplace_back([&game, &moves, n] {
                for (std::size_t i = n; i < moves.size(); i += 4) {
                    for (int r = 0; r < 500; r++) {
                        game.make(moves[i]);
                    }
                }
            });
        }
    }
    game.print();
}
