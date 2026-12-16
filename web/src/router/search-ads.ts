interface Item {
  name: string;
  path: string;
  component: string;
  redirect?: string;
  meta: { title: string; type: number; icon?: string; hidden?: boolean; alwaysShow?: boolean };
  children?: Item[];
}
const pages = [
  'overview',
  'applications',
  'advertisers',
  'campaigns',
  'keywords',
  'reports',
  'settings',
];
const prefix = '/addons/webSearch/ads';
const groupName = 'addons_webSearch_ads';

// Only reorganize pages returned for this role. The plugin retains menu ownership.
export function groupSearchAds(items: Item[]): Item[] {
  if (items.some((item) => item.name === groupName || item.path === prefix)) return items;
  return items.map((root): Item => {
    if (!root.children || root.meta.hidden || root.path.replace(/^\//, '') !== 'addons/webSearch')
      return root;
    const children: Item[] = [];
    const rest: Item[] = [];
    for (const child of root.children) {
      const page = pages.find(
        (key) =>
          child.component === `${prefix}/${key}/index` &&
          child.path.replace(/^\//, '') === `ads/${key}`
      );
      if (page && child.meta.type === 2) children.push({ ...child, path: page });
      else rest.push(child);
    }
    if (!children.length) return root;
    children.sort((a, b) => pages.indexOf(a.path) - pages.indexOf(b.path));
    const first = children.find((child) => !child.meta.hidden);
    const directory: Item = {
      name: groupName,
      path: 'ads',
      component: '',
      meta: {
        type: 1,
        title: '广告推广',
        icon: 'NotificationOutlined',
        alwaysShow: true,
        hidden: !first,
      },
      redirect: first && `${prefix}/${first.path}`,
      children,
    };
    return { ...root, children: [...rest, directory] };
  });
}
