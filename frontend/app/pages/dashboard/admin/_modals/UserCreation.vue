<template>
  <div class="modal-content">
    <header>
      <div>
        <h2>Create users</h2>
        <p>Add people one at a time or import a CSV file, then review the same import list before creating accounts.</p>
      </div>
    </header>

    <form class="manual-form" @submit.prevent>
      <h3>Add a user</h3>
      <div class="fields">
        <div class="field">
          <label>Username <span class="required">*</span></label>
          <input v-model.trim="manualUser.username" autocomplete="off" placeholder="jdoe" />
        </div>
        <div class="field">
          <label>Email <span class="required">*</span></label>
          <input v-model.trim="manualUser.email" type="email" autocomplete="email" placeholder="jane@example.com" />
        </div>
        <div class="field">
          <label>First name</label>
          <input v-model.trim="manualUser.firstname" autocomplete="given-name" placeholder="Jane" />
        </div>
        <div class="field">
          <label>Last name</label>
          <input v-model.trim="manualUser.lastname" autocomplete="family-name" placeholder="Doe" />
        </div>
        <div class="field field-wide">
          <label>Password</label>
          <div class="password-field">
            <input v-model.trim="manualUser.password" autocomplete="new-password" placeholder="Leave empty to generate a 16-character password" />
            <AppButton type="secondary" @click="generateManualPassword"><Icon name="reset" /> Generate</AppButton>
          </div>
          <small>4–50 characters. Without a password the account is created with a generated one — no email is sent.</small>
        </div>
      </div>
      <div class="manual-actions">
        <div class="actions-row">
          <AppToggle v-model="manualUser.totp_forced" />
          <label class="toggle-row">
            <span><strong>Require two-factor authentication</strong><small>The user will need to set up TOTP.</small></span>
          </label>
        </div>
        <AppButton type="secondary" @click="addManualUser"><Icon name="plus" /> Add to import list</AppButton>
      </div>
      <tag v-if="manuelUserError" red>{{ manuelUserError }}</tag>
    </form>

    <section class="import-section" aria-labelledby="csv-title">
      <div class="section-heading">
        <div>
          <h3 id="csv-title">Import list</h3>
          <p>Upload a CSV file or edit the list directly. The first row must contain the column names; <code>password</code> is optional.</p>
        </div>
        <label class="upload-button"><Icon name="import" /> Import CSV<input type="file" accept=".csv,text/csv" @change="importCsvFile" /></label>
      </div>
      <p class="csv-format"><code>username,email,firstname,lastname,totp_forced,password</code></p>
      <textarea v-model="csvContent" aria-label="Users CSV import list" spellcheck="false" />
      <tag v-if="parseErrors.length" red>{{ parseErrors[0] }}</tag>
      <p v-else class="queue-count">{{ parsedUsers.length }} {{ parsedUsers.length === 1 ? 'user' : 'users' }} ready to import</p>
    </section>
    <div class="progress">
      <ImportJobStatus :import-job="job" />
    </div>
    <section v-if="credentials.length" class="credentials" aria-labelledby="credentials-title">
      <div class="section-heading">
        <div>
          <h3 id="credentials-title">Credentials</h3>
          <p>Passwords for the accounts that were just created. They are shown only here — the server stores hashes.</p>
        </div>
        <AppButton type="secondary" @click="copyCredentials"><Icon name="copy" /> {{ credentialsCopied ? 'Copied' : 'Copy all' }}</AppButton>
      </div>
      <ul class="credentials-list">
        <li v-for="item in credentials" :key="item.username"><code>{{ item.username }}</code><span class="password">{{ item.password }}</span></li>
      </ul>
    </section>
    <footer>
      <AppButton type="primary" :disabled="!parsedUsers.length || parseErrors.length > 0" @click="importAll">Import All ({{ parsedUsers.length }})</AppButton>
    </footer>
  </div>
</template>

<script setup lang="ts">
import type { ImportJob } from '~/helpers/backups/Importer';
import { copyText, generatePassword } from '~/helpers/password';
import type { UserToCreateBulk } from '~/stores';

const users = useUserStore();

const REQUIRED_HEADERS = ['username', 'email', 'firstname', 'lastname', 'totp_forced'] as const;
const OPTIONAL_HEADERS = ['password'] as const;
const ALL_HEADERS = [...REQUIRED_HEADERS, ...OPTIONAL_HEADERS];
const csvContent = ref(ALL_HEADERS.join(','));
const manualUser = reactive<UserToCreateBulk>({ username: '', email: '', firstname: '', lastname: '', totp_forced: false, type: 1, password: '' });
const manuelUserError = ref('');
const credentialsCopied = ref(false);
const parsedResult = computed(() => parseUsersCsv(csvContent.value));
const parsedUsers = computed(() => parsedResult.value.users);
const parseErrors = computed(() => parsedResult.value.errors);

const job: ImportJob<UserToCreateBulk, null> = reactive({
  status: 'pending',
  toCreate: [],
  created: [],
  createdUsers: [],
  toUpdate: [],
  updated: [],
  failures: 0,
  error_message: '',
  options: null,
});

const credentials = computed(() => {
  const created = job.createdUsers || [];
  return created.map(username => ({
    username,
    password: job.toCreate.find(user => user.username === username)?.password || '',
  }));
});

function generateManualPassword() {
  manualUser.password = generatePassword();
}

