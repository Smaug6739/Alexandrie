<template>
  <div :class="['component', isModal ? 'modal' : '']" @keydown.stop>
    <button class="menu-toggle" @click="menuOpen = !menuOpen">
      <Icon :name="menuOpen ? 'close' : 'menu'" />
      {{ menuOpen ? t('settings.menu.toggleClose') : t('settings.menu.toggleOpen') }}
    </button>
    <nav :class="{ open: menuOpen }">
      <span v-if="isModal">{{ t('settings.meta.accountSettings') }}</span>
      <div v-if="isModal && store.user" class="user">
        <UserAvatar :user="store.user" />
        <div>
          <div class="username">{{ store.user.username }}</div>
          <div class="email">{{ store.user.email }}</div>
        </div>
      </div>
      <template v-for="section in navSections" :key="section.title">
        <span
          >{{ section.title }} <tag v-if="section.tag" blue>{{ section.tag }}</tag></span
        >
        <template v-for="item in section.items" :key="item.label">
          <NuxtLink :class="{ active: currentPage === item.key }" @click="handleItemClick(item)">
            <span v-if="mark.hasMark(item.newId)" class="bubble" /> <Icon :name="item.icon" />{{ item.label }}
          </NuxtLink>
        </template>
      </template>
    </nav>
    <div class="content">
      <component :is="currentComponent" @close="close" />
    </div>
  </div>
</template>

<script setup lang="ts">
import ProfileView from './_views/profile.vue';
import ApparenceView from './_views/apparence.vue';
import DocumentsView from './_views/documents.vue';
import EditorView from './_views/editor.vue';
import SecurityView from './_views/security.vue';
import BackupView from './_views/backups.vue';
import ExportView from './_views/exports.vue';
import ShortcutsView from './_views/shortcuts.vue';
import SnippetsView from './_views/snippets.vue';
import MarkdownView from './_views/markdown.vue';
import AboutView from './_views/about.vue';
import AdvancedView from './_views/advanced.vue';
import OtherView from './_views/other.vue';
import StylesView from './_views/styles.vue';
import TeamsView from './_views/teams.vue';

type PageKey = keyof typeof pages;

interface NavItem {
  type?: 'page' | 'link' | 'action';
  key?: PageKey;
  label: string;
  icon: string;
  to?: string;
  action?: () => void;
  newId?: MarkId;
}

interface NavSection {
  title: string;
  tag?: string;
  items: NavItem[];
}

const pages = {
  profile: ProfileView,
  apparence: ApparenceView,
  documents: DocumentsView,
  editor: EditorView,
  security: SecurityView,
  backup: BackupView,
  export: ExportView,
  shortcuts: ShortcutsView,
  snippets: SnippetsView,
  markdown: MarkdownView,
  about: AboutView,
  advanced: AdvancedView,
  other: OtherView,
  styles: StylesView,
  teams: TeamsView,
} as const;

