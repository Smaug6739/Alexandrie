<template>
  <div class="modal-content">
    <header>
      <h2>Delete user</h2>
      <p>
        Account <strong>{{ user.username }}</strong
        ><template v-if="user.email"> ({{ user.email }})</template> will be deleted permanently.
      </p>
    </header>

    <ul class="consequences">
      <li>All documents and categories authored by this user are removed.</li>
      <li>Uploaded files and images are deleted from storage.</li>
      <li>Sessions, preferences and 2FA settings are removed.</li>
      <li>This action cannot be undone.</li>
    </ul>

    <p v-if="error" class="error"><Icon name="warning" /> {{ error }}</p>

    <footer>
      <AppButton type="secondary" @click="close">Cancel</AppButton>
      <AppButton type="danger" :disabled="loading" @click="submit">{{ loading ? 'Deleting…' : 'Delete user' }}</AppButton>
    </footer>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  user: { id: string; username: string; email?: string | null };
}>();

const emit = defineEmits<{ (e: 'close'): void }>();

const adminStore = useAdminStore();
const notifications = useNotifications();
const router = useRouter();

const loading = ref(false);
const error = ref('');

async function submit() {
  if (loading.value) return;
  loading.value = true;
  error.value = '';
  try {
    await adminStore.remove(props.user.id);
    notifications.add({ type: 'success', title: 'User deleted', message: `${props.user.username} has been deleted.` });
    emit('close');
    await router.push('/dashboard/admin/users');
  } catch (e) {
    error.value = String(e);
  } finally {
    loading.value = false;
  }
}

function close() {
  emit('close');
}
</script>

<style scoped lang="scss">
.modal-content {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  font-family: $font-ui;
}

header p {
  margin-top: 0.35rem;
  font-size: 0.9rem;
  color: var(--text-muted);
}

.consequences {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  margin: 0;
  padding: 0.9rem 0.9rem 0.9rem 1.6rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  font-size: 0.9rem;
  color: var(--text-body);
}

.consequences li:last-child {
  color: var(--red);
}

.error {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.6rem 0.8rem;
  border-radius: var(--radius-sm);
  font-size: 0.88rem;
  color: var(--red);
  background: var(--red-bg, rgb(239 68 68 / 10%));
}

footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
}
</style>
