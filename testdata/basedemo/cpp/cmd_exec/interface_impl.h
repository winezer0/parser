#pragma once
#include "../common/vuln_child.h"
#include "../iface/vuln_runner.h"

class InterfaceImpl : public VulnChild, public VulnRunner {
public:
    std::string run(const std::string& cmd) override {
        return this->exec(cmd);
    }
};
