<template>
  <div class="page-card">
    <h2 style="display: flex; justify-content: space-between; align-items: center">User Details <img v-if="user" class="avatar" :src="avatarURL(user)" /></h2>
    <div v-if="user" style="width: 100%">
      <div class="user-details">
        <div class="user-detail">
          <label for="username">Username</label>
          <input id="username" v-model="user.username" type="text" />
        </div>
        <div class="user-detail">
          <label for="firstname">Firstname</label>
          <input id="firstname" v-model="user.firstname" type="text" />
        </div>
        <div class="user-detail">
          <label for="lastname">Lastname</label>
          <input id="lastname" v-model="user.lastname" type="text" />
        </div>
        <div class="user-detail">
          <label for="email">Email</label>
          <input id="email" v-model="user.email" type="email" />
        </div>
        <div class="user-detail">
          <label for="role">Role</label>
          <select id="role" v-model="user.role">
            <option :value="1">User</option>
            <option :value="2">Admin</option>
          </select>
        </div>
        <div class="user-detail">
          <label for="role">Account Type</label>
          <select id="role" v-model="user.type">
            <option :value="0">Normal</option>
            <option :value="1">Supervised</option>
          </select>
        </div>
        <div class="actions-row">
          <label class="toggle-row">
            <span><strong>Require two-factor authentication</strong><small>The user will need to set up TOTP.</small></span>
          </label>
          <AppToggle v-model="user.totp_forced" />
        </div>
        <div class="container">
          <div class="user-detail">
            <label>Created At</label>
            <div class="value">{{ numericDate(user.created_timestamp) }}</div>
          </div>
          <div class="user-detail">
            <label>Updated At</label>
            <div class="value">{{ numericDate(user.updated_timestamp) }}</div>
          </div>
        </div>
      </div>
      <div class="actions-row">
        <AppButton type="success" @click="saveChanges">Save Changes</AppButton>
        <AppButton type="primary" @click="router.push(`/dashboard/admin/users/${user.id}/documents`)">View nodes</AppButton>
        <AppButton type="secondary" @click="openPasswordReset"><Icon name="reset" /> Reset password</AppButton>
        <AppButton v-if="!isSelf" type="danger" @click="openDeleteUser"><Icon name="delete" /> Delete user</AppButton>
      </div>
    </div>
    <div v-else>No user found.</div>
  </div>
</template>

<script setup lang="ts">
import type { User } from '~/stores';
import DeleteUser from '../../_modals/DeleteUser.vue';
import PasswordReset from '../../_modals/PasswordReset.vue';

definePageMeta({ breadcrumb: 'User Details' });

const store = useAdminStore();
const userStore = useUserStore();

const route = useRoute();
const router = useRouter();
const modals = useModal();
const { avatarURL } = useApi();
const { numericDate } = useDateFormatters();

const user = ref<User | undefined>(undefined);

const isSelf = computed(() => Boolean(user.value && userStore.user?.id === user.value.id));

function openDeleteUser() {
  if (!user.value) return;
  modals.add(
    new Modal(shallowRef(DeleteUser), {
      size: 'small',
      props: { user: { id: user.value.id, username: user.value.username, email: user.value.email } },
    }),
  );
}

function openPasswordReset() {
  if (!user.value) return;
  modals.add(
    new Modal(shallowRef(PasswordReset), {
      size: 'small',
      props: { user: { id: user.value.id, username: user.value.username, email: user.value.email } },
    }),
  );
}

watchEffect(async () => {
  user.value = await store.fetchById(route.params.id as string);
});

const saveChanges = async () => {
  if (!user.value) return;
  store
    .update(user.value)
    .then(() => useNotifications().add({ type: 'success', title: 'User updated successfully' }))
    .catch(e => useNotifications().add({ type: 'error', title: 'Error', message: e }));
};
</script>

<style scoped lang="scss">
.user-details {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1rem;
  width: 100%;
}

.container {
  display: flex;
  width: 100%;
}

.user-detail {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.5rem;
  width: 100%;
}

.toggle-row {
  flex-direction: row;
  align-items: center;
}

.toggle-row span {
  display: flex;
  flex-direction: column;
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
}
</style>
