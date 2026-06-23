const { runByChild, runByInterface } = require('./func_call');

const cmd = process.argv[2] || 'whoami';
const mode = process.argv[3] || 'child';

if (mode === 'impl') {
    console.log(runByInterface(cmd));
} else {
    console.log(runByChild(cmd));
}
