import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';
import ts from 'typescript';
import { computed, reactive, ref, unref } from 'vue';

const source = readFileSync(new URL('./index.vue', import.meta.url), 'utf8');
const script = source.match(/<script lang="ts" setup>([\s\S]*?)<\/script>/)[1];

// 执行布局中的真实状态逻辑，仅替换浏览器和应用级依赖。
function mountLayout(savedCollapsed = false, width = 1200) {
  const mounted = [];
  const unmounted = [];
  const listeners = new Map();
  const store = reactive({
    menuSetting: { collapsed: savedCollapsed, mobileWidth: 800, menuWidth: 200 },
    getIsMobile: false,
    setIsMobile(value) {
      this.getIsMobile = value;
    },
  });
  const document = { body: { clientWidth: width } };
  const window = {
    addEventListener: (event, handler) => listeners.set(event, handler),
    removeEventListener: (event, handler) => {
      if (listeners.get(event) === handler) listeners.delete(event);
    },
  };
  const code = ts.transpileModule(
    script.replace(/^\s*import .*?;$/gm, '') +
      '\n;globalThis.state = { collapsed, mobileMenuOpen, showSideDrawder };',
    { compilerOptions: { target: ts.ScriptTarget.ES2022 } }
  ).outputText;
  const context = {
    ref,
    computed,
    unref,
    document,
    window,
    onMounted: (callback) => mounted.push(callback),
    onUnmounted: (callback) => unmounted.push(callback),
    useProjectSettingStore: () => store,
    useProjectSetting: () => ({ getMenuSetting: computed(() => store.menuSetting) }),
    useDesignSetting: () => ({}),
    useRoute: () => ({}),
    useI18nStore: () => ({ initLocale() {} }),
    useLoadingBar: () => ({ finish() {} }),
  };
  runInNewContext(code, context);
  mounted.forEach((callback) => callback());
  return {
    ...context.state,
    store,
    listeners,
    resize(nextWidth) {
      document.body.clientWidth = nextWidth;
      listeners.get('resize')?.();
    },
    unmount: () => unmounted.forEach((callback) => callback()),
  };
}

test('桌面恢复折叠偏好，缩放不改变偏好', () => {
  for (const saved of [true, false]) {
    const layout = mountLayout(saved);
    assert.equal(layout.collapsed.value, saved);
    layout.resize(1100);
    assert.equal(layout.collapsed.value, saved);
    layout.collapsed.value = !saved;
    assert.equal(layout.store.menuSetting.collapsed, !saved);
    assert.equal(mountLayout(layout.store.menuSetting.collapsed).collapsed.value, !saved);
  }
});

test('移动端同模式缩放保留抽屉，跨模式切换关闭抽屉且不覆盖桌面偏好', () => {
  const layout = mountLayout(true, 700);
  assert.equal(layout.showSideDrawder.value, false);
  layout.collapsed.value = true;
  layout.resize(750);
  assert.equal(layout.showSideDrawder.value, true);
  layout.resize(1200);
  assert.equal(layout.showSideDrawder.value, false);
  assert.equal(layout.collapsed.value, true);
  layout.resize(700);
  assert.equal(layout.showSideDrawder.value, false);
  assert.equal(layout.store.menuSetting.collapsed, true);
});

test('卸载布局后移除 resize 监听', () => {
  const layout = mountLayout();
  assert.equal(layout.listeners.has('resize'), true);
  layout.unmount();
  assert.equal(layout.listeners.has('resize'), false);
});
