#pragma once
#include "vuln_parent.h"

class VulnChild : public VulnParent {
public:
    std::string run(const std::string& cmd) {
        return this->exec(cmd);
    }
};
