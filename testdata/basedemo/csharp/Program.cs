using System;

namespace testdata.csharp {
    class Program {
        static void Main(string[] args) {
            var cmd = args.Length > 0 ? args[0] : "whoami";
            var mode = args.Length > 1 ? args[1] : "child";
            var fc = new FuncCall();
            if (mode == "impl") {
                Console.WriteLine(fc.RunByInterface(cmd));
            } else {
                Console.WriteLine(fc.RunByChild(cmd));
            }
        }
    }
}
