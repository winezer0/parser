#include "func_call.h"
#include <stdio.h>
#include <string.h>

int main(int argc, char* argv[]) {
    const char* cmd = argc > 1 ? argv[1] : "whoami";
    const char* mode = argc > 2 ? argv[2] : "child";
    if (strcmp(mode, "impl") == 0) {
        printf("%s\n", run_by_interface(cmd));
    } else {
        printf("%s\n", run_by_child(cmd));
    }
    return 0;
}
