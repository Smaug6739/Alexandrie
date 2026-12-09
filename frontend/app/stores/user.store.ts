import localForage from 'localforage';
import type { User, PublicUser, UserToCreate, Session, UserToCreateBulk } from './db_structures';
import type { ImportJob } from '~/helpers/backups/Importer';

export const useUserStore = defineStore('user', {
  state: () => ({
    user: undefined as undefined | User,
    users: {} as Record<string, PublicUser>,
    sessions: [] as Session[],
    current_fetching: [] as string[], // List of curently fetching user ids to avoid duplicate requests
  }),
  getters: {
    getById: state => (id: string) => state.users[id],
    search: state => (query: string) => {
      const lowerQuery = query.toLowerCase();
      return Object.values(state.users).filter(u => u.username?.toLowerCase().includes(lowerQuery));
    },
  },
  actions: {
    async login(username: string, password: string) {
      try {
        const response = await makeRequest<{ auth: boolean; pre_auth_token?: string; message?: string; user?: User }>('auth', 'POST', { username, password });

        if (response.status === 'success') {
          if (response.result?.message === '2FA_TO_ENABLE') return { success: true, require2FAEnable: true, preAuthToken: response.result?.pre_auth_token };
          if (response.result?.message === '2FA_REQUIRED') return { success: true, require2FA: true, preAuthToken: response.result?.pre_auth_token };
          if (import.meta.client) localForage.setItem('isLoggedIn', true);
          return { success: true, require2FA: false };
        } else {
          throw response.message;
        }
      } catch (e) {
        return { success: false, error: e };
      }
    },

    async request2FA(preAuthToken?: string) {
      const response = await makeRequest<{ secret: string; qr_code_url: string }>('auth/2fa/request', 'POST', { pre_auth_token: preAuthToken });
      if (response.status === 'success') {
        return response.result;
      }
      throw response.message;
    },

    async confirm2FA(secret: string, code: string, preAuthToken?: string): Promise<string[]> {
      const response = await makeRequest<{ message: string; backup_codes: string[] }>('auth/2fa/confirm', 'POST', {
        secret,
        code,
        pre_auth_token: preAuthToken,
      });
      if (response.status === 'success') {
        if (this.user) this.user.totp_enabled = true;
        return response.result?.backup_codes || [];
      }
      throw response.message;
    },

    async verify2FA(preAuthToken: string, code: string) {
      try {
        const response = await makeRequest<{ user: User }>('auth/2fa/verify', 'POST', { pre_auth_token: preAuthToken, code });
        if (response.status === 'success') {
          if (import.meta.client) localForage.setItem('isLoggedIn', true);
          return { success: true };
        }
        throw response.message;
      } catch (e) {
        return { success: false, error: e };
      }
    },

    async disable2FA(code: string) {
      const response = await makeRequest('auth/2fa/disable', 'POST', { code });
      if (response.status === 'success') {
        if (this.user) this.user.totp_enabled = false;
        return true;
      }
      throw response.message;
    },

    async register(user: UserToCreate): Promise<boolean> {
      const request = await makeRequest('users', 'POST', user);
      if (request.status === 'success') return true;
      throw request.message;
    },

    async bulkRegister(job: ImportJob<UserToCreateBulk, null>) {
      job.status = 'in_progress';
      job.failures = 0;
      job.error_message = '';
      for (const user of job.toCreate) {
        user.type = 1; // Set type to 1 (Supervised) for all users created via bulk registration
        try {
          await new Promise(resolve => setTimeout(resolve, 75));
          const request = await makeRequest('users', 'POST', user);
          if (request.status === 'success') {
            job.created.push((request.result as User).id);
            job.createdUsers = [...(job.createdUsers || []), user.username];
          } else throw request.message;
        } catch (e) {
          job.failures++;
          job.error_message += `Failed to register user ${user.username}: ${e}<br>`;
        }
      }
      if (job.failures > 0) {
        job.status = 'failed';
      } else {
        job.status = 'completed';
      }
    },

    async fetch(): Promise<undefined | User> {
      if (this.user) return this.user;
      const response = await makeRequest<User>(`users/@me`, 'GET', {});
      if (response.status === 'success') {
        if (response.result) this.user = response.result as User;
        return this.user;
      } else throw response.message;
    },

    async fetchSessions(): Promise<Session[]> {
      if (this.sessions.length) return this.sessions;
      const response = await makeRequest<Session[]>(`auth/sessions`, 'GET', {});
      if (response.status === 'success') {
        this.sessions = response.result?.length ? response.result : [];
        return this.sessions;
      }
      throw response.message;
    },

    async fetchPublicUser(id: string): Promise<null | PublicUser> {
      if (this.users[id]) return this.users[id];
      if (this.current_fetching.includes(id)) return null;
      this.current_fetching.push(id);
      const response = await makeRequest<PublicUser[]>(`users/public/${id}`, 'GET', {});
      this.current_fetching = this.current_fetching.filter(uid => uid !== id);
      if (response.status === 'success' && response.result?.length) {
        const user = response.result[0] as PublicUser;
        this.users[user.id] = user;
        return user;
      }
      throw response.message;
    },

    async searchFetch(query: string): Promise<PublicUser[]> {
      const response = await makeRequest<PublicUser[]>(`users/public/${query}`, 'GET', {});
      if (response.status === 'success') {
        const users = response.result as PublicUser[];
        users.forEach(user => {
          this.users[user.id] = user;
        });
        return users;
      }
      throw response.message;
    },

    async fetchById(id: string): Promise<undefined | User> {
      const response = await makeRequest<{ user: User }>(`users/${id}`, 'GET', {});
      if (response.status === 'success') return response.result?.user as User;
      throw response.message;
    },

    async update(user: User) {
      if (!this.user) return;
      if (!user.email) user.email = undefined; // Ensure email is undefined if not provided to avoid sending empty string
      const request = await makeRequest(`users/${user.id}`, 'PATCH', user);
      if (request.status === 'success') {
        if (this.user.id == user.id) this.user = request.result as User;
        return this.user;
      } else throw request.message;
    },

    async updatePassword(currentPassword: string, newPassword: string) {
      if (!this.user) return;
      const request = await makeRequest(`users/${this.user.id}/password`, 'PATCH', { current_password: currentPassword, password: newPassword });
      if (request.status === 'success') {
        return true;
      } else throw request.message;
    },

    async requestReset(username: string) {
      const request = await makeRequest(`auth/request-reset`, 'POST', { username });
      if (request.status === 'success') return true;
      throw request.message;
    },

    async resetPassword(token: string, newPassword: string) {
      const request = await makeRequest(`auth/reset-password`, 'POST', { token, password: newPassword });
      if (request.status === 'success') return true;
      throw request.message;
    },

    async logout() {
      if (!this.user) return;
      const request = await makeRequest(`auth/logout`, 'POST', {});
      if (request.status === 'success') {
        return true;
      } else throw request.message;
    },

    async logoutAll() {
      if (!this.user) return;
      const request = await makeRequest(`auth/logout/all`, 'POST', {});
      if (request.status === 'success') {
        return true;
      } else throw request.message;
    },

    async deleteSession(sessionId: string) {
      if (!this.user) return;
      const request = await makeRequest(`auth/sessions/${sessionId}`, 'DELETE', {});
      if (request.status === 'success') {
        this.sessions = this.sessions.filter(s => s.id !== sessionId);
        return true;
      } else throw request.message;
    },

    async deleteAccount() {
      if (!this.user) return;
      const request = await makeRequest(`users/${this.user.id}`, 'DELETE', {});
      if (request.status === 'success') {
        this.user = undefined;
        return true;
      } else throw request.message;
    },

    async post_logout() {
      this.user = undefined;
      useNodesStore().clear();
      useUserStore().clear();
      if (import.meta.client) localForage.removeItem('isLoggedIn');
    },

    clear() {
      this.user = undefined;
      this.users = {};
      this.sessions = [];
      this.current_fetching = [];
    },
  },
});
