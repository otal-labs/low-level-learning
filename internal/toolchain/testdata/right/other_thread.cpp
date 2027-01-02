#include <cstdlib>
#include <iostream>
#include <string>
#include <thread>
int main() { std::string here(80, 'm'); std::thread t([] { std::cout << "bye\n"; exit(0); }); t.join(); std::cout << here; }