defineProps<{ isModal?: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const route = useRoute();
const router = useRouter();
const store = useUserStore();
const { t } = useI18nT();
const mark = useMark();

const currentPage = ref<PageKey>((route.query.p as PageKey) || 'profile');
const currentComponent = computed(() => pages[currentPage.value]);
const menuOpen = ref(false);

const close = () => emit('close');
const logout = () => {
  logoutUser();
  close();
};

const navSections = computed<NavSection[]>(() => [
  {
    title: t('settings.nav.general'),
    items: [
      { key: 'profile', label: t('settings.pages.profile'), icon: 'profil' },
      { key: 'apparence', label: t('settings.pages.appearance'), icon: 'brush' },
      { key: 'security', label: t('settings.pages.security'), icon: 'security' },
    ],
  },
  {
    title: t('settings.nav.preferences'),
    tag: t('settings.nav.new'),
    items: [
      { key: 'documents', label: t('settings.pages.documents'), icon: 'bookmark-stack' },
      { key: 'editor', label: t('settings.pages.editor'), icon: 'editor' },
      { key: 'styles', label: t('settings.pages.styles'), icon: 'styles' },
      { key: 'other', label: t('settings.pages.other'), icon: 'advanced', newId: 'sort-options' },
    ],
  },
  {
    title: t('settings.nav.tools'),
    items: [
      { key: 'snippets', label: t('settings.pages.snippets'), icon: 'snippets' },
      { key: 'backup', label: t('settings.pages.backup'), icon: 'backup' },
      { key: 'export', label: t('settings.pages.export'), icon: 'markdown' },
      { key: 'advanced', label: t('settings.pages.advanced'), icon: 'build' },
      { key: 'teams', label: t('settings.pages.teams'), icon: 'users' },
    ],
  },
  {
    title: t('settings.nav.guides'),
    items: [
      { key: 'shortcuts', label: t('settings.pages.shortcuts'), icon: 'shortcuts' },
      { key: 'markdown', label: t('settings.pages.markdown'), icon: 'markdown' },
    ],
  },
  {
    title: t('settings.nav.other'),
    items: [
      { key: 'about', label: t('settings.pages.about'), icon: 'view' },
      { type: 'action', label: t('settings.pages.logout'), icon: 'logout', action: () => logout() },
    ],
  },
]);

const handleItemClick = (item: NavItem) => {
  if (item.type === 'action') {
    item.action?.();
    return;
  }
  if (item.type === 'link' && item.to) {
    router.push(item.to);
    menuOpen.value = false;
    return;
  }
  if (mark.hasMark(item.newId)) {
    mark.dismissMark(item.newId!);
  }
  const p = item.key!;
  router.push({ query: { ...route.query, p } });
  currentPage.value = p;
  menuOpen.value = false;
};

watchEffect(() => {
  const p = route.query.p;
  if (p && typeof p === 'string' && p in pages) currentPage.value = p as PageKey;
});
</script>

<style scoped lang="scss">
.component {
  display: flex;
  width: 100%;
  height: 100%;
  background-color: var(--surface-base);

  nav {
    gap: 1rem;
    width: 300px;
    padding: 1rem;
    border-right: 1px solid var(--border);
    overflow-y: auto;

    span {
      font-size: 0.9rem;
      font-weight: 500;
      color: var(--text-secondary);
    }

    a {
      position: relative;
      display: flex;
      align-items: center;
      gap: 0.5rem;
      margin: 0.37rem 0.2rem;
      padding: 0.05rem 0.4rem;
      border-radius: var(--radius-sm);
      color: inherit;
      text-decoration: none;

      &:hover,
      &.active {
        background-color: var(--surface-overlay);
      }
    }

    .user {
      display: flex;
      align-items: center;

      div {
        margin-left: 5px;
        font-size: 0.8rem;

        .email {
          font-size: 0.7rem;
          color: var(--text-secondary);
        }
      }

      .avatar {
        width: 25px;
        height: 25px;
        border-radius: 50%;
      }
    }
  }
}

.content {
  position: relative;
  flex: 1;
  margin: 0 0.5rem;
  padding: 0 2rem;
  overflow-y: auto;
}

.menu-toggle {
  display: none;
}

.modal {
  height: 100%;

  nav {
    width: 270px;
    border: none;
    background-color: var(--surface-raised);
  }

  .content {
    margin: 0.5rem;
    padding: 1rem 2rem;
  }
}

@media screen and (width <= 920px) {
  .component {
    position: relative;
    flex-direction: column;

    .menu-toggle {
      display: flex;
      align-items: center;
      gap: 0.5rem;
      padding: 0.75rem 1rem;
      border: none;
      border-bottom: 1px solid var(--border);
      font-size: 0.9rem;
      color: inherit;
      background-color: var(--surface-raised);
      cursor: pointer;
    }

    nav {
      position: absolute;
      top: 45px;
      left: 0;
      z-index: 10;
      width: 100%;
      max-height: 0;
      padding: 0;
      border-right: none;
      background-color: var(--surface-base);
      transition:
        max-height $transition-base ease,
        padding $transition-base ease;
      overflow: hidden;

      &.open {
        max-height: 70vh;
        padding: 1rem;
        border-bottom: 1px solid var(--border);
        border-radius: var(--radius-lg);
        box-shadow: var(--shadow-md);
        overflow-y: auto;
      }
    }

    .content {
      margin: 0;
      padding: 1rem;
    }
  }

  .modal nav.open {
    background-color: var(--surface-raised);
  }
}
</style>
