import type { FormItemRule } from 'naive-ui';

interface ChannelForm {
  type: string;
  model: string;
  template: string;
  url: string;
  diyname: string;
}

export function normalizeChannelType(value: ChannelForm) {
  if (value.type === 'page') {
    value.model = '';
    value.template = value.template || 'default';
  } else if (value.type === 'link') {
    value.model = '';
    value.template = '';
  }
}

const reservedAliases = new Set([
  'auth',
  'api',
  'forum',
  'login',
  'register',
  'forgot-password',
  'user',
  'storage',
  'assets',
  'images',
  '_next',
  'testauth',
  'search',
]);

export function createChannelRules(value: ChannelForm) {
  const needsModel = value.type === 'cover' || value.type === 'list';
  return {
    listPageSize: {
      trigger: ['blur', 'change'],
      validator(_rule: FormItemRule, size: number | null) {
        if (value.type !== 'list' || size == null) return true;
        return Number.isInteger(size) && size >= 1 && size <= 100
          ? true
          : new Error('请输入 1–100 之间的整数');
      },
    },
    name: { required: true, trigger: ['blur', 'input'], message: '请输入频道名称' },
    type: { required: true, trigger: ['blur', 'change'], message: '请选择类型' },
    model: { required: needsModel, trigger: ['blur', 'change'], message: '请选择模型' },
    template: { required: needsModel, trigger: ['blur', 'input'], message: '请输入模板地址' },
    url: { required: value.type === 'link', trigger: ['blur', 'input'], message: '请输入跳转链接' },
    diyname: {
      required: value.type !== 'link',
      trigger: ['blur', 'input'],
      validator(_rule: FormItemRule, alias: string) {
        if (!alias && value.type === 'link') return true;
        if (!alias) return new Error('请输入路由别名');
        if (alias.length > 64) return new Error('路由别名不能超过64个字符');
        if (reservedAliases.has(alias)) return new Error('路由别名与系统保留路径冲突');
        if (!/^[a-z]([a-z0-9-]*[a-z0-9])?$/.test(alias)) {
          return new Error('以小写字母开头，仅含小写字母、数字和连字符，不能以连字符结尾');
        }
        return true;
      },
    },
  };
}

export function channelRoutePreview(value: Pick<ChannelForm, 'type' | 'url' | 'diyname'>) {
  return value.type === 'link' ? value.url : value.diyname ? `/${value.diyname}` : '';
}
