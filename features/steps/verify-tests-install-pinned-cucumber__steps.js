const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFile } = require('node:child_process');

const P = 'verify-tests-install-pinned-cucumber: ';
const repo = path.resolve(__dirname, '../..');
const relPrefix = 'testdata/tools/cucumber';
const entry = '@cucumber/cucumber/bin/cucumber.js';
const pins = ['package.json', 'package-lock.json'];
const setup = 'go run github.com/KogenAI/kogen-verification/cmd/setup-tools';
const discarded = 'excluded fixture line';
const tail = [...Array.from({ length: 19 }, (_, i) => `fixture tail line ${i + 1}`), 'E404 fixture'];
let built;
let setupBuilt;

function temp() {
  return fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'cucumber-prereq-')));
}

function remove(dir) {
  fs.rmSync(dir, { recursive: true, force: true });
}

function put(file, data, mode) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, data, { mode });
}

function call(file, args, options, onReady) {
  const label = `${file} ${args.join(' ')}`;
  return new Promise((resolve, reject) => {
    let ready = false;
    const child = execFile(file, args, options, (err, stdout, stderr) => {
      if (err && (typeof err.code !== 'number' || err.killed || err.signal)) {
        reject(new Error(`${label} could not complete: ${err.message}`, { cause: err }));
      } else if (onReady && !ready) {
        reject(new Error(`${label} never reached READY (exit ${err ? err.code : 0}): ${stdout}${stderr}`));
      } else {
        resolve({ code: err ? err.code : 0, output: stdout + stderr, stdout, stderr, label });
      }
    });
    if (!onReady) {
      child.stdin.end();
      return;
    }
    // Both processes signal from inside TestAskCucumber, before calling prereq.Cucumber.
    let pending = '';
    child.stdout.on('data', (data) => {
      if (ready) return;
      pending += data;
      if (pending.split('\n').slice(0, -1).includes('READY')) {
        ready = true;
        onReady(child.stdin);
      }
    });
    child.stdin.on('error', (err) => reject(new Error(`${label} lost the start barrier: ${err.message}`)));
  });
}

