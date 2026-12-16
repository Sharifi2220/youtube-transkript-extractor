'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');

// Independent synthetic model; not application source or legal advice.
function inventoryPending(state) {
  const relevant = state.accepted !== null || state.items.length !== 0 || state.assignments.length !== 0;
  const current = state.accepted !== null &&
    state.accepted.currency === state.currency &&
    state.accepted.total === state.total &&
    JSON.stringify(state.accepted.items) === JSON.stringify(state.items);
  return relevant && !current;
}
const oldGuard = state => (state.items.length > 0 || state.assignments.length > 0) && inventoryPending(state);
function sample() {
  const items = [{ key: 'demo', amount: 100000 }];
  return { items, assignments: [], currency: 'EUR', total: 100000, accepted: {items: structuredClone(items), currency: 'EUR', total: 100000} };
}
test('old guard reproduces stale total after final removal', () => {
  const s=sample(); s.items=[]; assert.equal(oldGuard(s),false); assert.equal(inventoryPending(s),true);
});
test('unchanged adopted inventory remains valid',()=>assert.equal(inventoryPending(sample()),false));
test('last assigned item removed and assignment cleaned',()=>{const s=sample();s.assignments=[];s.items=[];assert.equal(inventoryPending(s),true);});
test('currency change invalidates adopted inventory',()=>{const s=sample();s.currency='USD';assert.equal(inventoryPending(s),true);});
test('total change invalidates adopted inventory',()=>{const s=sample();s.total=42;assert.equal(inventoryPending(s),true);});
test('explicit discard and manual total allowed',()=>{const s=sample();s.items=[];s.accepted=null;assert.equal(inventoryPending(s),false);});
test('unadopted manual total allowed',()=>{const s=sample();s.items=[];s.accepted=null;s.total=500;assert.equal(inventoryPending(s),false);});
test('adding or editing inventory requires renewed acceptance',()=>{const s=sample();s.items.push({key:'new',amount:3});assert.equal(inventoryPending(s),true);});
test('unadopted inventory and orphan assignment blocked',()=>{const s=sample();s.accepted=null;assert.equal(inventoryPending(s),true);s.items=[];s.assignments=['demo'];assert.equal(inventoryPending(s),true);});
