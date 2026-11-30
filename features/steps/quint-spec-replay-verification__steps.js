const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');

function find(list, key, value, what) {
  const hit = (list || []).find((e) => e[key] === value);
  assert.ok(hit, `${what}: no entry with ${key}=${value} in ${JSON.stringify(list)}`);
  return hit;
}

const observe = {
  status(r, want) { assert.equal(r.evidence.status, want, 'replay status'); },
  model(r, version, backend, seed, samples, steps) {
    assert.ok(r.evidence.model && r.evidence.model.length === 1, 'exactly one model section entry');
    const m = r.evidence.model[0];
    assert.deepEqual([m.quint_version, m.backend, m.seed, m.samples, m.steps], [version, backend, seed, samples, steps], 'model bounds');
  },
  checks(r, declared) {
    const m = r.evidence.model[0];
    assert.equal(m.checks.length, 1 + declared, 'one typecheck plus one run per declared invariant');
    for (const c of m.checks) assert.equal(c.status, 'passed', `model check ${c.name}`);
  },
  reach(r, name, trace) {
    const e = find(r.evidence.reachability, 'path', name, 'reachability');
    assert.equal(e.status, 'reached', `reachability ${name}`);
    assert.equal((e.trace || []).join(','), trace, `reachability trace ${name}`);
  },
  impl(r, name, accepted, order) {
    const e = find(r.evidence.implementation, 'path', name, 'implementation');
    if (accepted) assert.equal(e.status, 'matched', `implementation ${name} accepted`);
    else assert.notEqual(e.status, 'matched', `implementation ${name} rejected`);
    assert.equal((e.actual || []).join(','), order, `implementation order ${name}`);
  },
  problems(r, text) {
    assert.ok((r.evidence.problems || []).some((p) => p.includes(text)), `problems do not name ${text}: ${JSON.stringify(r.evidence.problems)}`);
  },
  sections(r) {
    for (const k of ['model', 'reachability', 'implementation']) assert.ok(Array.isArray(r.evidence[k]) && r.evidence[k].length > 0, `section ${k}`);
    assert.equal(r.evidence.model[0].checks.some((c) => c.name.startsWith('reach')), false, 'model section holds no reachability');
  },
  candidate(r) {
    assert.equal(r.evidence.candidate.models[r.model_path], r.model_sha256, 'model identity');
    assert.equal(r.evidence.candidate.sources[r.source_path], r.source_sha256, 'source identity');
  },
};

