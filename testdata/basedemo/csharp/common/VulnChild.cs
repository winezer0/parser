using testdata.csharp.common;

namespace testdata.csharp.common {
    public class VulnChild : VulnParent {
        public string Run(string cmd) {
            return this.Exec(cmd);
        }
    }
}
