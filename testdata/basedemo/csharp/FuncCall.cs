using testdata.csharp.common;
using testdata.csharp.cmd_exec;
using testdata.csharp.iface;

namespace testdata.csharp {
    public class FuncCall {
        public string RunByChild(string cmd) {
            return new VulnChild().Run(cmd);
        }
        public string RunByInterface(string cmd) {
            VulnRunner runner = new InterfaceImpl();
            return runner.Run(cmd);
        }
    }

    class AppSettings {
        private string host = "localhost";
        private int port = 8080;

        public string GetHost() {
            return this.host;
        }

        public void SetPort(int port) {
            this.port = port;
        }

        public string GetConfig() {
            return this.host + ":" + this.port;
        }
    }
}
