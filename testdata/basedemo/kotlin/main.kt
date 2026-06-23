package testdata.kotlin

fun main(args: Array<String>) {
    val cmd = args.getOrElse(0) { "whoami" }
    val mode = args.getOrElse(1) { "child" }
    val fc = FuncCall()
    if (mode == "impl") {
        println(fc.runByInterface(cmd))
    } else {
        println(fc.runByChild(cmd))
    }
}
