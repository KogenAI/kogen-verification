'use strict';

const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');

const slug = 'verify-check-reuse-key-ignores-session-env';
const prefix = slug + ': ';
const filter = '^TestSessionReuseAcceptance(IgnoresSessionEnvironment|ChangesWithEveryRealInput|KeepsFullIdentity)$';

function invoke(file, args, options) {
  return new Promise((resolve) => {
    execFile(file, args, { ...options, maxBuffer: 1024 * 1024 }, (error, stdout, stderr) => {
      resolve({ status: error ? (error.code ?? error.signal ?? 'interrupted') : 0, stdout, stderr });
    });
  });
}

async function runChecks({ patches = [], selected = filter } = {}) {
  const root = process.cwd();
  const fixture = path.join(__dirname, slug + '__driver', 'testdata');
  const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'session-reuse-'));
  try {
    const pkg = path.join(dir, 'verify');
    const sys = path.join(dir, 'sys');
    const binary = path.join(dir, 'verify.test');
    await fs.mkdir(pkg);
    await fs.mkdir(sys);
    // Compile the checkout's identity.go unmodified. This small offline module
    // provides data-only seams for the unchanged caller and logger types.
    await fs.writeFile(path.join(dir, 'go.mod'), 'module github.com/KogenAI/kogen-loop\n\ngo 1.27.2\n');
    await fs.copyFile(path.join(root, 'verify', 'identity.go'), path.join(pkg, 'identity.go'));
    await fs.copyFile(path.join(fixture, 'reuse_test.go'), path.join(pkg, 'reuse_test.go'));
    await fs.copyFile(path.join(fixture, 'seams_test.go'), path.join(pkg, 'seams_test.go'));
    await fs.copyFile(path.join(fixture, 'sys', 'session.go'), path.join(sys, 'session.go'));
    // Only the feasibility observer controls change the temporary fixture copy.
    for (const [index, patch] of patches.entries()) {
      const patchPath = path.join(dir, `fixture-${index}.patch`);
      await fs.writeFile(patchPath, patch);
      const applied = await invoke('git', ['apply', patchPath], { cwd: dir, timeout: 3000 });
      if (applied.status !== 0) throw new Error(`observer fixture patch failed: ${applied.stderr}`);
    }
    const build = await invoke('go', ['test', '-c', '-mod=readonly', '-o', binary, './verify'], {
      cwd: dir,
      env: { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local', GOWORK: 'off' },
      timeout: 95000,
    });
    if (build.status !== 0) return { ...build, status: `build failed (${build.status})` };
    return await invoke(binary, ['-test.v', '-test.timeout=5s', '-test.run', selected], { cwd: pkg, timeout: 10000 });
  } finally {
    await fs.rm(dir, { recursive: true, force: true });
  }
}

function requirePass(result, test) {
  const matches = [...result.stdout.matchAll(/^--- (PASS|FAIL|SKIP): (\S+) \([^)]+\)$/gm)]
    .filter((m) => m[2] === test);
  const summary = result.stdout.trimEnd().split('\n').at(-1);
  const finished = (result.status === 0 && summary === 'PASS') || (result.status === 1 && summary === 'FAIL');
  if (!finished || matches.length !== 1 || matches[0][1] === 'SKIP') {
    const reports = matches.map((m) => m[1]).join(', ') || 'absent (zero matching reports)';
    throw new Error(`./verify test binary: ${test} reported ${reports} (status ${result.status}, summary ${summary || 'absent'}); expected one completed PASS.\n${result.stdout}${result.stderr}`);
  }
  assert.equal(matches[0][1], 'PASS', `./verify test binary: ${test} reported FAIL (status ${result.status}, summary ${summary}); expected one completed PASS.\n${result.stdout}${result.stderr}`);
}

async function control(mode) {
  if (mode !== 'good' && mode !== 'bad') throw new Error('expected good or bad');
  const controls = JSON.parse(await fs.readFile(path.join('.kogen', 'intents', slug, 'controls.json'), 'utf8'));
  const deepTest = 'TestSessionReuseAcceptanceKeepsFullIdentity';
  const patches = [controls.correct.files['verify/identity.go'].patch];
  if (mode === 'bad') {
    patches.push(controls.wrong.find((entry) => entry.name === 'filters session environment from full identity').files['verify/identity.go'].patch);
  }
  const deep = await runChecks({ patches, selected: `^${deepTest}$` });
  if (mode === 'good') {
    // The real-input test already passes on the unchanged tree; require its actual
    // report from this test binary, not a hand-written transcript.
    const baselineTest = 'TestSessionReuseAcceptanceChangesWithEveryRealInput';
    const baseline = await runChecks({ selected: `^${baselineTest}$` });
    requirePass(baseline, baselineTest);
    requirePass(deep, deepTest);
    console.log('accepted real Go PASS and distinct full identities');
    return;
  }
  assert.throws(() => requirePass(deep, deepTest), /reported FAIL/);
  assert.match(deep.stdout, /full check identity ignored session environment/, `./verify: ${deepTest} did not reach its digest assertion\n${deep.stdout}${deep.stderr}`);
  console.log('rejected equal full identities');
  process.exitCode = 1;
}

if (require.main === module) {
  control(process.argv[2]).catch((error) => {
    console.error(error);
    process.exitCode = 2;
  });
} else {
  const { When, Then } = require('@cucumber/cucumber');
  let checks;
  When(prefix + 'the isolated Go identity checks run', { timeout: 115000 }, async function () {
    checks ??= runChecks();
    this.reuseResults = await checks;
  });
  for (const [sentence, name] of [
    ['adding only session variables preserves the key and logged reuse digest', 'TestSessionReuseAcceptanceIgnoresSessionEnvironment'],
    ['changing each real input changes the key', 'TestSessionReuseAcceptanceChangesWithEveryRealInput'],
    ['the full digest changes even though the reuse key stays equal', 'TestSessionReuseAcceptanceKeepsFullIdentity'],
  ]) {
    Then(prefix + sentence, function () {
      requirePass(this.reuseResults, name);
    });
  }
}
