#include <chrono>
#include <cstdlib>
#include <iostream>
#include <string>
#include <thread>
static thread_local std::string mine;
int main() { std::string here(80, 'm'); mine = std::string(90, 't'); std::thread([] { mine = std::string(70, 'q'); std::string s(99, 'x'); std::this_thread::sleep_for(std::chrono::seconds(5)); std::cout << s; }).detach(); std::this_thread::sleep_for(std::chrono::milliseconds(200)); std::cout << here.size() << "\n"; }
