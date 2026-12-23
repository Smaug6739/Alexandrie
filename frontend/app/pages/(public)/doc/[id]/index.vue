<template>
  <div style="width: 100%; padding: 1rem 0">
    <div
      v-if="!data?.error && data?.node"
      class="reader"
      :style="{
        marginRight: isOpened && hasContent ? '200px' : '0px',
        transition: 'margin $transition-medium',
      }"
    >
      <div class="doc-container">
        <NodeDocumentHeader :doc="data.node" public style="margin: 20px 0" />

        <div v-if="hasFile" class="preview">
          <object v-if="resource?.metadata?.drawio" :data="resourceURL(resource)" alt="Preview" />
          <img v-else-if="isImageFile(mimeType)" :src="resourceURL(resource)" alt="Preview" />
          <LazyPDFViewer v-else-if="isPdfFile(mimeType)" :src="resourceURL(resource)" />
          <video v-else-if="isVideoFile(mimeType)" :src="resourceURL(resource)" controls />
          <audio v-else-if="isAudioFile(mimeType)" :src="resourceURL(resource)" controls />
        </div>

        <NodeDocumentContentCompiled v-else-if="hasContent" ref="elementComponent" :node="data.node" readonly />
        <NodeTree v-if="data.children.length > 0" :nodes="data.children" :parent-id="data.node.id" />
      </div>

      <div v-if="hasContent" class="toc">
        <NodeTOC :doc="data.node" :element="element" />
      </div>
    </div>

    <div v-else-if="pending" class="reader">
      <div class="doc-container">
        <NodeDocumentSkeleton />
      </div>
    </div>

    <Error v-else :error="data?.error" />
  </div>
</template>

<script setup lang="ts">
import NodeDocumentContentCompiled from '~/components/Node/Document/ContentCompiled.vue';
import type { Node, PublicNodeResponse } from '~/stores';
import { isImageFile, isPdfFile, isVideoFile, isAudioFile } from '~/helpers/resources';

const route = useRoute();
const config = useRuntimeConfig();
const requestUrl = useRequestURL();
const { isOpened } = useSidebar();
const { resourceURL } = useApi();

const elementComponent = ref<InstanceType<typeof NodeDocumentContentCompiled>>();
const element = computed(() => elementComponent.value?.rootElement as HTMLElement | undefined);

const { data, pending } = await useAsyncData(
  `public-doc-${route.params.id}`,
  async (): Promise<{ node: Node | undefined; children: Node[]; error: null | AlexandrieError }> => {
    const documentId = route.params.id;
    if (!documentId || typeof documentId !== 'string') return { node: undefined, children: [], error: { code: 404, message: '' } };
    const request = await makeRequest(`nodes/public/${documentId}`, 'GET', {});
    if (request.status === 'success') {
      if (!request.result) return { node: undefined, children: [], error: { code: 404, message: '' } };
      const response = request.result as PublicNodeResponse;
      return {
        node: { ...response.node, shared: false, public: true, permissions: [] } as Node,
        children: response.children?.map(child => ({ ...child, shared: false, public: true }) as Node) || [],
        error: null,
      };
    }
    if (request.status === 'error' && request.message === 'Invalid parameter') return { node: undefined, children: [], error: { code: 404, message: '' } };
    return { node: undefined, children: [], error: { code: 500, message: request.message || 'An error occurred while fetching the document' } };
  },
);

/** Check if node has displayable content */
const hasContent = computed(() => !!data.value?.node?.content_compiled?.trim());
const resource = computed(() => data.value?.node);
const mimeType = computed(() => data.value?.node?.metadata?.filetype || '');
const hasFile = computed(() => data.value?.node?.role === 4);

const baseUrl = requestUrl.origin || config.public.baseUrl || '';

useSeoMeta({
  title: () => data.value?.node?.name || 'Unknown document',
  description: () => data.value?.node?.description || 'Public document published on Alexandrie, a modern Markdown-based note-taking platform.',

  ogTitle: () => data.value?.node?.name || 'Unknown document',
  ogDescription: () => data.value?.node?.description || 'Public document published on Alexandrie, a modern Markdown-based note-taking platform.',
  ogType: 'article',
  ogUrl: () => `${baseUrl}/doc/${route.params.id}`,
  ogImage: () => (data.value?.node?.thumbnail ? `${baseUrl}${data.value?.node.thumbnail}` : `${baseUrl}/og/default-data.png`),

  articlePublishedTime: () => (data.value?.node?.created_timestamp ? new Date(data.value?.node.created_timestamp).toISOString() : undefined),
  articleModifiedTime: () => (data.value?.node?.updated_timestamp ? new Date(data.value?.node.updated_timestamp).toISOString() : undefined),

  twitterCard: 'summary_large_image',
  twitterTitle: () => data.value?.node?.name || 'Unknown document',
  twitterDescription: () => data.value?.node?.description || 'Public document published on Alexandrie, a modern Markdown-based note-taking platform.',
  twitterImage: () => (data.value?.node?.thumbnail ? `${baseUrl}${data.value?.node.thumbnail}` : `${baseUrl}/og/default-data.png`),
});
</script>

<style scoped lang="scss">
.reader {
  display: grid;
  align-items: start;
  grid-template-columns: 1fr minmax(0, 800px) 1fr;
  column-gap: 20px;
}

.doc-container {
  grid-column: 2;
  margin: 0;
}

@media screen and (width >= 810px) {
  .doc-container {
    max-width: 800px;
    padding: 0 2rem;
  }
}

.toc {
  position: sticky;
  top: 1rem;
  grid-column: 3;
  width: 100%;
  max-width: 320px;
  justify-self: start;
}

@media screen and (width <= 1280px) {
  .toc {
    display: none;
  }
}
</style>
