import { VulnChild } from '../common/vuln_child';
import { VulnRunner } from '../iface/vuln_runner';

export class InterfaceImpl extends VulnChild implements VulnRunner {
    run(cmd: string): string {
        return this.exec(cmd);
    }
}
