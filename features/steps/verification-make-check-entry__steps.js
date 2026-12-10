'use strict';
const { Given, When, Then } = require('@cucumber/cucumber');
const { spawn } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assert = require('node:assert/strict');

function run(command, args, options) {
  return new Promise((resolve) => {
    const child = spawn(command, args, { stdio: ['ignore', 'pipe', 'pipe'], ...options });
    let stdout = '';
    let stderr = '';
    const timer = setTimeout(() => child.kill('SIGKILL'), 60000);
    child.stdout.on('data', (d) => { stdout += d; });
    child.stderr.on('data', (d) => { stderr += d; });
    child.on('error', (error) => { clearTimeout(timer); resolve({ status: -1, stdout, stderr: stderr + String(error) }); });
    child.on('close', (status) => { clearTimeout(timer); resolve({ status, stdout, stderr }); });
  });
}

function repoRoot() {
  return process.cwd();
}

function scratchDir() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'make-check-entry-'));
  process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

function copyMakefile(dir) {
  const source = path.join(repoRoot(), 'Makefile');
  assert.ok(fs.existsSync(source), `Makefile not found at ${source}`);
  fs.copyFileSync(source, path.join(dir, 'Makefile'));
}

function lines(text) {
  return text.split('\n').filter((line) => line !== '');
}

// Stand-ins for gofmt and go, placed in a bin directory, that append each invocation to a log.
// The stand-in gofmt prints gofmtOutput, so the first command of the target fails.
function stubTools(dir, gofmtOutput) {
  const bin = path.join(dir, 'bin');
  fs.mkdirSync(bin);
  const log = path.join(dir, 'calls.log');
  fs.writeFileSync(path.join(bin, 'gofmt'), `#!/bin/sh\necho "gofmt $*" >> '${log}'\necho '${gofmtOutput}'\n`, { mode: 0o755 });
  fs.writeFileSync(path.join(bin, 'go'), `#!/bin/sh\necho "go $*" >> '${log}'\n`, { mode: 0o755 });
  return { bin, log };
}

Given('verification-make-check-entry: the repository root', function () {
  assert.ok(fs.existsSync(path.join(repoRoot(), 'go.mod')), `no go.mod in ${repoRoot()}`);
});

Given('verification-make-check-entry: a scratch directory where gofmt reports {string} as unformatted', function (file) {
  const dir = scratchDir();
  this.scratch = dir;
  this.stubs = stubTools(dir, file);
});

When('verification-make-check-entry: make -n check is run in the repository root', { timeout: 120000 }, async function () {
  this.result = await run('make', ['-n', 'check'], { cwd: repoRoot() });
});

When('verification-make-check-entry: make -n check is run in a scratch directory holding a copy of the Makefile and a file named {string}', { timeout: 120000 }, async function (name) {
  const dir = scratchDir();
  copyMakefile(dir);
  fs.writeFileSync(path.join(dir, name), 'a file with the name of the target\n');
  this.result = await run('make', ['-n', 'check'], { cwd: dir });
});

When('verification-make-check-entry: make check is run in that scratch directory holding a copy of the Makefile with the stand-in tools first on PATH', { timeout: 120000 }, async function () {
  copyMakefile(this.scratch);
  this.result = await run('make', ['check'], {
    cwd: this.scratch,
    env: { ...process.env, PATH: `${this.stubs.bin}${path.delimiter}${process.env.PATH}` },
  });
});

Then('verification-make-check-entry: make succeeds and prints exactly these lines in order:', function (table) {
  const expected = table.raw().map((row) => row[0]);
  assert.equal(this.result.status, 0, `make -n check exited ${this.result.status}\n${this.result.stdout}\n${this.result.stderr}`);
  assert.deepEqual(lines(this.result.stdout), expected, `make -n check printed:\n${this.result.stdout}\n${this.result.stderr}`);
});

Then('verification-make-check-entry: make exits non-zero', function () {
  assert.ok(this.result.status > 0, `make check exit status ${this.result.status}\n${this.result.stdout}\n${this.result.stderr}`);
});

Then('verification-make-check-entry: the only command that ran is {string}', function (command) {
  const log = fs.existsSync(this.stubs.log) ? lines(fs.readFileSync(this.stubs.log, 'utf8')) : [];
  assert.deepEqual(log, [command], `commands that ran (make exit ${this.result.status}):\n${this.result.stdout}\n${this.result.stderr}`);
});

Then('verification-make-check-entry: README.md has a line that tells the reader to run {string} before finishing a change', function (command) {
  const readme = fs.readFileSync(path.join(repoRoot(), 'README.md'), 'utf8');
  const match = lines(readme).filter((line) => line.includes(command) && /\bbefore\b/i.test(line) && /\b(finish|finished|finishing|change)\b/i.test(line));
  assert.ok(match.length > 0, `no README.md line has ${command}, "before" and "finish"/"change"`);
});

Then('verification-make-check-entry: .kogen\\/project.yaml has the SHA-256 {string}', function (expected) {
  const actual = crypto.createHash('sha256').update(fs.readFileSync(path.join(repoRoot(), '.kogen', 'project.yaml'))).digest('hex');
  assert.equal(actual, expected, '.kogen/project.yaml differs from its bytes at the base commit');
});

Then('verification-make-check-entry: the Makefile at the repository root declares the check target', function () {
  const file = path.join(repoRoot(), 'Makefile');
  assert.ok(fs.existsSync(file), `no Makefile at ${file}`);
  assert.match(fs.readFileSync(file, 'utf8'), /^check:/m);
});
