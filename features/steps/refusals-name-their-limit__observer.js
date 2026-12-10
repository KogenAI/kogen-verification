'use strict';
const fs = require('node:fs');
function check(report) {
  const text = report && report.refusal;
  if (typeof text !== 'string' || !/\bprobe\b/i.test(text)) throw new Error('missing probe limit');
  if (!/(?:\b300[- ]?(?:seconds?|s)\b|\b5[- ]?(?:minutes?|m)\b)/i.test(text)) throw new Error('missing limit value');
}
module.exports = { check };
if (require.main === module) {
  try { check(JSON.parse(fs.readFileSync(process.argv[2], 'utf8'))); console.log('accepted'); }
  catch (e) { console.log(e.message); process.exitCode = 1; }
}
