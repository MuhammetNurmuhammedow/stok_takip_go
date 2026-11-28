import { api, escapeHTML } from './api.js';
import { i18n } from './i18n.js';

export class CustomersView {
  constructor() {
    this.customers = [];
  }

  async render(container) {
    container.innerHTML = `
      <div class="card">
        <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:10px; margin-bottom:14px;">
          <h2>${i18n.t('customers')} & Veresiye Takibi</h2>
          <button id="btn-add-customer" class="btn btn-primary">+ Yeni Müşteri</button>
        </div>

        <input type="text" id="customer-search-input" class="form-control" placeholder="Müşteri adı veya telefon ara..." style="margin-bottom:14px;">

        <div class="table-responsive">
          <table class="table">
            <thead>
              <tr>
                <th>Müşteri Adı</th>
                <th>Telefon</th>
                <th>Veresiye Borç Bakiyesi</th>
                <th>İşlemler</th>
              </tr>
            </thead>
            <tbody id="customer-table-body">
              <tr><td colspan="4" style="text-align:center; padding:20px;">Yükleniyor...</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Add/Edit Customer Modal -->
      <div id="customer-modal" class="modal-backdrop hidden">
        <div class="modal-content">
          <h3 id="cust-modal-title" style="margin-bottom:14px;">Yeni Müşteri Ekle</h3>
          <form id="customer-form">
            <input type="hidden" id="cust-id">
            <div class="form-group">
              <label class="form-label">Müşteri Adı Soyadı *</label>
              <input type="text" id="cust-name" class="form-control" required>
            </div>
            <div class="form-group">
              <label class="form-label">Telefon</label>
              <input type="text" id="cust-phone" class="form-control" placeholder="+993 ...">
            </div>
            <div class="form-group">
              <label class="form-label">Adres</label>
              <textarea id="cust-address" class="form-control" rows="2"></textarea>
            </div>
            <div style="display:flex; justify-content:flex-end; gap:8px; margin-top:16px;">
              <button type="button" id="btn-close-cust-modal" class="btn btn-secondary">${i18n.t('cancel')}</button>
              <button type="submit" class="btn btn-primary">${i18n.t('save')}</button>
            </div>
          </form>
        </div>
      </div>

      <!-- Collect Payment Modal -->
      <div id="payment-modal" class="modal-backdrop hidden">
        <div class="modal-content">
          <h3 style="margin-bottom:14px;">Veresiye Tahsilat Al (FIFO)</h3>
          <p id="pay-customer-name" style="font-weight:600; margin-bottom:8px;"></p>
          <div style="background:var(--warning-bg); color:var(--warning); padding:10px; border-radius:var(--radius-sm); margin-bottom:14px;" id="pay-current-balance"></div>

          <form id="payment-form">
            <input type="hidden" id="pay-cust-id">
            <div class="form-group">
              <label class="form-label">Tahsil Edilen Miktar (₼) *</label>
              <input type="number" id="pay-amount" class="form-control" step="0.01" required>
            </div>
            <div style="display:flex; justify-content:flex-end; gap:8px; margin-top:16px;">
              <button type="button" id="btn-close-pay-modal" class="btn btn-secondary">${i18n.t('cancel')}</button>
              <button type="submit" class="btn btn-success">💵 Tahsil Et</button>
            </div>
          </form>
        </div>
      </div>
    `;

    await this.loadCustomers();
    this.bindEvents();
  }

  async loadCustomers() {
    const search = document.getElementById('customer-search-input')?.value || '';
    try {
      const res = await api.get(`/customers?search=${encodeURIComponent(search)}&limit=50`);
      this.customers = res.data || [];
      this.renderTable();
    } catch (err) {}
  }