if (require.main === module) {
  const good = {
    model_path: 'm', model_sha256: 'a', source_path: 's', source_sha256: 'b',
    evidence: {
      status: 'failed', problems: ['m: path complete-green diverged'],
      candidate: { models: { m: 'a' }, sources: { s: 'b' } },
      model: [{ quint_version: '0.34.0', backend: 'typescript', seed: '17', samples: '100', steps: '20', checks: [{ name: 'x', status: 'passed' }] }],
      reachability: [{ path: 'complete-green', status: 'reached', trace: ['0', '3', '1', '2'] }],
      implementation: [{ path: 'complete-green', status: 'diverged', actual: ['2', '0', '1', '3'] }],
    },
  };
  if (process.argv[2] === 'bad') good.evidence.implementation[0].status = 'matched';
  try {
    observe.status(good, 'failed');
    observe.model(good, '0.34.0', 'typescript', '17', '100', '20');
    observe.checks(good, 0);
    observe.reach(good, 'complete-green', '0,3,1,2');
    observe.impl(good, 'complete-green', false, '2,0,1,3');
    observe.problems(good, 'complete-green');
    observe.sections(good);
    observe.candidate(good);
    console.log('observer accepted');
  } catch (e) { console.log('observer rejected'); process.exitCode = 1; }
} else {
  const { When, Then, AfterAll, setDefaultTimeout } = require('@cucumber/cucumber');
  setDefaultTimeout(120000);
  let built = null;
  let buildDir = null;
  const run = (cmd, args, opts) => new Promise((resolve) => {
    const child = cp.spawn(cmd, args, opts);
    let out = '';
    child.stdout.on('data', (d) => { out += d; });
    child.stderr.on('data', (d) => { out += d; });
    child.on('error', (e) => resolve({ status: -1, out: out + String(e) }));
    child.on('close', (status) => resolve({ status, out }));
  });
  // The Go driver is compiled once on first use and reused until suite teardown.
  function driver() {
    if (!built) {
      built = (async () => {
        buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'quint-replay-build-'));
        const source = path.join(buildDir, 'driver_test.go');
        fs.writeFileSync(source, require('./quint-spec-replay-verification__driver.js'));
        const overlay = path.join(buildDir, 'overlay.json');
        fs.writeFileSync(overlay, JSON.stringify({ Replace: { [path.resolve('verify/quint_replay_acceptance_test.go')]: source } }));
        const bin = path.join(buildDir, 'verify.test');
        const r = await run('go', ['test', '-c', '-overlay', overlay, '-o', bin, './verify'], { env: process.env });
        assert.equal(r.status, 0, `TestQuintReplayAcceptanceDriver: go test -c -overlay ${overlay} ./verify; outcome ${r.status}\n${r.out}`);
        return bin;
      })();
    }
    return built;
  }
  AfterAll(function () { if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true }); });

  When('quint-spec-replay-verification: I replay the {string} case in a scratch root', async function (mode) {
    const bin = await driver();
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'quint-replay-'));
    try {
      const report = path.join(dir, 'result.json');
      const r = await run(bin, ['-test.run', '^TestQuintReplayAcceptanceDriver$', '-test.count=1'], { cwd: path.resolve('verify'), env: { ...process.env, QUINT_REPLAY_CASE: mode, QUINT_REPLAY_REPORT: report } });
      assert.equal(r.status, 0, `TestQuintReplayAcceptanceDriver (${mode}): ${bin} -test.run ^TestQuintReplayAcceptanceDriver$; outcome ${r.status}\n${r.out}`);
      assert.ok(fs.existsSync(report), `TestQuintReplayAcceptanceDriver (${mode}) wrote no report\n${r.out}`);
      this.replay = JSON.parse(fs.readFileSync(report, 'utf8'));
    } finally { fs.rmSync(dir, { recursive: true, force: true }); }
  });
  Then('quint-spec-replay-verification: the replay status is {string}', function (s) { observe.status(this.replay, s); });
  Then('quint-spec-replay-verification: the model evidence reports Quint {string} backend {string} seed {string} samples {string} steps {string}', function (v, b, seed, samples, steps) { observe.model(this.replay, v, b, seed, samples, steps); });
  Then('quint-spec-replay-verification: one typecheck and one run per declared invariant all passed', function () {
    const declared = JSON.parse(fs.readFileSync('.kogen/models/k-verify-previously-red-first/model.json', 'utf8')).Invariants.length;
    observe.checks(this.replay, declared);
  });
  Then('quint-spec-replay-verification: reachability of {string} is reached with trace {string}', function (name, trace) { observe.reach(this.replay, name, trace); });
  Then('quint-spec-replay-verification: implementation replay of {string} is accepted with order {string}', function (name, order) { observe.impl(this.replay, name, true, order); });
  Then('quint-spec-replay-verification: implementation replay of {string} is rejected with order {string}', function (name, order) { observe.impl(this.replay, name, false, order); });
  Then('quint-spec-replay-verification: the problems name {string}', function (text) { observe.problems(this.replay, text); });
  Then('quint-spec-replay-verification: the evidence has separate model, reachability and implementation sections', function () { observe.sections(this.replay); });
  Then('quint-spec-replay-verification: the candidate identity matches the model and schedule source files', function () { observe.candidate(this.replay); });
}
