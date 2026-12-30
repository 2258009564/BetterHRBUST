import assert from 'node:assert/strict';
import {test} from 'node:test';

test('userscript storage confirms writes and rejects failed GM persistence', async () => {
  const values=new Map();
  let behavior='ok';
  globalThis.GM_getValue=(key,fallback)=>values.get(key)??fallback;
  globalThis.GM_setValue=(key,value)=>{
    if(behavior==='throw')throw Error('forced GM error');
    if(behavior==='ok')values.set(key,value);
  };
  globalThis.GM_deleteValue=key=>{if(behavior==='ok')values.delete(key)};
  const {storageGetItemStrict,storageSetItemChecked,storageRemoveItemChecked}=
    await import('../src/services/storage.js?portable-gm-test');
  const key='better_hrbust_cache_timetable_custom';
  storageSetItemChecked(key,'[{"example":1}]');
  assert.equal(storageGetItemStrict(key),'[{"example":1}]');
  behavior='ignore';
  assert.throws(()=>storageSetItemChecked(key,'[{"example":2}]'),/未能保存/);
  assert.throws(()=>storageRemoveItemChecked(key),/未能保存/);
  assert.equal(storageGetItemStrict(key),'[{"example":1}]');
  behavior='throw';
  assert.throws(()=>storageSetItemChecked(key,'[{"example":3}]'),/forced GM error/);
  behavior='ok';
  storageRemoveItemChecked(key);
  assert.equal(storageGetItemStrict(key),null);
});
