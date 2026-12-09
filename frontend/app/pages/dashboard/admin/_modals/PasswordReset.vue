<template>
  <div class="modal-content">
    <header>
      <div>
        <h2>Reset password</h2>
        <p>
          Set a new password for <strong>{{ user.username }}</strong
          ><template v-if="user.email"> ({{ user.email }})</template>. The current password stops working immediately.
        </p>
      </div>
    </header>

    <template v-if="!done">
      <div class="field">
        <label for="reset-password">New password</label>
        <div class="password-row">
          <input
            id="reset-password"
            v-model="password"
            :type="revealed ? 'text' : 'password'"
            autocomplete="new-password"
            placeholder="At least 8 characters"
            spellcheck="false"
            @keyup.enter="submit"
          />
          <button type="button" class="icon-button" :title="revealed ? 'Hide password' : 'Show password'" @click="revealed = !revealed">
            <Icon :name="revealed ? 'eye_off' : 'eye'" />
          </button>
        </div>
        <small>8–72 characters. Avoid reusing passwords from other services.</small>
      </div>

      <div class="actions-row">
        <AppButton type="secondary" @click="generate"><Icon name="sparkle" /> Generate password</AppButton>
        <AppButton type="secondary" :disabled="!password" @click="copy"><Icon name="copy" /> Copy</AppButton>
      </div>

      <p v-if="error" class="error"><Icon name="warning" /> {{ error }}</p>
      <p class="hint">If the user has two-factor authentication enabled, they will still need their authenticator code to sign in.</p>
    </template>

    <div v-else class="result">
      <p><strong>Password updated.</strong> Hand the new password to the user over a trusted channel.</p>
      <div class="result-row">
        <input class="result-password" :value="password" readonly spellcheck="false" @focus="selectAll" />
        <AppButton type="secondary" @click="copy"><Icon name="copy" /> {{ copied ? 'Copied' : 'Copy' }}</AppButton>
      </div>
      <small>The password is stored only as a hash and will never be shown again.</small>
    </div>

    <footer>
      <AppButton type="secondary" @click="close">{{ done ? 'Close' : 'Cancel' }}</AppButton>
      <AppButton v-if="!done" type="primary" :disabled="!canSubmit" @click="submit">{{ loading ? 'Resetting…' : 'Reset password' }}</AppButton>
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

const password = ref('');
const revealed = ref(false);
const loading = ref(false);
const done = ref(false);
const copied = ref(false);
const error = ref('');

const MIN_LENGTH = 8;
const MAX_LENGTH = 72; // bcrypt ignores everything past 72 bytes

const canSubmit = computed(() => !loading.value && password.value.length >= MIN_LENGTH && password.value.length <= MAX_LENGTH);

const UPPERCASE = 'ABCDEFGHJKLMNPQRSTUVWXYZ';
const LOWERCASE = 'abcdefghijkmnopqrstuvwxyz';
const DIGITS = '23456789';
const SYMBOLS = '!#%+-_=?@';
const ALL_CHARS = UPPERCASE + LOWERCASE + DIGITS + SYMBOLS;

/** Cryptographically strong random integer in [0, max). */
function randomInt(max: number): number {
  const buffer = new Uint32Array(1);
  crypto.getRandomValues(buffer);
  return buffer[0]! % max;
}

function pick(alphabet: string): string {
  return alphabet[randomInt(alphabet.length)]!;
}

/** Builds a 16-character password that always contains every character class. */
function generatePassword(): string {
  const chars = [pick(UPPERCASE), pick(LOWERCASE), pick(DIGITS), pick(SYMBOLS)];
  while (chars.length < 16) chars.push(pick(ALL_CHARS));
  for (let i = chars.length - 1; i > 0; i -= 1) {
    const j = randomInt(i + 1);
    [chars[i], chars[j]] = [chars[j]!, chars[i]!];
  }
  return chars.join('');
}

function generate() {
  password.value = generatePassword();
  revealed.value = true;
  copied.value = false;
  error.value = '';
}

function validate(): string {
  if (password.value.length < MIN_LENGTH) return `Password must be at least ${MIN_LENGTH} characters.`;
  if (password.value.length > MAX_LENGTH) return `Password must be at most ${MAX_LENGTH} characters.`;
  return '';
}

async function submit() {
  if (loading.value) return;
  error.value = validate();
  if (error.value) return;

  loading.value = true;
  try {
    await adminStore.resetPassword(props.user.id, password.value);
    done.value = true;
    notifications.add({ type: 'success', title: 'Password reset', message: `The password for ${props.user.username} has been changed.` });
  } catch (e) {
    error.value = String(e);
  } finally {
    loading.value = false;
  }
}

function selectAll(event: Event) {
  (event.target as HTMLInputElement).select();
}

async function copy() {
  if (!password.value) return;
  try {
    // navigator.clipboard is unavailable on plain HTTP origins, hence the fallback.
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(password.value);
    } else {
      const textarea = document.createElement('textarea');
      textarea.value = password.value;
      textarea.setAttribute('readonly', '');
      textarea.style.position = 'fixed';
      textarea.style.opacity = '0';
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);
    }
    copied.value = true;
    setTimeout(() => (copied.value = false), 2000);
  } catch {
    error.value = 'Could not copy automatically — select the password and press Ctrl+C.';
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

header p,
.hint,
.field small,
.result small {
  font-size: 0.88rem;
  color: var(--text-muted);
}

header p {
  margin-top: 0.35rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.password-row,
.result-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.password-row input,
.result-password {
  flex: 1;
  min-width: 0;
  box-sizing: border-box;
  padding: 0.65rem;
  font-size: 0.95rem;
}

.result-password {
  font-family: monospace;
  letter-spacing: 0.02em;
}

.icon-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.5rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  cursor: pointer;
}

.icon-button:hover {
  background: var(--selection-color);
}

.actions-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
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

.hint {
  margin: 0;
}

.result {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.result p {
  margin: 0;
}

footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
}

@media screen and (width <= 560px) {
  .result-row {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