function addManualUser() {
  manuelUserError.value = '';
  if (!manualUser.username) return (manuelUserError.value = 'Username is required.');
  if (!manualUser.email) return (manuelUserError.value = 'Email is required.');
  const password = manualUser.password || generatePassword();
  if (password.length < 4 || password.length > 50) return (manuelUserError.value = 'Password must be 4–50 characters.');
  const row = [manualUser.username, manualUser.email, manualUser.firstname, manualUser.lastname, String(Boolean(manualUser.totp_forced)), password]
    .map(value => escapeCsvValue(value ?? ''))
    .join(',');
  csvContent.value = `${csvContent.value.trimEnd()}\n${row}`;
  Object.assign(manualUser, { username: '', email: '', firstname: '', lastname: '', totp_forced: manualUser.totp_forced, password: '' });
}

async function importCsvFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  csvContent.value = await file.text();
  input.value = '';
}

async function importAll() {
  const toCreate = parsedUsers.value.map(user => ({ ...user, password: user.password || generatePassword() }));
  job.toCreate = toCreate;
  job.created = [];
  job.createdUsers = [];
  await users.bulkRegister(job);
}

async function copyCredentials() {
  const text = credentials.value.map(item => `${item.username}\t${item.password}`).join('\n');
  if (await copyText(text)) {
    credentialsCopied.value = true;
    setTimeout(() => (credentialsCopied.value = false), 2000);
  }
}

function parseUsersCsv(content: string): { users: UserToCreateBulk[]; errors: string[] } {
  const rows = parseCsv(content);
  if (!rows.length) return { users: [], errors: [] };
  const headers = rows[0]!.map(header => header.trim().toLowerCase());
  const missingHeaders = REQUIRED_HEADERS.filter(header => !headers.includes(header));
  if (missingHeaders.length) return { users: [], errors: [`Missing CSV column${missingHeaders.length > 1 ? 's' : ''}: ${missingHeaders.join(', ')}.`] };

  const positions = Object.fromEntries(ALL_HEADERS.map(header => [header, headers.indexOf(header)])) as Record<(typeof ALL_HEADERS)[number], number>;
  const passwordPosition = positions.password;
  const users: UserToCreateBulk[] = [];
  const errors: string[] = [];
  rows.slice(1).forEach((row, index) => {
    if (row.every(value => !value.trim())) return;
    const username = row[positions.username]?.trim();
    const rawTotp = row[positions.totp_forced]?.trim().toLowerCase();
    const password = passwordPosition >= 0 ? row[passwordPosition]?.trim() : undefined;
    if (!username) return void errors.push(`Line ${index + 2}: username is required.`);
    if (rawTotp && !['true', 'false', '1', '0', 'yes', 'no'].includes(rawTotp))
      return void errors.push(`Line ${index + 2}: totp_forced must be true or false.`);
    if (password && (password.length < 4 || password.length > 50)) return void errors.push(`Line ${index + 2}: password must be 4–50 characters.`);
    users.push({
      username,
      email: optionalValue(row[positions.email]),
      firstname: optionalValue(row[positions.firstname]),
      lastname: optionalValue(row[positions.lastname]),
      totp_forced: ['true', '1', 'yes'].includes(rawTotp || ''),
      type: 1,
      password: password || undefined,
    });
  });
  return { users, errors };
}

function optionalValue(value?: string): string | undefined {
  const trimmed = value?.trim();
  return trimmed || undefined;
}

function escapeCsvValue(value: string): string {
  return /[",\n]/.test(value) ? `"${value.replaceAll('"', '""')}"` : value;
}

function parseCsv(content: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let value = '';
  let quoted = false;
  for (let index = 0; index < content.length; index += 1) {
    const character = content[index];
    if (character === '"') {
      if (quoted && content[index + 1] === '"') {
        value += '"';
        index += 1;
      } else quoted = !quoted;
    } else if (character === ',' && !quoted) {
      row.push(value);
      value = '';
    } else if ((character === '\n' || character === '\r') && !quoted) {
      if (character === '\r' && content[index + 1] === '\n') index += 1;
      row.push(value);
      rows.push(row);
      row = [];
      value = '';
    } else value += character;
  }
  if (value || row.length) rows.push([...row, value]);
  return rows;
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
.section-heading p,
.queue-count,
.toggle-row small,
.field small {
  font-size: 0.88rem;
  color: var(--text-muted);
}

.manual-form,
.import-section,
.credentials {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
  padding: 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
}

.field-wide {
  grid-column: 1 / -1;
}

.password-field {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.password-field input {
  flex: 1;
  min-width: 0;
}

.required {
  color: var(--red);
}

.manual-actions,
.section-heading,
footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
}

.toggle-row {
  flex-direction: row;
  align-items: center;
}

.toggle-row span {
  display: flex;
  flex-direction: column;
}

.upload-button {
  display: flex;
  flex-direction: row;
  align-items: center;
  gap: 0.5rem;
  padding: 8px;
  border: 1px solid var(--primary);
  border-radius: var(--radius-sm);
  cursor: pointer;
}

.upload-button input {
  display: none;
}

.csv-format {
  margin: 0;
}

textarea {
  box-sizing: border-box;
  min-height: 150px;
  padding: 0.65rem;
  font-family: monospace;
  font-size: 0.82rem;
  line-height: 1.45;
  resize: vertical;
}

.queue-count {
  min-height: 1.25rem;
}

footer {
  justify-content: flex-end;
}

.progress {
  padding: 0.75rem 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}

.credentials-list {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin: 0;
  padding: 0.6rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  list-style: none;
  background: var(--surface-transparent);
}

.credentials-list li {
  display: flex;
  gap: 0.75rem;
  font-size: 0.88rem;
}

.credentials-list .password {
  font-family: monospace;
  color: var(--text-primary);
  user-select: all;
}

@media screen and (width <= 560px) {
  .fields {
    grid-template-columns: 1fr;
  }

  .manual-actions,
  .section-heading {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
