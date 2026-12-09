'use strict';
const { When, Then } = require('@cucumber/cucumber');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assert = require('node:assert/strict');

let driverBuild;

function run(command, args, input, timeout) {
  return new Promise((resolve) => {
    const child = spawn(command, args, { stdio: ['pipe', 'pipe', 'pipe'] });
    let stdout = '';
    let stderr = '';
    const timer = setTimeout(() => child.kill('SIGKILL'), timeout);
    child.stdout.on('data', (d) => { stdout += d; });
    child.stderr.on('data', (d) => { stderr += d; });
    child.on('error', (error) => { clearTimeout(timer); resolve({ status: -1, stdout, stderr: stderr + String(error) }); });
    child.on('close', (status) => { clearTimeout(timer); resolve({ status, stdout, stderr }); });
    child.stdin.end(input);
  });
}

function driver() {
  if (!driverBuild) {
    driverBuild = (async () => {
      const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'exunit-observer-'));
      process.on('exit', () => fs.rmSync(tmp, { recursive: true, force: true }));
      const binary = path.join(tmp, 'driver');
      const dir = './features/steps/exunit-summary-runner-observer__driver';
      const build = await run('go', ['build', '-o', binary, dir], '', 100000);
      assert.equal(build.status, 0, `go build ${dir}: ${build.stdout}\n${build.stderr}`);
      return binary;
    })();
  }
  return driverBuild;
}

When('exunit-summary-runner-observer: a step fails with the message {string}', { timeout: 120000 }, async function (message) {
  const binary = await driver();
  const text = message.replace(/\\n/g, '\n');
  const result = await run(binary, [], JSON.stringify({ message: text }), 10000);
  assert.equal(result.status, 0, `driver exit ${result.status}\n${result.stdout}\n${result.stderr}`);
  this.exunitObserver = JSON.parse(result.stdout).runner_observer;
});

Then('exunit-summary-runner-observer: the runner-observer result is {string}', function (want) {
  assert.equal(this.exunitObserver, want);
});

Then('exunit-summary-runner-observer: the runner-observer result is empty', function () {
  assert.equal(this.exunitObserver, '');
});

Then('exunit-summary-runner-observer: the runner-observer result reports {int} invalidated tests, quotes {string} and does not report a passing run', function (count, summary) {
  const got = this.exunitObserver;
  assert.ok(got.includes(`invalidated ${count} tests`), `result does not name ${count} invalidated tests: ${JSON.stringify(got)}`);
  assert.ok(got.includes(summary), `result does not quote ${JSON.stringify(summary)}: ${JSON.stringify(got)}`);
  assert.ok(!got.includes('passing run'), `result reports a passing run: ${JSON.stringify(got)}`);
});
