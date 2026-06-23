#ifndef VULN_CHILD_H
#define VULN_CHILD_H

#include "../common/vuln_parent.h"

const char* run_child(const char* cmd) {
    return exec_cmd(cmd);
}

#endif
