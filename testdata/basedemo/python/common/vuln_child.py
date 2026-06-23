from .vuln_parent import VulnParent

class VulnChild(VulnParent):
    def run(self, cmd: str) -> str:
        return self.exec(cmd)
