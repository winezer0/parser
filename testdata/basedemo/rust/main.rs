mod common;
mod cmd_exec;
mod iface;
mod func_call;

use std::env;

fn main() {
    let args: Vec<String> = env::args().collect();
    let cmd = args.get(1).map(|s| s.as_str()).unwrap_or("whoami");
    let mode = args.get(2).map(|s| s.as_str()).unwrap_or("child");

    if mode == "impl" {
        println!("{}", func_call::run_by_interface(cmd));
    } else {
        println!("{}", func_call::run_by_child(cmd));
    }
}
