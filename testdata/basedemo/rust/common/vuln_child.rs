use super::vuln_parent::VulnParent;

pub struct VulnChild;

impl VulnChild {
    pub fn run(&self, cmd: &str) -> String {
        let parent = VulnParent;
        parent.exec(cmd)
    }
}
