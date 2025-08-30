import test from 'node:test';
import assert from 'node:assert/strict';
import '../src/app.js';

test('POST /v1/estadisticas OK', async () => {
  const payload = JSON.stringify({ Q:[[1,0],[0,1]], R:[[1,2],[0,3]] });
  const res = await fetch('http://localhost:3000/v1/estadisticas', {
    method:'POST', headers:{'Content-Type':'application/json','Authorization':'Bearer devtoken123456'}, body: payload
  });
  assert.equal(res.status, 200);
  const body = await res.json();
  assert.ok('average' in body);
});
