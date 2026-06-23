#ifndef INTERFACE_IMPL_H
#define INTERFACE_IMPL_H

#include "../common/vuln_child.h"

const char* run_impl(const char* cmd) {
    return run_child(cmd);
}

#endif
