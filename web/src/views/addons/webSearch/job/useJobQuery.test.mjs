import assert from 'node:assert/strict';
import test from 'node:test';
import { effectScope, nextTick, ref } from 'vue';
import { useJobQuery } from './useJobQuery.ts';

function setup(t, initial, keepPrevious = false) {
  const params = ref(initial);
  const requests = [];
  const scope = effectScope();
  t.after(() => scope.stop());
  const state = scope.run(() =>
    useJobQuery(
      () => params.value,
      (input) => {
        const pending = Promise.withResolvers();
        requests.push({ input, ...pending });
        return pending.promise;
      },
      keepPrevious
    )
  );
  return { params, requests, ...state };
}

test('no request without permission or selection, closing drops late results', async (t) => {
  const { params, requests, data, loading, reload } = setup(t);
  reload();
  await nextTick();
  assert.equal(requests.length, 0);
  params.value = { id: 7, page: 1, pageSize: 10 };
  await nextTick();
  assert.equal(requests.length, 1);
  assert.equal(loading.value, true);
  params.value = undefined;
  await nextTick();
  requests[0].resolve({ record: { id: 7 } });
  await nextTick();
  assert.equal(data.value, undefined);
  assert.equal(loading.value, false);
});

test('history keeps the selected record while paging and clears it on close', async (t) => {
  const { params, requests, data, error } = setup(t, { id: 9, page: 1 }, true);
  requests[0].resolve({ record: { id: 9 }, document: null, history: { page: 1 } });
  await nextTick();
  params.value = { id: 9, page: 2 };
  await nextTick();
  assert.equal(data.value.record.id, 9);
  requests[1].reject(new Error('page failed'));
  await nextTick();
  assert.equal(error.value, 'page failed');
  assert.equal(data.value.history.page, 1);
  params.value = undefined;
  await nextTick();
  assert.equal(data.value, undefined);
  assert.equal(error.value, '');
});

test('initial load, page changes and refresh ignore stale success and failure', async (t) => {
  const { params, requests, data, loading, error, reload } = setup(t, { page: 1, pageSize: 10 });
  assert.deepEqual(requests[0].input, { page: 1, pageSize: 10 });
  params.value = { page: 2, pageSize: 10 };
  await nextTick();
  reload();
  await nextTick();
  requests[1].reject(new Error('stale'));
  await nextTick();
  assert.equal(loading.value, true);
  assert.equal(error.value, '');
  requests[2].resolve({ list: [11], totalCount: 11 });
  await nextTick();
  requests[0].resolve({ list: [1], totalCount: 1 });
  await nextTick();
  assert.deepEqual(data.value, { list: [11], totalCount: 11 });
  assert.equal(loading.value, false);
});
