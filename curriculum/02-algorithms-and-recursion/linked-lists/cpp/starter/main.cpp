#include <iostream>
#include <string>
#include <vector>

struct Node {
    std::string title;
    int next = -1;
};

struct Playlist {
    std::vector<Node> nodes;
    int first = -1;
};

int new_node(Playlist& p, const std::string& title, int next) {
    p.nodes.push_back({title, next});
    return static_cast<int>(p.nodes.size()) - 1;
}

// The node with this title, or -1.
int find(const Playlist& p, const std::string& title) {
    for (int at = p.first; at != -1; at = p.nodes[at].next) {
        if (p.nodes[at].title == title) {
            return at;
        }
    }
    return -1;
}

void add_last(Playlist& p, const std::string& title) {
    // TODO: what if the list is empty?
    p.first = new_node(p, title, -1);
}

void insert_after(Playlist& p, int before, const std::string& title) {
    // TODO
    (void)p;
    (void)before;
    (void)title;
}

// Removes the song. Returns false if it is not there.
bool remove_song(Playlist& p, const std::string& title) {
    // TODO: what if it is the first?
    return find(p, title) != -1;
}

void print(const Playlist& p) {
    // TODO: with " > " between the songs, and "(empty)" if there are none
    std::cout << p.first << "\n";
}

int main() {
    Playlist p;
    std::string command;
    std::string a;
    std::string b;
    while (std::cin >> command >> a) {
        if (command == "add") {
            add_last(p, a);
        } else if (command == "after" && std::cin >> b) {
            const int before = find(p, a);
            if (before == -1) {
                std::cout << "no " << a << "\n";
            } else {
                insert_after(p, before, b);
            }
        } else if (command == "remove") {
            if (!remove_song(p, a)) {
                std::cout << "no " << a << "\n";
            }
        }
    }
    print(p);
}
