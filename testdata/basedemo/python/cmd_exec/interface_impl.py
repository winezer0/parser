from ..common.vuln_child import VulnChild
from ..iface.vuln_runner import VulnRunner

class InterfaceImpl(VulnChild, VulnRunner):
    def run(self, cmd: str) -> str:
        return self.exec(cmd)
