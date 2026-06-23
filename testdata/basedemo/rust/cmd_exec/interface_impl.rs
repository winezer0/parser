use crate::common::vuln_parent::VulnParent;
use crate::iface::vuln_runner::VulnRunner;

pub struct InterfaceImpl;

impl VulnRunner for InterfaceImpl {
    fn run(&self, cmd: &str) -> String {
        let parent = VulnParent;
        parent.exec(cmd)
    }
}
