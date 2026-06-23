#pragma once
#include <string>

class VulnRunner {
public:
    virtual std::string run(const std::string& cmd) = 0;
};
