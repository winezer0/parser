import { runByChild, runByInterface } from './func_call';

const cmd: string = process.argv[2] || 'whoami';
const mode: string = process.argv[3] || 'child';

if (mode === 'impl') {
    console.log(runByInterface(cmd));
} else {
    console.log(runByChild(cmd));
}
