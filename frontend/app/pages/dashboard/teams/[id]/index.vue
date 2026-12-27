<template>
  <div v-if="team" class="team-page">
    <Teleport to="#navbar-title">{{ t('teams.overview.title') }}</Teleport>
    <Teleport to="#navbar-bottom"><NodeTeamNavbar :team-id="teamId" /></Teleport>
    <section class="team-hero">
      <div class="team-ident">
        <div class="team-avatar" :class="getAppAccent(team.color as number, true)">
          <img v-if="team.thumbnail" :src="team.thumbnail" :alt="team.name" class="team-thumbnail" />
          <Icon v-else :name="resolveIcon(team)" display="xxl" />
        </div>
        <div class="team-copy">
          <p class="eyebrow">{{ t('teams.overview.team') }}</p>
          <h1>{{ team.name }}</h1>
          <p class="description">{{ team.description || t('teams.noDescription') }}</p>
          <div class="meta-row">
            <span class="meta-chip">{{ directChildren.length }} {{ t('teams.overview.directItems', directChildren.length) }}</span>
            <span class="meta-chip">{{ allItems.length }} {{ t('teams.overview.totalNodes', allItems.length) }}</span>
            <span class="meta-chip">Updated {{ shortDate(team.updated_timestamp) }}</span>
          </div>
        </div>
      </div>

      <div class="team-actions">
        <AppButton type="primary" @click="openCreateWorkspace">{{ t('nodes.container.newWorkspace') }}</AppButton>
        <AppButton type="secondary" @click="openCreateCategory"> {{ t('nodes.container.newCategory') }}</AppButton>
        <NuxtLink :to="`/dashboard/docs/new?parent_id=${team.id}`">
          <AppButton type="secondary">{{ t('dashboard.actions.newDocument') }}</AppButton>
        </NuxtLink>
        <AppButton v-if="userStore.user?.id === team.user_id" type="danger" @click="openDelete">{{ t('teams.actions.delete') }}</AppButton>
        <AppButton v-else type="danger" @click="openRemoveShareModal">{{ t('teams.actions.leave') }}</AppButton>
      </div>
    </section>

    <section class="content">
      <AppBtnIcon icon="edit" style="position: absolute; top: 1rem; inset-inline-end: 1rem" @click="router.push(editLink)" />
      <NodeDocumentContentCompiled v-if="team.content_compiled" :node="team" />
      <NoContent v-else :title="t('teams.overview.homepageNoContentTitle')" :description="t('teams.overview.homepageNoContent')">
        <NuxtLink :to="editLink">
          <AppButton type="link">{{ t('teams.actions.addContent') }}</AppButton>
        </NuxtLink>
      </NoContent>
    </section>
  </div>
</template>

<script setup lang="ts">
import NodeDeleteModal from '~/components/Node/Modals/Delete.vue';
import CreateCategoryModal from '~/components/Node/Modals/CreateCategory.vue';
import RemoveSharedNode from '~/components/Node/Modals/RemoveShared.vue';
import { resolveIcon } from '~/helpers/node';
import type { Node } from '~/stores';

definePageMeta({ breadcrumb: { i18n: 'teams.overview.title' } });

const nodesStore = useNodesStore();
const userStore = useUserStore();

const route = useRoute();
const modals = useModal();
const router = useRouter();
const { shortDate } = useDateFormatters();
const { getAppAccent } = useAppColors();
const { t } = useI18nT();

const teamId = route.params.id as string;
const team = ref<Node | undefined>();

watchEffect(() => {
  team.value = nodesStore.getById(teamId);
  if (team.value && team.value.partial) {
    nodesStore
      .fetch({ id: teamId })
      .then(fetched => (team.value = fetched))
      .catch(() => {});
  }
});

const allItems = computed(() =>
  team.value
    ? nodesStore.nodes
        .getChildrenIds(team.value.id)
        .map(id => nodesStore.getById(id)!)
        .filter(item => item.id !== team.value?.id)
    : [],
);
const editLink = computed(() => (team.value ? `/dashboard/docs/edit/${team.value.id}?redirect=/dashboard/teams/${team.value.id}` : ''));
const directChildren = computed(() => (team.value ? nodesStore.nodes.getChildrenIds(team.value.id).map(id => nodesStore.getById(id)) : []));

const openCreateWorkspace = () => modals.add(new Modal(shallowRef(CreateCategoryModal), { props: { role: 1, parentId: teamId } }));
const openCreateCategory = () => modals.add(new Modal(shallowRef(CreateCategoryModal), { props: { role: 2, parentId: teamId } }));
const openDelete = () => team.value && modals.add(new Modal(shallowRef(NodeDeleteModal), { props: { node: team.value, redirectTo: '/dashboard/teams' } }));
const openRemoveShareModal = () => modals.add(new Modal(shallowRef(RemoveSharedNode), { props: { nodeId: team.value?.id }, size: 'small' }));

// Shortcuts
function handleKeydown(event: KeyboardEvent) {
  if (event.key !== 'Delete') return;
  // Deleting is only offered to the team owner (others get "leave" instead).
  if (userStore.user?.id !== team.value?.user_id) return;
  event.preventDefault();
  openDelete();
}

onMounted(() => {
  document.addEventListener('keydown', handleKeydown);
});

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeydown);
});
</script>

<style scoped lang="scss">
.team-page {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  margin: 1rem;
}

.team-hero {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1.5rem;
  padding: 1.5rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-xl);
  background:
    radial-gradient(circle at top right, color-mix(in srgb, var(--primary) 20%, transparent), transparent 28%),
    linear-gradient(135deg, var(--surface-base), var(--surface-raised));
  box-shadow: var(--shadow-sm);
}

.team-ident {
  display: flex;
  flex: 1;
  align-items: flex-start;
  gap: 1rem;
}

.team-avatar {
  display: grid;
  flex: none;
  width: 96px;
  height: 96px;
  border-radius: 28px;
  overflow: hidden;
  place-items: center;
}

.team-thumbnail {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.eyebrow {
  margin: 0 0 0.25rem;
  font-size: 0.78rem;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 0.18em;
}

h1 {
  margin: 0;
  font-size: clamp(2rem, 4vw, 3.2rem);
}

.description {
  max-width: 70ch;
  margin: 0.5rem 0 0.9rem;
  color: var(--text-secondary);
}

.meta-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.meta-chip {
  padding: 0.45rem 0.75rem;
  border-radius: 999px;
  font-size: 0.84rem;
  font-weight: 600;
  color: var(--text-secondary);
  background: var(--surface-overlay);
}

.team-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 0.75rem;
}

.content {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  width: 100%;
  padding: 1.5rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
}

@media screen and (width <= 700px) {
  .team-ident {
    flex-direction: column;
  }

  .team-actions {
    justify-content: flex-start;
  }
}
</style>
