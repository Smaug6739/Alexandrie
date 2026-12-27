<template>
  <div :class="{ 'sidebar-mask': isMobile && isOpened }" />
  <Resizable>
    <Dock v-if="!isMobile && viewDock" />
    <div class="sidebar" :class="{ compact: compactMode }">
      <section class="header">
        <span class="name">
          <IconApp />
          <NuxtLink class="home-link" to="/dashboard">Alexandrie</NuxtLink>
        </span>
        <IconClose class="btn" />
      </section>
      <input v-model="filter" type="text" :placeholder="t('components.sidebar.searchPlaceholder')" />

      <div v-if="userStore.user" class="user">
        <UserAvatar :user="userStore.user" />
        <div class="details">
          <NuxtLink to="/dashboard/settings?p=profile">
            <div>{{ userStore.user.username }}</div>
            <div class="email">{{ userStore.user.email }}</div>
          </NuxtLink>
          <div class="icons">
            <NuxtLink :to="{ path: '/dashboard/docs/new', query: { parent_id: workspaceId ?? 'root' } }" class="nav-item" @click="onClick">
              <Icon name="add_file" />
              <p class="hint-tooltip">{{ t('components.sidebar.newDoc') }}</p>
            </NuxtLink>
            <NuxtLink class="nav-item" @click="newCategory">
              <Icon name="add_folder" />
              <p class="hint-tooltip">{{ t('components.sidebar.newCategory') }}</p>
            </NuxtLink>
            <NuxtLink v-if="!nodesTree.isAllCollapsed()" class="nav-item" @click.stop="nodesTree.collapseAll">
              <Icon name="collapse" />
              <p class="hint-tooltip">{{ t('components.sidebar.closeAll') }}</p>
            </NuxtLink>
            <NuxtLink v-else class="nav-item" @click.stop="nodesTree.expandAll">
              <Icon name="arrow-expand" />
              <p class="hint-tooltip">{{ t('components.sidebar.openAll') }}</p>
            </NuxtLink>
            <NuxtLink class="nav-item" @click="toggleDock">
              <Icon name="dock" />
              <p class="hint-tooltip">{{ t('components.sidebar.toggleDock') }}</p>
            </NuxtLink>
          </div>
        </div>
      </div>
      <SidebarWorkspaces :workspaces="workspaces" :teams="teams" />
      <CollapseItem v-for="item in navigationItems(sidebarItemsPrefs)" :key="item.id" :item="item" :root="true" />
      <hr style="width: 100%; margin: 5px 0" />

      <template v-if="tree.length">
        <CollapseItem v-for="item in tree" :key="item.id" :item="item" :root="true" />
      </template>
      <template v-else>
        <SidebarSkeleton :is-loading="isLoading" />
      </template>
    </div>
  </Resizable>
</template>

<script setup lang="ts">
import { navigationItems, type Workspace } from './helpers';
import { filterTreeByLabel } from '~/helpers/TreeBuilder';
import NewCategoryModal from '~/components/Node/Modals/CreateCategory.vue';
import SidebarSkeleton from './SidebarSkeleton.vue';
import Dock from './Dock.vue';
import CollapseItem from './CollapseItem.vue';
import SidebarWorkspaces from './SidebarWorkspaces.vue';
import Resizable from './Resizable.vue';
import IconClose from './IconClose.vue';

const nodesStore = useNodesStore();
const preferences = usePreferencesStore();
const userStore = useUserStore();
const { t } = useI18nT();

const nodesTree = useNodesTree();
const { isOpened, hasSidebar, filtered, workspaceId } = useSidebar();
const { isMobile } = useDevice();
const modals = useModal();

const viewDock = preferences.get('view_dock');
const compactMode = preferences.get('compactMode');
const sidebarItemsPrefs = preferences.get('sidebarItems');

const filter = ref<string>('');

