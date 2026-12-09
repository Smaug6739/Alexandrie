<template>
  <div class="page-card">
    <header>
      <h1>{{ t('admin.users.title') }}</h1>
    </header>
    <DataTable v-if="rows?.length" :headers="headers" :rows="rows || []">
      <template #username="{ cell }"> <UserAvatar :user="cell?.data as User" />&nbsp;&nbsp;&nbsp;{{ (cell?.data as User).username }} </template>
      <template #action="{ cell }">
        <div class="row-actions">
          <button type="button" class="action-button" title="Reset password" @click="openPasswordReset(cell?.data as User)">
            <Icon name="reset" />
          </button>
          <NuxtLink :to="`/dashboard/admin/users/${(cell?.data as User).id}`" title="View user"><Icon name="view" /></NuxtLink>
        </div>
      </template>
    </DataTable>
    <div v-else>{{ t('admin.users.noUsers') }}</div>
  </div>
</template>
<script setup lang="ts">
import { useAdminStore } from '~/stores/admin.store';
import PasswordReset from '../_modals/PasswordReset.vue';
import type { User } from '~/stores';

const adminStore = useAdminStore();

const { t } = useI18nT();
const { numericDate } = useDateFormatters();

const headers = computed(() => [
  { label: t('admin.users.headers.name'), key: 'username' },
  { label: t('admin.users.headers.firstname'), key: 'firstname' },
  { label: t('admin.users.headers.lastname'), key: 'lastname' },
  { label: t('admin.users.headers.email'), key: 'email' },
  { label: t('admin.users.headers.role'), key: 'role' },
  { label: t('admin.users.headers.createdAt'), key: 'created_at' },
  { label: t('admin.users.headers.action'), key: 'action' },
]);

const rows = computed(() =>
  adminStore.users?.map(u => {
    return {
      username: {
        type: 'slot' as const,
        data: u,
      },
      firstname: { content: u.firstname, type: 'text' as const },
      lastname: { content: u.lastname, type: 'text' as const },
      email: { content: u.email, type: 'text' as const },
      role: { content: u.role == 2 ? `<tag class="red">Admin</tag>` : `<tag class="blue">User</tag>`, type: 'html' as const },
      created_at: { content: numericDate(u.created_timestamp), type: 'text' as const },
      action: { type: 'slot' as const, data: u },
    };
  }),
);

const modals = useModal();

function openPasswordReset(user: User) {
  modals.add(
    new Modal(shallowRef(PasswordReset), {
      size: 'small',
      props: { user: { id: user.id, username: user.username, email: user.email } },
    }),
  );
}
</script>

<style scoped lang="scss">
.row-actions {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.action-button {
  display: inline-flex;
  padding: 0;
  color: var(--text-body);
  cursor: pointer;
}

.action-button:hover {
  color: var(--primary);
}
</style>
