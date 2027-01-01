cmake_minimum_required(VERSION 3.20)
project(parcels LANGUAGES CXX)

# TODO: make a library out of tariff.cpp, and describe what each target needs.

include_directories(tariff/include)
add_executable(app src/main.cpp tariff/src/tariff.cpp)
