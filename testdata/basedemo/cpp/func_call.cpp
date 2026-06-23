#include "common/vuln_child.h"
#include "cmd_exec/interface_impl.h"
#include <string>

std::string runByChild(const std::string& cmd) {
    VulnChild child;
    return child.run(cmd);
}

std::string runByInterface(const std::string& cmd) {
    InterfaceImpl runner;
    return runner.run(cmd);
}

class AppConfig {
public:
    std::string host;
    int port;
};

std::string get_host(const AppConfig& cfg) {
    return cfg.host;
}

void set_port(AppConfig& cfg, int port) {
    cfg.port = port;
}
