import assert from 'node:assert/strict';
import { test } from 'node:test';
import { groupSearchAds } from '../src/router/search-ads.ts';

const path = '/addons/webSearch';
const pages = [
  'overview',
  'applications',
  'advertisers',
  'campaigns',
  'keywords',
  'reports',
  'settings',
];
const page = (key, hidden = false) => ({
  path: key,
  name: `addons_webSearch_${key}`,
  component: `${path}/${key}/index`,
  meta: { title: key, type: 2, hidden, permissions: `/webSearch/${key}/list` },
});
const root = (children) => ({
  path,
  name: 'addons_webSearch',
  component: 'LAYOUT',
  meta: { type: 1, title: '搜索引擎' },
  children,
});

test('only authorized pages move, retaining URLs and permissions for every role subset', () => {
  for (let mask = 0; mask < 128; mask++) {
    const allowed = pages.filter((_, bit) => mask & (1 << bit));
    const input = [root([page('site'), ...allowed.map((key) => page(`ads/${key}`)).reverse()])];
    const original = structuredClone(input);
    const result = groupSearchAds(input);
    assert.deepEqual(input, original);
    assert.deepEqual(groupSearchAds(result), result);
    assert.deepEqual(result[0].children[0], page('site'));
    assert.equal(result.length, 1);
    assert.equal(result[0].children.length, allowed.length ? 2 : 1);
    if (!allowed.length) continue;
    const ads = result[0].children[1];
    assert.equal(ads.meta.title, '广告推广');
    assert.equal(ads.redirect, `${path}/ads/${allowed[0]}`);
    assert.deepEqual(
      ads.children.map((child) => child.path),
      allowed
    );
    for (const child of ads.children) {
      const old = page(`ads/${child.path}`);
      assert.equal(`${result[0].path}/${ads.path}/${child.path}`, `${path}/${old.path}`);
      assert.deepEqual(child, { ...old, path: child.path });
    }
  }
});

test('ads-only roles skip hidden pages and retain the search root', () => {
  const hidden = page('ads/overview', true);
  const result = groupSearchAds([root([hidden, page('ads/reports')])]);
  assert.equal(result.length, 1);
  assert.equal(result[0].meta.title, '搜索引擎');
  assert.equal(result[0].children[0].redirect, `${path}/ads/reports`);
  assert.equal(groupSearchAds([root([hidden])])[0].children[0].meta.hidden, true);
});

test('official stays directly under search with independent permissions and no ads dependency', () => {
  const official = page('official');
  for (const ads of [[], [page('ads/advertisers')], pages.map((key) => page('ads/' + key))]) {
    const [search] = groupSearchAds([root([...ads, official])]);
    assert.deepEqual(search.children[0], official);
    assert.equal(search.children[0].meta.permissions, '/webSearch/official/list');
    assert.equal(search.children.length, ads.length ? 2 : 1);
    if (ads.length)
      assert.deepEqual(search.children[1], groupSearchAds([root(ads)])[0].children[0]);
  }
});
