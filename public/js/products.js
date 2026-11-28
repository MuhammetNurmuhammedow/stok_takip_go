import { api, escapeHTML } from './api.js';
import { i18n } from './i18n.js';
import { auth } from './auth.js';

export class ProductsView {
  constructor() {
    this.products = [];
    this.categories = [];
  }

  async render(container) {
    const isAdmin = auth.hasRole('super_admin', 'store_admin');

    container.innerHTML = `
      <div class="card">
        <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:10px; margin-bottom:14px;">
          <h2>${i18n.t('products')}</h2>
          ${isAdmin ? `<button id="btn-add-product" class="btn btn-primary">+ Yeni Ürün</button>` : ''}
        </div>

        <div style="display:grid; grid-template-columns: 1fr 180px; gap:10px; margin-bottom:14px;">
          <input type="text" id="product-search-input" class="form-control" placeholder="Ürün adı veya barkod ara...">
          <select id="product-category-filter" class="form-control">
            <option value="">Tüm Kategoriler</option>
          </select>
        </div>

        <div class="table-responsive">
          <table class="table">
            <thead>
              <tr>
                <th>Ürün Adı</th>
                <th>Barkod</th>
                <th>Alış Fiyatı</th>
                <th>Satış Fiyatı</th>
                <th>Stok Durumu</th>
                ${isAdmin ? `<th>İşlem</th>` : ''}
              </tr>
            </thead>
            <tbody id="product-table-body">
              <tr><td colspan="6" style="text-align:center; padding:20px;">Yükleniyor...</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Add/Edit Product Modal -->
      <div id="product-modal" class="modal-backdrop hidden">
        <div class="modal-content">
          <h3 id="modal-title" style="margin-bottom:14px;">Yeni Ürün Ekle</h3>
          <form id="product-form">
            <input type="hidden" id="prod-id">
            <div class="form-group">
              <label class="form-label">Ürün Adı *</label>
              <input type="text" id="prod-name" class="form-control" required>
            </div>
            <div class="form-group">
              <label class="form-label">Barkod</label>
              <input type="text" id="prod-barcode" class="form-control">
            </div>
            <div class="form-group">
              <label class="form-label">Kategori</label>
              <select id="prod-category" class="form-control"></select>
            </div>
            <div style="display:grid; grid-template-columns: 1fr 1fr; gap:10px;">
              <div class="form-group">
                <label class="form-label">Alış Fiyatı (₼)</label>
                <input type="number" id="prod-purchase-price" class="form-control" step="0.01" value="0.00">
              </div>
              <div class="form-group">
                <label class="form-label">Satış Fiyatı (₼) *</label>
                <input type="number" id="prod-sale-price" class="form-control" step="0.01" required>
              </div>
            </div>
            <div style="display:grid; grid-template-columns: 1fr 1fr 1fr; gap:10px;">
              <div class="form-group">
                <label class="form-label">Stok Miktarı *</label>
                <input type="number" id="prod-stock" class="form-control" step="0.1" required>
              </div>
              <div class="form-group">
                <label class="form-label">Min. Stok</label>
                <input type="number" id="prod-min-stock" class="form-control" step="0.1" value="5">
              </div>
              <div class="form-group">
                <label class="form-label">Birim</label>
                <input type="text" id="prod-unit" class="form-control" value="adet">
              </div>
            </div>
            <div style="display:flex; justify-content:flex-end; gap:8px; margin-top:16px;">
              <button type="button" id="btn-close-modal" class="btn btn-secondary">${i18n.t('cancel')}</button>
              <button type="submit" class="btn btn-primary">${i18n.t('save')}</button>
            </div>
          </form>
        </div>
      </div>
    `;

    await this.loadCategories();
    await this.loadProducts();
    this.bindEvents();
  }

  async loadCategories() {
    try {
      const res = await api.get('/categories');
      this.categories = res.data || [];
      const filterSelect = document.getElementById('product-category-filter');
      const modalSelect = document.getElementById('prod-category');
      modalSelect.innerHTML = `<option value="">Kategori Seçin (Opsiyonel)</option>`;

      this.categories.forEach((cat) => {
        const opt = `<option value="${escapeHTML(cat.id)}">${escapeHTML(cat.name)}</option>`;
        filterSelect.innerHTML += opt;
        modalSelect.innerHTML += opt;
      });
    } catch (err) {}
  }

  async loadProducts() {
    const search = document.getElementById('product-search-input')?.value || '';
    const cat = document.getElementById('product-category-filter')?.value || '';

    try {
      const res = await api.get(`/products?search=${encodeURIComponent(search)}&category_id=${cat}&limit=50`);
      this.products = res.data || [];
      this.renderTable();
    } catch (err) {}
  }

