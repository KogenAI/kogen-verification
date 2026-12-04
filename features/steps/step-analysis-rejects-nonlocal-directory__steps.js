'use strict';

const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');

const test = 'TestStepAnalysisOrdering';
const modeKey = 'KOGEN_NONLOCAL_STEP_PROOF';
const marker = 'STEP_ANALYSIS_GO_RESULTS ';
const corruptions = ['accept', 'own', 'files', 'texts'];
const dirs = ['absolute', 'parent-traversal'];
const modes = ['original', ...dirs.flatMap(dir => corruptions.map(kind => `${dir}:${kind}`)), 'reject-configured'];
const ordering = ['default_wrapper', 'empty_directory', 'configured_nested_directory'];
const source = 'verify/stepcheck.go';
const testFile = 'verify/stepcheck_test.go';
const steps = 'features/steps/step-analysis-rejects-nonlocal-directory__steps.js';

function run(file, args, options) {
  return new Promise(resolve => {
    execFile(file, args, options, (error, stdout, stderr) => {
      const code = error ? error.code : 0;
      const diagnostic = error && typeof code !== 'number' ? `\n${error.message}` : '';
      resolve({ code, out: stdout + stderr + diagnostic });
    });
  });
}

// This file is also the Go -exec wrapper. Go compiles once and relays the
// actual test binary output for each disposable control through go test -v.
async function execTests(binary, args) {
  const results = {};
  for (const mode of modes) {
    results[mode] = await run(binary, args, {
      env: { ...process.env, [modeKey]: mode }, timeout: 5000,
    });
  }
  process.stdout.write(marker + JSON.stringify(results) + '\n');
}

async function inspect(testReplacement) {
  const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'nonlocal-step-proof-'));
  try {
    const testSource = testReplacement ?? await fs.readFile(testFile, 'utf8');
    // Limit the run to the requested file without requiring any particular name
    // for new tests, or requiring the new cases to live inside the old test.
    const names = [...testSource.matchAll(/^func (Test[A-Z0-9_]\w*)\s*\(/gm)].map(match => match[1]);
    if (!names.length) return { code: null, out: `No Go tests found in ${testFile}` };
    const original = await fs.readFile(source, 'utf8');
    const guard = 'if !filepath.IsLocal(stepsDir) {\n\t\t\treturn nil, nil, nil\n\t\t}';
    if (original.split(guard).length !== 2) {
      return { code: null, out: `Could not find the unchanged refusal in ${source}` };
    }
    const overlaySource = original.replace(guard, `
        proof := os.Getenv(${JSON.stringify(modeKey)})
        if proof == "reject-configured" { return nil, nil, nil }
        if !filepath.IsLocal(stepsDir) {
          kind := "parent-traversal"
          if filepath.IsAbs(stepsDir) { kind = "absolute" }
          switch proof {
          case kind + ":accept":
            // Follow the usual analysis with this non-local argument.
          case kind + ":own":   return []string{}, nil, nil
          case kind + ":files": return nil, []string{}, nil
          case kind + ":texts": return nil, nil, []string{}
          default: return nil, nil, nil
          }
        }`);
    const sourceCopy = path.join(dir, 'stepcheck.go');
    await fs.writeFile(sourceCopy, overlaySource);
    const replace = { [path.resolve(source)]: sourceCopy };
    if (testReplacement !== undefined) {
      const testCopy = path.join(dir, 'stepcheck_test.go');
      await fs.writeFile(testCopy, testReplacement);
      replace[path.resolve(testFile)] = testCopy;
    }
    const overlay = path.join(dir, 'overlay.json');
    await fs.writeFile(overlay, JSON.stringify({ Replace: replace }));
    const result = await run('go', ['test', './verify', '-v', '-count=1', '-run', `^(${names.join('|')})$`,
      '-overlay', overlay, '-exec', `"${process.execPath}" "${path.resolve(steps)}" exec`], { timeout: 105000 });
    const row = result.out.split('\n').find(line => line.startsWith(marker));
    return { ...result, tests: row && JSON.parse(row.slice(marker.length)) };
  } finally {
    await fs.rm(dir, { recursive: true, force: true });
  }
}

function inspection(testReplacement) {
  return inspect(testReplacement).catch(error => ({ code: null, out: String(error) }));
}

function context(mode, result) {
  return `${test} and adjacent tests via go test ./verify (${mode}), exit ${result?.code ?? 'unavailable'}\n${result?.out ?? 'No test output'}`;
}

function row(status, id) {
  return new RegExp(`^\\s*--- ${status}: ${id} \\(`, 'm');
}

function check(report, dir) {
  assert.strictEqual(report.code, 0, context('command', report));
  assert.ok(report.tests?.original, `${test} via go test ./verify: missing test output`);
  const original = report.tests.original;
  assert.strictEqual(original.code, 0, context('original', original));
  assert.match(original.out, row('PASS', test), context('original', original));
  for (const name of ordering) {
    assert.match(original.out, row('PASS', `${test}/${name}`), `${name}: ${context('original', original)}`);
  }

  const wanted = dir ? corruptions.map(kind => `${dir}:${kind}`) : ['reject-configured'];
  for (const mode of wanted) {
    const mutant = report.tests[mode];
    const why = `Expected a Go assertion to catch ${mode}. ${context(mode, mutant)}`;
    assert.strictEqual(mutant?.code, 1, why);
    assert.match(mutant.out, row('FAIL', dir ? 'Test\\S+' : `${test}/configured_nested_directory`), why);
    assert.match(mutant.out, /^\s+stepcheck_test\.go:\d+:/m, why);
  }
}

if (require.main === module) {
  const [action, binary, ...args] = process.argv.slice(2);
  const controls = '.kogen/intents/step-analysis-rejects-nonlocal-directory/controls.json';
  async function observe() {
    const fixtures = JSON.parse(await fs.readFile(controls, 'utf8'));
    if (action === 'good') {
      const report = await inspection(fixtures.correct.files[testFile]);
      for (const dir of [...dirs, null]) check(report, dir);
      console.log('observer accepted');
    } else if (action === 'bad') {
      const cases = [['absolute ignores a non-nil files slice', dirs[0]],
        ['parent traversal ignores a non-nil texts slice', dirs[1]], ['nested control omitted', null]];
      for (const [name, dir] of cases) {
        const fixture = fixtures.wrong.find(control => control.name === name);
        const report = await inspection(fixture.files[testFile]);
        assert.strictEqual(report.code, 0, context(name, report));
        assert.strictEqual(report.tests?.original?.code, 0, context(name, report.tests?.original));
        assert.ok(corruptions.every(kind => !dir || report.tests[`${dir}:${kind}`]?.code !== undefined), context(name, report));
        assert.throws(() => check(report, dir), { name: 'AssertionError' }, context(name, report));
      }
      console.log('observer rejected');
      process.exitCode = 1;
    }
  }
  (action === 'exec' ? execTests(binary, args) : observe()).catch(error => {
    console.error(error);
    process.exitCode = 2;
  });
} else {
  const { Then } = require('@cucumber/cucumber');
  let result;
  const proof = () => result ??= inspection();
  Then('step-analysis-rejects-nonlocal-directory: the Go tests catch acceptance of the {string} directory and any non-nil result', { timeout: 115000 }, async function (dir) {
    check(await proof(), dir);
  });
  Then('step-analysis-rejects-nonlocal-directory: the existing ordering cases pass and the configured nested directory detects blanket refusal', { timeout: 115000 }, async function () {
    check(await proof(), null);
  });
}