function build() {
  built ??= (async () => {
    const dir = temp();
    process.once('exit', () => remove(dir));
    const bin = path.join(dir, 'probe.test');
    const r = await call('go', ['test', '-c', '-o', bin, './features/steps/verify-tests-install-pinned-cucumber__driver'], {
      cwd: repo,
      env: { ...process.env, GOWORK: 'off', GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local' },
      timeout: 40000,
    });
    assert.equal(r.code, 0, summary(r));
    return bin;
  })();
  return built;
}

function buildSetup() {
  setupBuilt ??= (async () => {
    const dir = temp();
    process.once('exit', () => remove(dir));
    const bin = path.join(dir, 'setup-tools');
    const r = await call('go', ['build', '-o', bin, './cmd/setup-tools'], {
      cwd: repo,
      env: { ...process.env, GOWORK: 'off', GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local' },
      timeout: 40000,
    });
    assert.equal(r.code, 0, summary(r));
    return bin;
  })();
  return setupBuilt;
}

function fixture(root) {
  const prefix = path.join(root, relPrefix);
  const modules = path.join(prefix, 'node_modules');
  const binDir = path.join(root, 'fake-bin');
  const cwd = path.join(root, 'pkg', 'deep');
  const record = path.join(root, 'npm-calls');
  put(path.join(root, 'go.mod'), 'module cucumber.fixture\n');
  fs.mkdirSync(binDir);
  fs.mkdirSync(cwd, { recursive: true });
  return {
    root, prefix, modules, record, entryFile: path.join(modules, entry), fakeNpm: path.join(binDir, 'npm'),
    opts: { cwd, timeout: 8000, env: { ...process.env, PATH: binDir, KOGEN_CUCUMBER: '', NPM_FIXTURE_RECORD: record } },
  };
}

function fakeNpm(f, mode, manual = false) {
  assert.ok(['successful', 'slow', 'failing'].includes(mode), `unknown npm fixture mode ${mode}`);
  const install = `dir="$3/node_modules/${path.dirname(entry)}"
/bin/mkdir -p "$dir"
: > "$dir/cucumber.js"
`;
  const fail = `printf '%s\\n' '${discarded}' ${tail.slice(0, -1).map((line) => `'${line}'`).join(' ')}
printf '%s\\n' 'E404 fixture' >&2
exit 1
`;
  const bothPrepared = manual ? `for tool in cucumber quint; do
  [ -f "testdata/tools/$tool/package.json" ] && [ -f "testdata/tools/$tool/package-lock.json" ] || exit 11
done
` : '';
  put(f.fakeNpm, `#!/bin/sh
set -eu
printf '%s\\n' "$*" >> "$NPM_FIXTURE_RECORD"
[ "$#" = 3 ] && [ "$1" = ci ] && [ "$2" = --prefix ] || exit 9
[ -f "$3/package.json" ] && [ -f "$3/package-lock.json" ] || exit 10
${bothPrepared}${mode === 'slow' ? '/bin/sleep 1\n' : ''}${mode === 'failing' ? fail : install}`, 0o755);
}

async function callers(f, count) {
  const bin = await build();
  const waiting = [];
  const ready = (stdin) => {
    waiting.push(stdin);
    if (waiting.length === count) for (const pipe of waiting) pipe.end();
  };
  const results = await Promise.allSettled(Array.from({ length: count }, () =>
    call(bin, ['-test.v', '-test.run', '^TestAskCucumber$'], f.opts, ready)));
  return results.map((r) => {
    if (r.status === 'rejected') throw r.reason;
    return r.value;
  });
}

function summary(r) {
  return `${r.label} exited ${r.code}: ${r.output}`;
}

function expectReturned(f, results) {
  for (const r of results) {
    assert.equal(r.code, 0, summary(r));
    assert.deepEqual(r.output.split('\n').filter((line) => line.startsWith('CUCUMBER=')),
      [`CUCUMBER=${f.modules}`], summary(r));
  }
}

function expectPins(f) {
  assert.ok(fs.statSync(f.entryFile, { throwIfNoEntry: false })?.isFile(), 'Cucumber entry script is missing');
  for (const name of pins) {
    const file = path.join(f.prefix, name);
    assert.ok(fs.statSync(file, { throwIfNoEntry: false })?.isFile() &&
      fs.readFileSync(file).equals(fs.readFileSync(path.join(repo, relPrefix, name))),
    `${name} does not match the embedded pin`);
  }
}

function expectRecord(f, template) {
  const line = template.replace('<root>/testdata/tools/cucumber', f.prefix);
  const record = fs.existsSync(f.record) ? fs.readFileSync(f.record, 'utf8') : null;
  assert.equal(record, `${line}\n`, 'npm must record exactly one invocation with the fixture prefix');
}

function expectNoNpm(f) {
  assert.equal(fs.existsSync(f.record), false, 'npm must not be invoked');
}

function expectFailure(f, r, remedy, details) {
  assert.equal(r.code, 1, summary(r));
  assert.ok(!/^CUCUMBER=/m.test(r.output), summary(r));
  for (const part of [`npm ci --prefix ${f.prefix}`, remedy]) {
    assert.equal(r.output.split(part).length - 1, 1, `expected one occurrence of ${part}: ${summary(r)}`);
  }
  for (const part of details) {
    assert.ok(r.output.includes(part), `missing ${part}: ${summary(r)}`);
  }
}

function expectTail(r) {
  const seen = r.output.split('\n').map((line) => line.trim())
    .filter((line) => line === discarded || line.startsWith('fixture tail line ') || line === 'E404 fixture');
  assert.deepEqual(seen, tail, `incorrect npm output tail: ${summary(r)}`);
}

async function control(mode) {
  assert.ok(mode === 'good' || mode === 'bad', 'expected good or bad');
  const root = temp();
  try {
    const f = fixture(root);
    expectNoNpm(f);
    for (const name of pins) put(path.join(f.prefix, name), fs.readFileSync(path.join(repo, relPrefix, name)));
    fakeNpm(f, 'successful');
    const args = ['ci', '--prefix', f.prefix];
    const template = 'ci --prefix <root>/testdata/tools/cucumber';
    assert.equal((await call(f.fakeNpm, args, f.opts)).code, 0);
    const returned = await callers(f, 2); // Real passing test output on the unchanged lookup.
    expectReturned(f, returned);
    expectPins(f);
    expectRecord(f, template);
    fakeNpm(f, 'failing');
    const npm = await call(f.fakeNpm, args, f.opts);
    assert.equal(npm.code, 1, summary(npm));
    const diagnostic = `npm ${args.join(' ')}: exit status 1\n${mode === 'good' ? npm.output.split('\n').slice(1).join('\n') : npm.output}${setup}`;
    const refusal = await call(await build(), ['-test.v', '-test.run', '^TestDiagnosticControl$'], {
      ...f.opts, env: { ...f.opts.env, CUCUMBER_FIXTURE_DIAGNOSTIC: diagnostic },
    });
    expectFailure(f, refusal, setup, ['exit status 1', 'E404 fixture']);
    if (mode === 'bad') put(path.join(f.prefix, 'package-lock.json'), 'wrong bytes');
    else fs.unlinkSync(f.record);
    const rejected = [];
    for (const [name, check] of [
      ['pins', () => expectPins(f)], ['record', () => mode === 'good' ? expectRecord({ ...f, record: goodRecord(f) }, template) : expectRecord(f, template)],
      ['skip', () => expectNoNpm(f)], ['tail', () => expectTail(refusal)],
    ]) {
      try { check(); } catch (err) {
        if (err.code !== 'ERR_ASSERTION') throw err;
        rejected.push(name);
      }
    }
    if (rejected.length) {
      console.log(`rejected: ${rejected.join(', ')}`);
      process.exitCode = 1;
    } else console.log('accepted');
  } finally {
    remove(root);
  }
}

function goodRecord(f) {
  const record = `${f.record}.good`;
  put(record, `ci --prefix ${f.prefix}\n`);
  return record;
}

if (require.main === module) {
  control(process.argv[2]).catch((err) => {
    console.error(err);
    process.exitCode = 2;
  });
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');

  Given(P + 'a fresh fixture module with KOGEN_CUCUMBER empty', function () {
    this.prereqRoot = temp();
    this.prereqFixture = fixture(this.prereqRoot);
  });
  Given(P + 'a {string} recording npm on PATH', function (mode) {
    fakeNpm(this.prereqFixture, mode);
  });
  Given(P + 'bin\\/cucumber.js is already at the expected package path', function () {
    put(this.prereqFixture.entryFile, '');
  });
  When(P + 'one caller asks for Cucumber from below the module root', async function () {
    this.prereqResults = await callers(this.prereqFixture, 1);
  });
  When(P + 'two separate callers ask for Cucumber at the same time', async function () {
    this.prereqResults = await callers(this.prereqFixture, 2);
  });
  Then(P + 'every caller succeeds and returns the fixture node_modules folder', function () {
    expectReturned(this.prereqFixture, this.prereqResults);
  });
  Then(P + 'the fixture has the Cucumber entry script and both embedded pins byte for byte', function () {
    expectPins(this.prereqFixture);
  });
  Then(P + 'the npm record is exactly one line {string}', function (line) {
    expectRecord(this.prereqFixture, line);
  });
  Then(P + 'no npm record file exists', function () {
    expectNoNpm(this.prereqFixture);
  });
  Then(P + 'the caller fails with one diagnostic naming the npm command and {string} and {string} and {string}', function (status, output, remedy) {
    expectFailure(this.prereqFixture, this.prereqResults[0], remedy, [status, output]);
  });
  Then(P + 'the diagnostic keeps exactly the last 20 npm output lines in order', function () {
    expectTail(this.prereqResults[0]);
  });
  Then(P + 'the caller fails with one diagnostic naming the npm command and the PATH problem and {string}', function (remedy) {
    expectFailure(this.prereqFixture, this.prereqResults[0], remedy, ['PATH']);
  });
  Given(P + 'a {string} recording npm for manual setup', function (mode) {
    fakeNpm(this.prereqFixture, mode, true);
  });
  When(P + 'setup-tools runs in the fixture module root', async function () {
    const f = this.prereqFixture;
    this.prereqSetup = await call(await buildSetup(), [], { ...f.opts, cwd: f.root });
  });
  Then(P + 'setup-tools succeeds', function () {
    assert.equal(this.prereqSetup.code, 0, summary(this.prereqSetup));
  });
  Then(P + 'the Cucumber and Quint pins match their embedded bytes', function () {
    for (const tool of ['cucumber', 'quint']) {
      for (const name of pins) {
        const rel = path.join('testdata', 'tools', tool, name);
        const file = path.join(this.prereqFixture.root, rel);
        assert.ok(fs.statSync(file, { throwIfNoEntry: false })?.isFile() &&
          fs.readFileSync(file).equals(fs.readFileSync(path.join(repo, rel))), `${rel} does not match the embedded pin`);
      }
    }
  });
  Then(P + 'the manual npm record is exactly these lines in order', function (table) {
    const record = this.prereqFixture.record;
    assert.equal(fs.existsSync(record) ? fs.readFileSync(record, 'utf8') : null,
      table.raw().map(([line]) => line + '\n').join(''), 'manual npm invocations must match the expected lines');
  });
  Then(P + 'setup-tools exits 1 and keeps the npm output on its original streams', function () {
    const r = this.prereqSetup;
    assert.equal(r.code, 1, summary(r));
    assert.ok(r.stdout.includes(tail[0]) && !r.stderr.includes(tail[0]), summary(r));
    assert.ok(r.stderr.includes('E404 fixture') && !r.stdout.includes('E404 fixture'), summary(r));
    assert.ok(r.stderr.includes('setup-tools: npm ci --prefix testdata/tools/cucumber failed: exit status 1'), summary(r));
  });
  After(function () {
    if (this.prereqRoot) remove(this.prereqRoot);
  });
}
