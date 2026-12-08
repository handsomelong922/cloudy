'use strict';
const {test} = require('node:test');
const assert = require('node:assert/strict');
const {normalizedRequest, ALLOWED_SOURCES} = require('./bridge');

test('converts Cloudy track metadata', () => {
 const r=normalizedRequest({id:123,name:'A',duration:240000,artists:[{id:7,name:'B'}],
 album:{id:8,name:'C'},sources:['kugou','kugou','unknown','kuwo']});
 assert.deepEqual(r.sources,['kugou','kuwo']);
 assert.deepEqual(r.track.artists,[{id:'7',name:'B'}]);
 assert.equal(r.track.album.name,'C');
 assert.equal(r.track.duration,240000);
});
test('defaults to sources needing no separate tools or credentials', () => {
 assert.deepEqual(normalizedRequest({id:1,name:'A'}).sources,ALLOWED_SOURCES);
});
test('rejects malformed metadata and unsupported-only sources', () => {
 assert.throws(()=>normalizedRequest({id:-1,name:'A'}));
 assert.throws(()=>normalizedRequest({id:1,name:'  '}));
 assert.throws(()=>normalizedRequest({id:1,name:'A',sources:['ytdlp']}));
});
