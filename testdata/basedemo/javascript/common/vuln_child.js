const { VulnParent } = require('./vuln_parent');

class VulnChild extends VulnParent {
    run(cmd) {
        return this.exec(cmd);
    }
}
module.exports = { VulnChild };
