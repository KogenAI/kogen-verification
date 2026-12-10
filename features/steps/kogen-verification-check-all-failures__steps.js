'use strict';
const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');

const PREFIX = 'kogen-verification-check-all-failures: ';
const RUN_LIMIT_MS = 90000;

function run(command, args, options) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, options);
    let output = '';
    const timer = setTimeout(() => child.kill('SIGKILL'), RUN_LIMIT_MS);
    child.stdout.on('data', b => { output += b; });
    child.stderr.on('data', b => { output += b; });
    child.on('error', err => { clearTimeout(timer); reject(err); });
    child.on('close', (code, signal) => {
      clearTimeout(timer);
      resolve({ code, signal, output });
    });
  });
}

function summaryStart(world) {
  assert.ok(world.result, 'no run happened before this step');
  const lines = world.result.output.split('\n');
  const index = lines.lastIndexOf('check summary:');
  assert.ok(
    index >= 0,
    'output has no line "check summary:"; output was:\n' + world.result.output
  );
  return { lines, index };
}

function assertSummary(world, expected) {
  const { lines, index } = summaryStart(world);
  const actual = lines.slice(index).join('\n').replace(/\n+$/, '');
  assert.equal(
    actual,
    expected.replace(/\n+$/, ''),
    'summary block differs; full output was:\n' + world.result.output
  );
}

Given(PREFIX + 'an empty temporary directory', async function () {
  this.tmp = await fs.mkdtemp(path.join(os.tmpdir(), 'kogen-check-all-failures-'));
});

Given(PREFIX + 'stub go and gofmt tools that succeed', async function () {
  this.tmp = await fs.mkdtemp(path.join(os.tmpdir(), 'kogen-check-all-failures-'));
  this.stubBin = path.join(this.tmp, 'bin');
  await fs.mkdir(this.stubBin);
  for (const name of ['go', 'gofmt']) {
    await fs.writeFile(path.join(this.stubBin, name), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
  }
});

When(PREFIX + 'the runner script runs these commands:', async function (docString) {
  assert.ok(this.tmp, 'no temporary directory was prepared');
  const commands = docString.split('\n').filter(line => line.length > 0);
  const script = path.resolve('scripts', 'check.sh');
  this.result = await run('sh', [script, ...commands], { cwd: this.tmp });
});

When(PREFIX + 'make check runs in the repository', async function () {
  assert.ok(this.stubBin, 'no stub tools were prepared');
  const env = { ...process.env, PATH: this.stubBin + path.delimiter + process.env.PATH };
  this.result = await run('make', ['check'], { cwd: path.resolve('.'), env });
});

Then(PREFIX + 'the run exits with status zero', function () {
  assert.ok(this.result, 'no run happened before this step');
  assert.equal(
    this.result.code,
    0,
    'expected exit status 0, got ' + this.result.code + ' (signal ' + this.result.signal + '); output was:\n' + this.result.output
  );
});

Then(PREFIX + 'the run exits with a non-zero status', function () {
  assert.ok(this.result, 'no run happened before this step');
  assert.ok(
    typeof this.result.code === 'number' && this.result.code !== 0,
    'expected a non-zero exit status, got ' + this.result.code + ' (signal ' + this.result.signal + '); output was:\n' + this.result.output
  );
});

Then(PREFIX + 'the output above the summary shows {string} followed by {string}', function (header, text) {
  const { lines, index } = summaryStart(this);
  const above = lines.slice(0, index);
  const at = above.indexOf(header);
  assert.ok(at >= 0, 'no line "' + header + '" above the summary; output was:\n' + this.result.output);
  assert.ok(
    at + 1 < above.length && above[at + 1] === text,
    'line after "' + header + '" should be "' + text + '"; output was:\n' + this.result.output
  );
});

Then(PREFIX + 'the file {string} exists in the temporary directory', async function (name) {
  const file = path.join(this.tmp, name);
  const exists = await fs.stat(file).then(() => true, () => false);
  assert.ok(exists, 'file ' + name + ' was not created, so a later command did not run; output was:\n' + (this.result && this.result.output));
});

Then(PREFIX + 'the summary lists every command as PASS in order:', function (docString) {
  assertSummary(this, docString);
});

Then(PREFIX + 'the summary lists both failures and the passes in order:', function (docString) {
  assertSummary(this, docString);
});

Then(PREFIX + 'the summary lists a result for every command in order:', function (docString) {
  assertSummary(this, docString);
});
