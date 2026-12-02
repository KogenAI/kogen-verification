'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const exec = require('node:util').promisify(require('node:child_process').execFile);
const prefix = 'verify-clean-private-probe-modules: ';
let build;
function binary() {
  if (!build) build = (async () => {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'home-test-build-'));
    process.once('exit', () => fs.rmSync(dir, {recursive:true, force:true}));
    const bin = path.join(dir, 'driver');
    await exec('go', ['build', '-o', bin, './features/steps/verify-clean-private-probe-modules__driver']);
    return bin;
  })();
  return build;
}
function removeFixture(dir) {
  if (fs.lstatSync(dir).isDirectory()) {
    fs.chmodSync(dir, 0o700);
    for (const entry of fs.readdirSync(dir)) removeFixture(path.join(dir, entry));
    fs.rmdirSync(dir);
  } else fs.unlinkSync(dir);
}
function mode(p) { return fs.lstatSync(p).mode & 0o777; }
async function run(status, cleanup) {
  const bin = await binary();
  const base = fs.mkdtempSync(path.join(os.tmpdir(), 'home-test-'));
  const dirs = ['repo', 'tmp', 'cache'].map(n => path.join(base,n));
  const [root, tmp, cache] = dirs;
  try {
    dirs.forEach(d => fs.mkdirSync(d));
    fs.writeFileSync(path.join(root,'input'), 'before');
    const sentinel = path.join(cache, 'keep');
    fs.writeFileSync(sentinel, 'caller'); fs.chmodSync(sentinel, 0o444); fs.chmodSync(cache, 0o555);
    const script = `set -eu
parent=$(dirname "$HOME")
printf %s "$HOME" > "$parent/observed-home"
m="$HOME/go/pkg/mod/example.org/m@v1.0.0"
mkdir -p "$m"
printf generated > "$m/generated"
ln -s "$GOMODCACHE" "$m/cache"
chmod 0555 "$m"
printf after > input
${cleanup === 'denied' ? 'chmod 0555 "$parent"' : ':'}
echo 'command complete'
exit ${status}`;
    const {stdout} = await exec(bin,[root,script],{env:{...process.env,TMPDIR:tmp,GOMODCACHE:cache}});
    const r = JSON.parse(stdout);
    const home = fs.readFileSync(path.join(tmp,'observed-home'),'utf8');
    assert.equal(path.dirname(home),tmp);
    const exists = fs.lstatSync(home,{throwIfNoEntry:false}) !== undefined;
    return {...r,home,exists,cache:[fs.readdirSync(cache),mode(cache),fs.readFileSync(sentinel,'utf8'),mode(sentinel)]};
  } finally { removeFixture(base); }
}
function result(r, status, line, input) {
  assert.equal(r.Trace.AtSweep, 'generated', 'generated file must survive through process settlement');
  assert.equal(r.Trace.SweepMode, 0o555);
  assert.equal(r.Result.status,status); assert.equal(r.Result.timed_out,false);
  assert.equal(r.Result.output,line+'\n'); assert.deepEqual(r.Result.input_changes,[input]);
}
function removed(r) {
  assert.deepEqual(r.cache,[['keep'],0o555,'caller',0o444]);
  assert.equal(r.exists,false,'owned home remains: '+r.home);
}
function diagnostic(r) {
  assert.deepEqual(r.cache,[['keep'],0o555,'caller',0o444]);
  assert.equal(r.exists,true,'fixture did not deny final removal (requires ordinary user permissions)');
  assert.ok(r.Trace.Events.some(event => {
    const values = Object.values(event).filter(v => typeof v === 'string');
    const text = values.join(' ');
    const exactPath = values.some(v => v === r.home || v.split(r.home).slice(1).some(after => /^(?:$|[:\s"'])/.test(after)));
    return exactPath && /permission denied|operation not permitted|eacces|eperm/i.test(text);
  }), 'missing probe diagnostic for '+r.home+' and permission failure');
}
if (require.main === module) {
  const h = '/fixture/home';
  const sample = {Trace:{AtSweep:'generated',SweepMode:0o555,Events:[{path:h,error:'permission denied'}]},Result:{status:23,timed_out:false,output:'command complete\n',input_changes:['input']},home:h,exists:false,cache:[['keep'],0o555,'caller',0o444]};
  const check = r => result(r,23,'command complete','input');
  if (process.argv[2] === 'good') { check(sample); removed(sample); diagnostic({...sample,exists:true}); console.log('accepted'); }
  else if (process.argv[2] === 'bad') {
    for (const delta of [{status:0},{timed_out:true},{output:''},{input_changes:[]}]) assert.throws(()=>check({...sample,Result:{...sample.Result,...delta}}));
    for (const delta of [{AtSweep:''},{SweepMode:0o755}]) assert.throws(()=>check({...sample,Trace:{...sample.Trace,...delta}}));
    assert.throws(()=>removed({...sample,exists:true})); assert.throws(()=>removed({...sample,cache:[['keep'],0o755,'caller',0o444]}));
    for (const event of [{},{path:h},{path:'/other',error:'permission denied'},{path:h+'-other',error:'permission denied'}]) assert.throws(()=>diagnostic({...sample,exists:true,Trace:{Events:[event]}}));
    console.log('rejected'); process.exitCode=1;
  } else throw Error('unknown control');
} else {
  const {When,Then} = require('@cucumber/cucumber');
  When(prefix+'a probe leaves a 0555 module and exits {int} with cleanup {word}',async function(status,cleanup){this.record=await run(status,cleanup);});
  Then(prefix+'its settled result retains exit {int}, output {string} and changed input {string}',function(status,line,input){result(this.record,status,line,input);});
  Then(prefix+'the entire observed home is absent and the linked caller cache is untouched',function(){removed(this.record);});
  Then(prefix+'the probe log identifies the remaining home and permission failure',function(){diagnostic(this.record);});
}
