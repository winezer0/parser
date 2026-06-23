use crate::common::vuln_child::VulnChild;
use crate::cmd_exec::interface_impl::InterfaceImpl;

pub fn run_by_child(cmd: &str) -> String {
    let child = VulnChild;
    child.run(cmd)
}

pub fn run_by_interface(cmd: &str) -> String {
    let runner = InterfaceImpl;
    runner.run(cmd)
}

struct AppConfig {
    host: String,
    port: u16,
}

impl AppConfig {
    fn new() -> Self {
        Self { host: "localhost".to_string(), port: 8080 }
    }

    fn get_host(&self) -> &str {
        &self.host
    }

    fn set_port(&mut self, port: u16) {
        self.port = port;
    }
}
