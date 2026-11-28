import { api, escapeHTML } from '../js/api.js';
import { i18n } from '../js/i18n.js';
import { auth } from '../js/auth.js';

class CustomerPortal {
  async init() {
    const savedTheme = localStorage.getItem('theme') || 'dark';
    document.documentElement.setAttribute('data-theme', savedTheme);

    if (!auth.isLoggedIn() || !auth.hasRole('customer')) {
      window.location.href = '/#login';
      return;
    }

    document.getElementById('portal-username').textContent = auth.getUser().name;
    document.getElementById('btn-portal-logout').addEventListener('click', () => auth.logout());

    await this.loadSummary();
    await this.loadPurchases();
    await this.loadPayments();
  }

  async loadSummary() {
    try {
      const res = await api.get('/customer-portal/summary');
      if (res.data) {
        document.getElementById('cust-balance').textContent = i18n.formatMoney(res.data.total_credit_balance);
      }
    } catch (err) {}
  }

  async loadPurchases() {
    try {
      const res = await api.get('/customer-portal/purchases');
      const list = document.getElementById('purchases-list');
      const sales = res.data || [];

      if (sales.length === 0) {
        list.innerHTML = `<div style="padding:20px; text-align:center; color:var(--text-muted);">Geçmiş alışveriş kaydı yok</div>`;
        return;
      }

      list.innerHTML = sales.map((s) => {
        const dateStr = new Date(s.sale_date).toLocaleDateString('tr-TR');
        const itemsList = s.items.map((i) => `${i.name} (${i.quantity}x)`).join(', ');

        return `
          <div class="card" style="margin-bottom:10px;">
            <div style="display:flex; justify-content:space-between; font-size:0.85rem; color:var(--text-muted); margin-bottom:4px;">
              <span>Tarih: ${escapeHTML(dateStr)}</span>
              <span>Durum: ${s.status === 'completed' ? 'Tamamlandı' : 'İptal Edildi'}</span>
            </div>
            <div style="font-weight:600; margin-bottom:6px;">${escapeHTML(itemsList)}</div>
            <div style="display:flex; justify-content:space-between; border-top:1px solid var(--border-color); padding-top:6px; font-size:0.9rem;">
              <span>Nakit: ${i18n.formatMoney(s.cash_paid)}</span>
              <span><strong>Kalan Borç: ${i18n.formatMoney(s.remaining_credit)}</strong></span>
            </div>
          </div>
        `;
      }).join('');
    } catch (err) {}
  }

  async loadPayments() {
    try {
      const res = await api.get('/customer-portal/payments');
      const list = document.getElementById('payments-list');
      const payments = res.data || [];

      if (payments.length === 0) {
        list.innerHTML = `<div style="padding:20px; text-align:center; color:var(--text-muted);">Ödeme kaydı yok</div>`;
        return;
      }

      list.innerHTML = payments.map((p) => {
        const dateStr = new Date(p.payment_date).toLocaleDateString('tr-TR');
        return `
          <div style="display:flex; justify-content:space-between; padding:10px; border-bottom:1px solid var(--border-color);">
            <div>
              <div style="font-weight:600;">Ödeme Alındı</div>
              <div style="font-size:0.8rem; color:var(--text-muted);">${escapeHTML(dateStr)}</div>
            </div>
            <div style="font-weight:700; color:var(--success);">
              -${i18n.formatMoney(p.amount)}
            </div>
          </div>
        `;
      }).join('');
    } catch (err) {}
  }
}

document.addEventListener('DOMContentLoaded', () => {
  const portal = new CustomerPortal();
  portal.init();
});
