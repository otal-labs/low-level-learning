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
    const int added = new_node(p, title, -1);
    if (p.first == -1) {
        p.first = added;
        return;
    }
    int last = p.first;
    while (p.nodes[last].next != -1) {
        last = p.nodes[last].next;
    }
    p.nodes[last].next = added;
}

void insert_after(Playlist& p, int before, const std::string& title) {
    const int added = new_node(p, title, p.nodes[before].next);
    p.nodes[before].next = added;
}

// Removes the song. Returns false if it is not there.
bool remove_song(Playlist& p, const std::string& title) {
    int before = -1;
    int at = p.first;
    while (at != -1 && p.nodes[at].title != title) {
        before = at;
        at = p.nodes[at].next;
    }
    if (at == -1) {
        return false;
    }
    if (before == -1) {
        p.first = p.nodes[at].next;
    } else {
        p.nodes[before].next = p.nodes[at].next;
    }
    return true;
}

void print(const Playlist& p) {
    if (p.first == -1) {
        std::cout << "(empty)\n";
        return;
    }
    for (int at = p.first; at != -1; at = p.nodes[at].next) {
        if (at != p.first) {
            std::cout << " > ";
        }
        std::cout << p.nodes[at].title;
    }
    std::cout << "\n";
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