const teams: ComputedRef<Workspace[]> = computed(() => [...nodesStore.teams.map(c => ({ text: c.name, value: c.id, meta: c, children: [] }))]);
const workspaces = computed(() => {
  const items = [];
  for (const workspace of nodesStore.workspaces) {
    const parentTeam = teams.value.find(t => t.value === workspace.parent_id);
    if (parentTeam) {
      parentTeam.children!.push({ text: workspace.name, value: workspace.id, meta: workspace });
      continue;
    }
    items.push({ text: workspace.name, value: workspace.id, meta: workspace });
  }
  return items;
});
const isLoading = computed(() => nodesStore.isFetching);
const tree = computed(() => {
  if (!filter.value.trim()) return filtered.value;
  return filterTreeByLabel(filtered.value, filter.value);
});

// Actions
const toggleDock = () => preferences.set('view_dock', !preferences.get('view_dock').value);

const handleClickOutside = (e: MouseEvent) => {
  if (isOpened.value && e.target && !(e.target as Element).closest('.sidebar') && !(e.target as Element).closest('.open-sidebar')) isOpened.value = false;
};
const newCategory = () => modals.add(new Modal(shallowRef(NewCategoryModal), { props: { role: 2 } }));

const onClick = () => {
  if (isMobile.value) isOpened.value = false;
};

onMounted(() => {
  hasSidebar.value = true;
  if (isMobile.value) return document.addEventListener('click', handleClickOutside);
  // ELSE: Desktop
  isOpened.value = true;
});
onBeforeUnmount(() => {
  hasSidebar.value = false;
  document.removeEventListener('click', handleClickOutside);
});
</script>

<style scoped lang="scss">
.sidebar {
  width: 100%;
  max-height: 100%;
  font-family: $font-ui;
  background: var(--surface-base);
  backdrop-filter: var(--backdrop-blur) var(--backdrop-saturate);
  overflow-y: auto;
  padding-block: 0.5rem;
  padding-inline: 0.5rem 0.2rem;
  scrollbar-gutter: stable;

  &::-webkit-scrollbar-thumb {
    background: transparent;
  }
}

.home-link {
  font-family: Arial;
  font-size: 19px;
  font-weight: 600;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 50px;

  .btn {
    width: 30px;
    cursor: pointer;
    fill: var(--text-body);
  }

  .name {
    display: flex;
    align-items: center;
    font-size: 1rem;
    font-weight: 400;
  }
}

.nav-item:hover .hint-tooltip {
  opacity: 1;
  visibility: visible;
}

.icons {
  position: relative;
  display: flex;
  height: fit-content;

  a {
    padding: 2px;
    border-radius: 25%;

    &:hover {
      background: var(--selection-color);
    }
  }
}

input {
  height: 30px;
  margin: 3px 0;
  border: none;
  background-color: var(--surface-raised);
  background-image: url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" fill="%235b5967" height="24" viewBox="0 -960 960 960" width="22"><path d="M784-120 532-372q-30 24-69 38t-83 14q-109 0-184.5-75.5T120-580q0-109 75.5-184.5T380-840q109 0 184.5 75.5T640-580q0 44-14 83t-38 69l252 252-56 56ZM380-400q75 0 127.5-52.5T560-580q0-75-52.5-127.5T380-760q-75 0-127.5 52.5T200-580q0 75 52.5 127.5T380-400Z"/></svg>');
  background-repeat: no-repeat;
  background-position: left 5px top 50%;
  outline: none;
  transition: background-color $transition-base;
  padding-inline-start: 30px;
}

.user {
  display: flex;
  align-items: center;
  margin: 4px 0 0;
  margin-inline-start: 5px;

  .details {
    display: flex;
    justify-content: space-between;
    width: 100%;
    font-size: 0.85rem;
    margin-inline-start: 5px;
  }

  .email {
    font-size: 0.7rem;
    color: var(--text-secondary);
  }
}

.compact:deep(.item) {
  margin: 0;
  padding: 0.5px 8px;
  font-size: 14px;
}

.sidebar-mask {
  position: fixed;
  top: 0;
  z-index: 50;
  display: flex;
  width: 100vw;
  height: 100vh;
  background-color: var(--overlay-backdrop);
  inset-inline-start: 0;
}

[dir='rtl'] input {
  background-position: right 5px top 50%;
}
</style>
