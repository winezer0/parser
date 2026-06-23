import { VulnParent } from './vuln_parent';

export class VulnChild extends VulnParent {
    run(cmd: string): string {
        return this.exec(cmd);
    }
}
