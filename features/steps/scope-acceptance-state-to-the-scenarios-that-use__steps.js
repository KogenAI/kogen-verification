// Steps of the scope-acceptance-state-to-the-scenarios-that-use scenarios. Each scenario runs a
// nested Cucumber run of one generated scenario against the real step modules
// probe_trust_steps.js (world state `dirs`, `tmp`) and golden_update_steps.js (`goldenDirs`),
// with every step module of features/steps loaded, as in any run. A recording step, run last in
// the nested scenario, writes what the nested scenario's world holds to a file; the scenario
// here then checks that record and that the directories the nested scenario made are gone once
// its run has ended.
const { When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const PREFIX = 'scope-acceptance-state-to-the-scenarios-that-use: ';
const RECORD_STEP = `${PREFIX}record the world state`;
const RECORD_ENV = 'SCOPE_ACCEPTANCE_STATE_RECORD';
const NESTED_TIMEOUT = 100 * 1000;

const NESTED_STEPS = {
  'only the probe-trust steps': ["Given a project whose tool configuration the tool manager trusts only at the project's own location"],
  'only the golden-update steps': ['Given a copy of this repository'],
  'neither feature\'s steps': [],
};

// The nested scenario's recording step: it runs inside the nested run, where the record file
// is named by the environment.
Then(RECORD_STEP, function () {
  const file = process.env[RECORD_ENV];
  assert.ok(file, `${RECORD_ENV} is not set: the recording step runs only in a nested run`);
  const exist = (list) => (Array.isArray(list) ? list.map((dir) => ({ dir, existed: fs.existsSync(dir) })) : null);
  const record = {
    dirs: exist(this.dirs),
    tmp: typeof this.tmp,
    goldenDirs: exist(this.goldenDirs),
  };
  fs.writeFileSync(file, JSON.stringify(record));
});

When(`${PREFIX}a scenario that uses {} runs with both step modules loaded`, { timeout: NESTED_TIMEOUT }, async function (uses) {
  const steps = NESTED_STEPS[uses];
  assert.ok(steps, `unknown nested scenario kind ${JSON.stringify(uses)}`);
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'scope-state-nested-'));
  try {
    const feature = path.join(dir, 'nested.feature');
    const recordFile = path.join(dir, 'record.json');
    fs.writeFileSync(feature, ['Feature: nested', '', '  Scenario: nested', ...[...steps, `Then ${RECORD_STEP}`].map((s) => `    ${s}`), ''].join('\n'));
    const args = [process.argv[1], '--require', 'features/steps/*.js', feature];
    const run = await new Promise((resolve) => {
      execFile(process.execPath, args, { cwd: process.cwd(), env: { ...process.env, [RECORD_ENV]: recordFile }, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 }, (error, stdout, stderr) => {
        resolve({ status: error ? error.code : 0, output: `${stdout}${stderr}` });
      });
    });
    assert.equal(run.status, 0, `the nested run of a scenario using ${uses} (${process.execPath} ${args.join(' ')}) exited ${run.status}\n${run.output}`);
    assert.ok(fs.existsSync(recordFile), `the nested scenario using ${uses} recorded nothing\n${run.output}`);
    this.nested = { uses, record: JSON.parse(fs.readFileSync(recordFile, 'utf8')) };
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

function describe(value) {
  return JSON.stringify(value);
}

Then(`${PREFIX}the world of that scenario had the probe-trust temp-directory list and helper`, function () {
  const { uses, record } = this.nested;
  assert.ok(record.dirs !== null && record.tmp === 'function', `the world of the scenario using ${uses} had dirs ${describe(record.dirs)} and tmp of type ${record.tmp}; want the temp-directory list and the helper`);
  assert.ok(record.dirs.length > 0, `the scenario using ${uses} made no probe-trust directory, so its cleanup is not observed`);
  assert.deepEqual(record.dirs.filter((d) => !d.existed), [], 'probe-trust directories missing during the scenario');
});

Then(`${PREFIX}the world of that scenario had the golden-directory list`, function () {
  const { uses, record } = this.nested;
  assert.ok(record.goldenDirs !== null, `the world of the scenario using ${uses} had goldenDirs ${describe(record.goldenDirs)}; want the golden-directory list`);
  assert.ok(record.goldenDirs.length > 0, `the scenario using ${uses} made no golden directory, so its cleanup is not observed`);
  assert.deepEqual(record.goldenDirs.filter((d) => !d.existed), [], 'golden directories missing during the scenario');
});

Then(`${PREFIX}the world of that scenario had no probe-trust temp-directory list or helper`, function () {
  const { uses, record } = this.nested;
  assert.ok(record.dirs === null && record.tmp === 'undefined', `the world of the scenario using ${uses} had dirs ${describe(record.dirs)} and tmp of type ${record.tmp}; want neither`);
});

Then(`${PREFIX}the world of that scenario had no golden-directory list`, function () {
  const { uses, record } = this.nested;
  assert.ok(record.goldenDirs === null, `the world of the scenario using ${uses} had goldenDirs ${describe(record.goldenDirs)}; want none`);
});

Then(`${PREFIX}the directories that scenario created are gone`, function () {
  const { uses, record } = this.nested;
  const made = [...(record.dirs || []), ...(record.goldenDirs || [])].map((d) => d.dir);
  assert.ok(made.length > 0, `the scenario using ${uses} created no directory`);
  const left = made.filter((dir) => fs.existsSync(dir));
  assert.deepEqual(left, [], `directories of the scenario using ${uses} are still there after it ended: ${left.join(', ')}`);
});
