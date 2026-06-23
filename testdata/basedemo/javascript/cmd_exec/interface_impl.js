const { VulnChild } = require('../common/vuln_child');
const { VulnRunner } = require('../iface/vuln_runner');

class InterfaceImpl extends VulnChild {
    run(cmd) {
        return this.exec(cmd);
    }
}
module.exports = { InterfaceImpl };
