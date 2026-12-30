import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { encodeBackup, decodeBackup, planCourseImport, MAX_BYTES } from '../src/utils/portableBackup.js';
const fixture=JSON.parse(readFileSync(new URL('../../shared/testdata/portable-backup.json',import.meta.url),'utf8'));
for(const c of fixture.cases) test(c.name,()=>{
 if(!c.ok){assert.throws(()=>decodeBackup(c.raw));return;}
 const file=decodeBackup(c.raw);
 assert.deepEqual(decodeBackup(encodeBackup(file)),file);
 if(c.name==='complete'){
  assert.deepEqual(planCourseImport(file,fixture.currentTerm,fixture.existing),{added:fixture.add,duplicates:fixture.duplicates});
  assert.throws(()=>planCourseImport(file,'2027-1',[]));
  assert.equal(planCourseImport(file,fixture.currentTerm,[...fixture.existing,...fixture.add]).added.length,0);
 }
});
test('size bound',()=>assert.throws(()=>decodeBackup(' '.repeat(MAX_BYTES+1))));
