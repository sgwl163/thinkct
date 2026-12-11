<script lang="tsx">
  import { defineComponent, onBeforeMount } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { NEmpty } from 'naive-ui';
  import { PageEnum } from '@/enums/pageEnum';

  export default defineComponent({
    name: 'Redirect',
    setup() {
      const route = useRoute();
      const router = useRouter();
      onBeforeMount(() => {
        const { path, query, hash } = route;
        router.replace({
          path: path.slice(PageEnum.REDIRECT.length),
          query,
          hash,
        });
      });
      return () => <NEmpty />;
    },
  });
</script>
