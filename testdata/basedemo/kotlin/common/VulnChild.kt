package testdata.kotlin.common

class VulnChild : VulnParent() {
    fun run(cmd: String): String = this.exec(cmd)
}
