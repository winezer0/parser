using testdata.csharp.common;
using testdata.csharp.iface;

namespace testdata.csharp.cmd_exec {
    public class InterfaceImpl : VulnChild, VulnRunner {
        public string Run(string cmd) {
            return this.Exec(cmd);
        }
    }
}
