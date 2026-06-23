from abc import ABC, abstractmethod

class VulnRunner(ABC):
    @abstractmethod
    def run(self, cmd: str) -> str:
        pass
