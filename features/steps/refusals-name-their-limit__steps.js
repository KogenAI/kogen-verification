'use strict';
const { When, Then } = require('@cucumber/cucumber');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assert = require('node:assert/strict');
const observer = require('./refusals-name-their-limit__observer');

function run(command, args) {
  return new Promise((resolve, reject) => {
    const p = spawn(command, args, { cwd: process.cwd() });
    let out = '', err = '';
    p.stdout.on('data', d => { out += d; });
    p.stderr.on('data', d => { err += d; });
    p.on('error', reject);
    p.on('close', code => resolve({ code, out, err }));
  });
}
let build;
function binary() {
  if (!build) build = (async () => {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'refusal-limit-'));
    const bin = path.join(dir, 'driver');
    const r = await run('go', ['build', '-o', bin, './features/steps/refusals-name-their-limit__driver']);
    return { bin, build: r };
  })();
  return build;
}
When('refusals-name-their-limit: a feasibility probe reaches its limit', {timeout: 110000}, async function () {
  const b = await binary();
  this.result = b.build.code === 0 ? await run(b.bin, []) : b.build;
});
Then('refusals-name-their-limit: the refusal identifies the probe limit and its value as 300 seconds or 5 minutes', function () {
  assert.equal(this.result.code, 0, `driver failed: ${this.result.err}`);
  observer.check(JSON.parse(this.result.out));
});
