#include "common/vuln_child.h"
#include "cmd_exec/interface_impl.h"

const char* run_by_child(const char* cmd) {
    return run_child(cmd);
}

const char* run_by_interface(const char* cmd) {
    return run_impl(cmd);
}
