import { api } from './api.js';
import { i18n } from './i18n.js';
import { auth } from './auth.js';
import { POSView } from './pos.js';
import { ProductsView } from './products.js';
import { CustomersView } from './customers.js';
import { ReportsView } from './reports.js';
import { TenantsView } from './tenants.js';

class App {
  constructor() {
    this.currentView = null;
    this.initTheme();
    this.bindGlobalEvents();
  }

  initTheme() {
    const savedTheme = localStorage.getItem('theme') || 'dark';
    document.documentElement.setAttribute('data-theme', savedTheme);
  }

  toggleTheme() {
    const current = document.documentElement.getAttribute('data-theme');
    const next = current === 'dark' ? 'light' : 'dark';
    document.documentElement.setAttribute('data-theme', next);
    localStorage.setItem('theme', next);
  }

  bindGlobalEvents() {
    window.addEventListener('hashchange', () => this.handleRoute());
    document.getElementById('theme-toggle')?.addEventListener('click', () => this.toggleTheme());
    const langSelect = document.getElementById('lang-select');
    if (langSelect) {
      langSelect.value = i18n.currentLang;
      langSelect.addEventListener('change', (e) => {
        i18n.setLang(e.target.value);
        if (auth.isLoggedIn()) {
          this.renderNavigation();
          this.handleRoute();
        } else {
          this.renderLogin();
        }
      });
    }
    document.getElementById('btn-logout')?.addEventListener('click', () => auth.logout());
  }

  init() {
    const logoutBtn = document.getElementById('btn-logout');
    if (!auth.isLoggedIn()) {
      logoutBtn?.classList.add('hidden');
      this.renderLogin();
      return;
    }

    logoutBtn?.classList.remove('hidden');
    document.getElementById('bottom-nav')?.classList.remove('hidden');
    this.renderNavigation();
    this.handleRoute();
  }

  renderNavigation() {
    const user = auth.getUser();
    const navContainer = document.getElementById('bottom-nav');
    if (!navContainer) return;

    if (user.role === 'customer') {
      window.location.href = '/customer-portal/';
      return;
    }

    if (user.role === 'super_admin') {
      navContainer.innerHTML = `
        <button class="nav-item" data-hash="#tenants">
          <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 21h18M5 21V7l7-4 7 4v14M9 9h1m4 0h1m-6 4h1m4 0h1"/></svg>
          <span data-i18n="tenantManagement">${i18n.t('tenantManagement')}</span>
        </button>
      `;
      navContainer.querySelectorAll('.nav-item').forEach((item) => {
        item.addEventListener('click', () => {
          window.location.hash = item.dataset.hash;
        });
      });
      return;
    }

    let navHTML = `
      <button class="nav-item" data-hash="#pos">
        <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 100 4 2 2 0 000-4z"/></svg>
        <span data-i18n="pos">${i18n.t('pos')}</span>
      </button>
      <button class="nav-item" data-hash="#products">
        <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4"/></svg>
        <span data-i18n="products">${i18n.t('products')}</span>
      </button>
      <button class="nav-item" data-hash="#customers">
        <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z"/></svg>
        <span data-i18n="customers">${i18n.t('customers')}</span>
      </button>
    `;

    if (auth.hasRole('super_admin', 'store_admin')) {
      navHTML += `
        <button class="nav-item" data-hash="#reports">
          <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"/></svg>
          <span data-i18n="reports">${i18n.t('reports')}</span>
        </button>
      `;
    }

    navContainer.innerHTML = navHTML;

    navContainer.querySelectorAll('.nav-item').forEach((item) => {
      item.addEventListener('click', () => {
        window.location.hash = item.dataset.hash;
      });
    });
  }

  handleRoute() {
    if (!auth.isLoggedIn()) {
      this.renderLogin();
      return;
    }

    const isSuperAdmin = auth.hasRole('super_admin');
    const defaultHash = isSuperAdmin ? '#tenants' : '#pos';
    const hash = window.location.hash || defaultHash;
    const main = document.getElementById('app-main');
    if (!main) return;

    if (this.currentView?.destroy) {
      this.currentView.destroy();
    }

    // Highlight active tab
    document.querySelectorAll('.nav-item').forEach((item) => {
      item.classList.toggle('active', item.dataset.hash === hash);
    });

    if (isSuperAdmin) {
      if (hash !== '#tenants') {
        window.location.hash = '#tenants';
        return;
      }
      this.currentView = new TenantsView();
      this.currentView.render(main);
      return;
    }

    switch (hash) {
      case '#pos':
        this.currentView = new POSView();
        this.currentView.render(main);
        break;
      case '#products':
        this.currentView = new ProductsView();
        this.currentView.render(main);
        break;
      case '#customers':
        this.currentView = new CustomersView();
        this.currentView.render(main);
        break;
      case '#reports':
        if (auth.hasRole('store_admin')) {
          this.currentView = new ReportsView();
          this.currentView.render(main);
        } else {
          window.location.hash = '#pos';
        }
        break;
      default:
        window.location.hash = '#pos';
    }
  }

  renderLogin() {
    const main = document.getElementById('app-main');
    document.getElementById('bottom-nav')?.classList.add('hidden');

    main.innerHTML = `
      <div style="max-width:380px; margin: 40px auto;">
        <div class="card">
          <div style="text-align:center; margin-bottom:20px;">
            <h1 style="color:var(--primary); font-size:1.6rem; margin-bottom:6px;">🛒 Stok & POS System</h1>
            <p style="color:var(--text-muted); font-size:0.88rem;">Multi-Tenant POS & Veresiye Yönetimi</p>
          </div>

          <form id="login-form">
            <div class="form-group">
              <label class="form-label">${i18n.t('username')}</label>
              <input type="text" id="login-username" class="form-control" placeholder="admin" required autofocus>
            </div>
            <div class="form-group">
              <label class="form-label">${i18n.t('password')}</label>
              <input type="password" id="login-password" class="form-control" placeholder="••••••••" required>
            </div>
            <button type="submit" class="btn btn-primary btn-lg" style="width:100%; margin-top:10px;">
              ${i18n.t('login')}
            </button>
          </form>
        </div>
      </div>
    `;

    document.getElementById('login-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const u = document.getElementById('login-username').value;
      const p = document.getElementById('login-password').value;

      try {
        await auth.login(u, p);
        document.getElementById('bottom-nav')?.classList.remove('hidden');
        this.init();
      } catch (err) {}
    });
  }
}

// Service worker registration
if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js').catch(() => {});
  });
}

document.addEventListener('DOMContentLoaded', () => {
  const app = new App();
  app.init();
});
