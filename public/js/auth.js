import { api } from './api.js';
import { i18n } from './i18n.js';

class AuthService {
  constructor() {
    this.user = JSON.parse(localStorage.getItem('user_info') || 'null');
  }

  isLoggedIn() {
    return !!api.getToken() && !!this.user;
  }

  getUser() {
    return this.user;
  }

  getRole() {
    return this.user?.role || '';
  }

  async login(username, password) {
    const res = await api.post('/auth/login', { username, password });
    if (res.success && res.data) {
      api.setToken(res.data.token);
      this.user = res.data.user;
      localStorage.setItem('user_info', JSON.stringify(res.data.user));
      api.showToast(i18n.t('success'), 'success');
      return res.data.user;
    }
    throw new Error('Giriş başarısız');
  }

  logout() {
    api.clearToken();
    this.user = null;
    if (window.location.pathname.startsWith('/customer-portal')) {
      window.location.href = '/#login';
      return;
    }
    window.location.hash = '#login';
    location.reload();
  }

  hasRole(...roles) {
    if (!this.user) return false;
    return roles.includes(this.user.role);
  }
}

export const auth = new AuthService();
