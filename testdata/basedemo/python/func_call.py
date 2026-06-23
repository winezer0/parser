from .common.vuln_child import VulnChild
from .cmd_exec.interface_impl import InterfaceImpl

def run_by_child(cmd: str) -> str:
    child = VulnChild()
    return child.run(cmd)

def run_by_interface(cmd: str) -> str:
    runner = InterfaceImpl()
    return runner.run(cmd)

class ConfigReader:
    def __init__(self):
        self.host = "localhost"
        self.port = 8080

    def get_host(self):
        return self.host

    def update_port(self, new_port):
        self.port = new_port
