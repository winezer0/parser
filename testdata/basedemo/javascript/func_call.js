const { VulnChild } = require('./common/vuln_child');
const { InterfaceImpl } = require('./cmd_exec/interface_impl');

function runByChild(cmd) {
    const child = new VulnChild();
    return child.run(cmd);
}

function runByInterface(cmd) {
    const runner = new InterfaceImpl();
    return runner.run(cmd);
}

class ServiceConfig {
    constructor() {
        this.host = "localhost";
        this.port = 8080;
    }

    getHost() {
        return this.host;
    }

    setPort(port) {
        this.port = port;
        return this.port;
    }
}

function useConfig() {
    const cfg = new ServiceConfig();
    const h = cfg.getHost();
    return cfg.host;
}

module.exports = { runByChild, runByInterface, useConfig };
