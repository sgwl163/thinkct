import { ref, shallowRef, watch } from 'vue';

// Each panel owns its request lifetime, including permission changes and drawer close.
export function useJobQuery<P, T>(
  params: () => P | undefined,
  request: (params: P) => Promise<T>,
  keepPrevious = false
) {
  const data = shallowRef<T>();
  const loading = ref(false);
  const error = ref('');
  const revision = ref(0);

  watch(
    [params, revision],
    async ([input], _, onCleanup) => {
      let current = true;
      onCleanup(() => {
        current = false;
      });
      if (!keepPrevious || input === undefined) data.value = undefined;
      error.value = '';
      loading.value = input !== undefined;
      if (input === undefined) return;
      try {
        const result = await request(input);
        if (current) data.value = result;
      } catch (cause) {
        if (current) error.value = cause instanceof Error ? cause.message : '加载失败，请重试';
      } finally {
        if (current) loading.value = false;
      }
    },
    { immediate: true }
  );

  return { data, loading, error, reload: () => revision.value++ };
}
