import { VulnChild } from './common/vuln_child';
import { InterfaceImpl } from './cmd_exec/interface_impl';
import { VulnRunner } from './iface/vuln_runner';

export function runByChild(cmd: string): string {
    const child = new VulnChild();
    return child.run(cmd);
}

export function runByInterface(cmd: string): string {
    const runner: VulnRunner = new InterfaceImpl();
    return runner.run(cmd);
}
