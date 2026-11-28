import { api, escapeHTML } from './api.js';
import { i18n } from './i18n.js';

export class TenantsView {
  constructor() {
    this.tenants = [];
  }

  async render(container) {
    container.innerHTML = `
      <div class="card">
        <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:10px; margin-bottom:14px;">
          <h2>🏢 ${i18n.t('tenantManagement')}</h2>
          <button id="btn-add-tenant" class="btn btn-primary">+ Yeni Market</button>
        </div>

        <div id="new-tenant-credentials" class="hidden" style="background:var(--success-bg); color:var(--success); padding:12px; border-radius:var(--radius-sm); margin-bottom:14px;"></div>

        <div class="table-responsive">
          <table class="table">
            <thead>
              <tr>
                <th>Market Adı</th>
                <th>Lisans Bitiş</th>
                <th>Durum</th>
                <th>İşlemler</th>
              </tr>
            </thead>
            <tbody id="tenant-table-body">
              <tr><td colspan="4" style="text-align:center; padding:20px;">Yükleniyor...</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Add/Edit Tenant Modal -->
      <div id="tenant-modal" class="modal-backdrop hidden">
        <div class="modal-content">
          <h3 id="tenant-modal-title" style="margin-bottom:14px;">Yeni Market Ekle</h3>
          <form id="tenant-form">
            <input type="hidden" id="tenant-id">
            <div class="form-group">
              <label class="form-label">Market Adı *</label>
              <input type="text" id="tenant-name" class="form-control" required>
            </div>
            <div class="form-group">
              <label class="form-label">Lisans Bitiş Tarihi</label>
              <input type="date" id="tenant-license-end" class="form-control">
            </div>
            <div class="form-group hidden" id="tenant-active-group">
              <label style="display:flex; align-items:center; gap:8px; cursor:pointer;">
                <input type="checkbox" id="tenant-active" checked>
                <span>Aktif</span>
              </label>
            </div>
            <div style="display:flex; justify-content:flex-end; gap:8px; margin-top:16px;">
              <button type="button" id="btn-close-tenant-modal" class="btn btn-secondary">${i18n.t('cancel')}</button>
              <button type="submit" class="btn btn-primary">${i18n.t('save')}</button>
            </div>
          </form>
        </div>
      </div>
    `;

    await this.loadTenants();
    this.bindEvents();
  }

  async loadTenants() {
    try {
      const res = await api.get('/admin/tenants');
      this.tenants = res.data || [];
      this.renderTable();
    } catch (err) {}
  }

  renderTable() {
    const tbody = document.getElementById('tenant-table-body');
    if (this.tenants.length === 0) {
      tbody.innerHTML = `<tr><td colspan="4" style="text-align:center; padding:20px;">Kayıtlı market bulunamadı</td></tr>`;
      return;
    }

    tbody.innerHTML = this.tenants.map((t) => {
      const licenseDate = t.license_end_date ? new Date(t.license_end_date).toLocaleDateString('tr-TR') : '-';
      return `
        <tr>
          <td><strong>${escapeHTML(t.name)}</strong></td>
          <td>${escapeHTML(licenseDate)}</td>
          <td>
            <span class="badge ${t.is_active ? 'badge-green' : 'badge-red'}">
              ${t.is_active ? 'Aktif' : 'Askıda'}
            </span>
          </td>
          <td>
            <button class="btn btn-secondary btn-icon btn-edit-tenant" data-id="${escapeHTML(t.id)}" title="Düzenle">✏️</button>
            <button class="btn btn-danger btn-icon btn-delete-tenant" data-id="${escapeHTML(t.id)}" title="Sil">🗑️</button>
          </td>
        </tr>
      `;
    }).join('');
  }

  bindEvents() {
    const modal = document.getElementById('tenant-modal');
    const activeGroup = document.getElementById('tenant-active-group');

    document.getElementById('btn-add-tenant')?.addEventListener('click', () => {
      document.getElementById('tenant-form').reset();
      document.getElementById('tenant-id').value = '';
      document.getElementById('tenant-modal-title').textContent = 'Yeni Market Ekle';
      activeGroup.classList.add('hidden');
      modal.classList.remove('hidden');
    });

    document.getElementById('btn-close-tenant-modal')?.addEventListener('click', () => {
      modal.classList.add('hidden');
    });

    document.getElementById('tenant-table-body')?.addEventListener('click', (e) => {
      const editBtn = e.target.closest('.btn-edit-tenant');
      const delBtn = e.target.closest('.btn-delete-tenant');

      if (editBtn) {
        const tenant = this.tenants.find((t) => t.id === editBtn.dataset.id);
        if (tenant) {
          document.getElementById('tenant-id').value = tenant.id;
          document.getElementById('tenant-name').value = tenant.name;
          document.getElementById('tenant-license-end').value = tenant.license_end_date ? tenant.license_end_date.slice(0, 10) : '';
          document.getElementById('tenant-active').checked = !!tenant.is_active;
          document.getElementById('tenant-modal-title').textContent = 'Market Düzenle';
          activeGroup.classList.remove('hidden');
          modal.classList.remove('hidden');
        }
      } else if (delBtn) {
        const id = delBtn.dataset.id;
        if (confirm('Bu marketi silmek istediğinize emin misiniz?')) {
          api.delete(`/admin/tenants/${id}`).then(() => {
            api.showToast('Market silindi', 'success');
            this.loadTenants();
          }).catch(() => {});
        }
      }
    });

    document.getElementById('tenant-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const id = document.getElementById('tenant-id').value;
      const payload = {
        name: document.getElementById('tenant-name').value,
        license_end_date: document.getElementById('tenant-license-end').value,
      };
      if (id) {
        payload.is_active = document.getElementById('tenant-active').checked;
      }

      try {
        if (id) {
          await api.put(`/admin/tenants/${id}`, payload);
          api.showToast('Market güncellendi', 'success');
        } else {
          const res = await api.post('/admin/tenants', payload);
          api.showToast('Market oluşturuldu', 'success');
          const credBox = document.getElementById('new-tenant-credentials');
          if (credBox && res.data?.default_admin_username) {
            credBox.innerHTML = `<strong>Yeni Market Admin Bilgileri:</strong> Kullanıcı Adı: <code>${escapeHTML(res.data.default_admin_username)}</code> | Şifre: <code>admin123</code>`;
            credBox.classList.remove('hidden');
          }
        }
        modal.classList.add('hidden');
        this.loadTenants();
      } catch (err) {}
    });
  }
}
