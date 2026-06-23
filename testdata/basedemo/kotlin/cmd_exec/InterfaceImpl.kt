package testdata.kotlin.cmd_exec

import testdata.kotlin.common.VulnChild
import testdata.kotlin.iface.VulnRunner

class InterfaceImpl : VulnChild(), VulnRunner {
    override fun run(cmd: String): String = this.exec(cmd)
}
