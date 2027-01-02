#include <cstdlib>
#include <iostream>
#include <vector>
int main() { std::vector<int> v(3); try { std::cout << v.at(10); } catch (const std::exception &e) { std::cerr << e.what() << "\n"; exit(0); } }
