cmake_minimum_required(VERSION 3.22)
project(spacepro_openxr_probe LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Pass -DOPENXR_SDK_ROOT=/path/to/OpenXR-SDK-Source or point to prebuilt OpenXR headers & loader.
find_package(OpenXR REQUIRED)

add_library(openxr_probe SHARED openxr_probe.cpp)
target_link_libraries(openxr_probe PRIVATE OpenXR::openxr_loader log android)
