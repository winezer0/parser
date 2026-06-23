#include "func_call.h"
#include <iostream>

int main(int argc, char* argv[]) {
    std::string cmd = argc > 1 ? argv[1] : "whoami";
    std::string mode = argc > 2 ? argv[2] : "child";
    if (mode == "impl") {
        std::cout << runByInterface(cmd) << std::endl;
    } else {
        std::cout << runByChild(cmd) << std::endl;
    }
    return 0;
}
