export function isMediaUrl(url: string | null | undefined): url is string {
  if (!url?.trim()) return false;
  try {
    const { protocol } = new URL(url, 'https://localhost');
    return protocol === 'https:' || protocol === 'http:';
  } catch {
    return false;
  }
}