  renderTable() {
    const tbody = document.getElementById('customer-table-body');
    if (this.customers.length === 0) {
      tbody.innerHTML = `<tr><td colspan="4" style="text-align:center; padding:20px;">Müşteri bulunamadı</td></tr>`;
      return;
    }

    tbody.innerHTML = this.customers.map((c) => {
      const balance = parseFloat(c.total_credit_balance || 0);
      const isDebtor = balance > 0;

      return `
        <tr>
          <td><strong>${escapeHTML(c.name)}</strong></td>
          <td>${escapeHTML(c.phone || '-')}</td>
          <td>
            <span class="badge ${isDebtor ? 'badge-red' : 'badge-green'}">
              ${i18n.formatMoney(c.total_credit_balance)}
            </span>
          </td>
          <td>
            ${isDebtor ? `<button class="btn btn-success btn-pay" data-id="${escapeHTML(c.id)}" data-name="${escapeHTML(c.name)}" data-balance="${balance}">💵 Tahsilat Al</button>` : ''}
            <button class="btn btn-secondary btn-icon btn-edit-cust" data-id="${escapeHTML(c.id)}" title="Düzenle">✏️</button>
          </td>
        </tr>
      `;
    }).join('');
  }

  bindEvents() {
    document.getElementById('customer-search-input')?.addEventListener('input', () => this.loadCustomers());

    const custModal = document.getElementById('customer-modal');
    const payModal = document.getElementById('payment-modal');

    document.getElementById('btn-add-customer')?.addEventListener('click', () => {
      document.getElementById('customer-form').reset();
      document.getElementById('cust-id').value = '';
      document.getElementById('cust-modal-title').textContent = 'Yeni Müşteri Ekle';
      custModal.classList.remove('hidden');
    });

    document.getElementById('btn-close-cust-modal')?.addEventListener('click', () => custModal.classList.add('hidden'));
    document.getElementById('btn-close-pay-modal')?.addEventListener('click', () => payModal.classList.add('hidden'));

    document.getElementById('customer-table-body')?.addEventListener('click', (e) => {
      const payBtn = e.target.closest('.btn-pay');
      const editBtn = e.target.closest('.btn-edit-cust');

      if (payBtn) {
        document.getElementById('pay-cust-id').value = payBtn.dataset.id;
        document.getElementById('pay-customer-name').textContent = payBtn.dataset.name;
        document.getElementById('pay-current-balance').textContent = `Mevcut Veresiye Borç: ${i18n.formatMoney(payBtn.dataset.balance)}`;
        document.getElementById('pay-amount').value = payBtn.dataset.balance;
        payModal.classList.remove('hidden');
      } else if (editBtn) {
        const cust = this.customers.find((c) => c.id === editBtn.dataset.id);
        if (cust) {
          document.getElementById('cust-id').value = cust.id;
          document.getElementById('cust-name').value = cust.name;
          document.getElementById('cust-phone').value = cust.phone || '';
          document.getElementById('cust-address').value = cust.address || '';
          document.getElementById('cust-modal-title').textContent = 'Müşteri Düzenle';
          custModal.classList.remove('hidden');
        }
      }
    });

    document.getElementById('customer-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const id = document.getElementById('cust-id').value;
      const payload = {
        name: document.getElementById('cust-name').value,
        phone: document.getElementById('cust-phone').value,
        address: document.getElementById('cust-address').value,
      };

      try {
        if (id) {
          await api.put(`/customers/${id}`, payload);
          api.showToast('Müşteri güncellendi', 'success');
        } else {
          await api.post('/customers', payload);
          api.showToast('Müşteri eklendi', 'success');
        }
        custModal.classList.add('hidden');
        this.loadCustomers();
      } catch (err) {}
    });

    document.getElementById('payment-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const id = document.getElementById('pay-cust-id').value;
      const amount = parseFloat(document.getElementById('pay-amount').value);

      try {
        await api.post(`/customers/${id}/pay`, { amount });
        api.showToast('Veresiye tahsilat başarıyla işlendi', 'success');
        payModal.classList.add('hidden');
        this.loadCustomers();
      } catch (err) {}
    });
  }
}