  renderTable() {
    const tbody = document.getElementById('product-table-body');
    const isAdmin = auth.hasRole('super_admin', 'store_admin');

    if (this.products.length === 0) {
      tbody.innerHTML = `<tr><td colspan="6" style="text-align:center; padding:20px;">Ürün bulunamadı</td></tr>`;
      return;
    }

    tbody.innerHTML = this.products.map((p) => {
      let badgeClass = 'badge-green';
      let badgeText = i18n.t('adequateStock');

      if (p.stock_quantity <= 0) {
        badgeClass = 'badge-red';
        badgeText = i18n.t('outOfStock');
      } else if (p.stock_quantity <= p.min_stock_level) {
        badgeClass = 'badge-yellow';
        badgeText = i18n.t('criticalStock');
      }

      return `
        <tr>
          <td><strong>${escapeHTML(p.name)}</strong></td>
          <td><code>${escapeHTML(p.barcode || '-')}</code></td>
          <td>${i18n.formatMoney(p.purchase_price)}</td>
          <td><strong>${i18n.formatMoney(p.sale_price)}</strong></td>
          <td>
            <span class="badge ${badgeClass}">${p.stock_quantity} ${escapeHTML(p.unit)} (${escapeHTML(badgeText)})</span>
          </td>
          ${isAdmin ? `
            <td>
              <button class="btn btn-secondary btn-icon btn-edit" data-id="${escapeHTML(p.id)}" title="Düzenle">✏️</button>
              <button class="btn btn-danger btn-icon btn-delete" data-id="${escapeHTML(p.id)}" title="Sil">🗑️</button>
            </td>
          ` : ''}
        </tr>
      `;
    }).join('');
  }

  bindEvents() {
    document.getElementById('product-search-input')?.addEventListener('input', () => this.loadProducts());
    document.getElementById('product-category-filter')?.addEventListener('change', () => this.loadProducts());

    const modal = document.getElementById('product-modal');
    document.getElementById('btn-add-product')?.addEventListener('click', () => {
      document.getElementById('product-form').reset();
      document.getElementById('prod-id').value = '';
      document.getElementById('modal-title').textContent = 'Yeni Ürün Ekle';
      modal.classList.remove('hidden');
    });

    document.getElementById('btn-close-modal')?.addEventListener('click', () => {
      modal.classList.add('hidden');
    });

    document.getElementById('product-table-body')?.addEventListener('click', (e) => {
      const editBtn = e.target.closest('.btn-edit');
      const delBtn = e.target.closest('.btn-delete');

      if (editBtn) {
        const id = editBtn.dataset.id;
        const prod = this.products.find((p) => p.id === id);
        if (prod) {
          document.getElementById('prod-id').value = prod.id;
          document.getElementById('prod-name').value = prod.name;
          document.getElementById('prod-barcode').value = prod.barcode || '';
          document.getElementById('prod-category').value = prod.category_id || '';
          document.getElementById('prod-purchase-price').value = prod.purchase_price;
          document.getElementById('prod-sale-price').value = prod.sale_price;
          document.getElementById('prod-stock').value = prod.stock_quantity;
          document.getElementById('prod-min-stock').value = prod.min_stock_level;
          document.getElementById('prod-unit').value = prod.unit;
          document.getElementById('modal-title').textContent = 'Ürün Düzenle';
          modal.classList.remove('hidden');
        }
      } else if (delBtn) {
        const id = delBtn.dataset.id;
        if (confirm('Bu ürünü silmek istediğinize emin misiniz?')) {
          api.delete(`/products/${id}`).then(() => {
            api.showToast('Ürün silindi', 'success');
            this.loadProducts();
          });
        }
      }
    });

    document.getElementById('product-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const id = document.getElementById('prod-id').value;
      const payload = {
        name: document.getElementById('prod-name').value,
        barcode: document.getElementById('prod-barcode').value,
        category_id: document.getElementById('prod-category').value,
        purchase_price: parseFloat(document.getElementById('prod-purchase-price').value || 0),
        sale_price: parseFloat(document.getElementById('prod-sale-price').value || 0),
        stock_quantity: parseFloat(document.getElementById('prod-stock').value || 0),
        min_stock_level: parseFloat(document.getElementById('prod-min-stock').value || 0),
        unit: document.getElementById('prod-unit').value || 'adet',
      };

      try {
        if (id) {
          await api.put(`/products/${id}`, payload);
          api.showToast('Ürün güncellendi', 'success');
        } else {
          await api.post('/products', payload);
          api.showToast('Ürün eklendi', 'success');
        }
        modal.classList.add('hidden');
        this.loadProducts();
      } catch (err) {}
    });
  }
}
