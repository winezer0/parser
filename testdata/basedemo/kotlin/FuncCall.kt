package testdata.kotlin

import testdata.kotlin.common.VulnChild
import testdata.kotlin.cmd_exec.InterfaceImpl
import testdata.kotlin.iface.VulnRunner

class FuncCall {
    fun runByChild(cmd: String): String = VulnChild().run(cmd)
    fun runByInterface(cmd: String): String {
        val runner: VulnRunner = InterfaceImpl()
        return runner.run(cmd)
    }
}
