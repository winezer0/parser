from func_call import run_by_child, run_by_interface
import sys

cmd = sys.argv[1] if len(sys.argv) > 1 else 'whoami'
mode = sys.argv[2] if len(sys.argv) > 2 else 'child'

if mode == 'impl':
    print(run_by_interface(cmd))
else:
    print(run_by_child(cmd))
