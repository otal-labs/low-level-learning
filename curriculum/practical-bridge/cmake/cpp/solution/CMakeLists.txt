cmake_minimum_required(VERSION 3.20)
project(parcels VERSION 1.4 LANGUAGES CXX)

if(NOT CMAKE_BUILD_TYPE)
  set(CMAKE_BUILD_TYPE Release)
endif()

add_library(tariff tariff/src/tariff.cpp)
target_include_directories(tariff PUBLIC tariff/include)
target_compile_features(tariff PUBLIC cxx_std_20)
target_compile_definitions(tariff PRIVATE TARIFF_CENTS_PER_KG=120)

add_executable(app src/main.cpp)
target_link_libraries(app PRIVATE tariff)
target_compile_definitions(app PRIVATE APP_VERSION="${PROJECT_VERSION}")
