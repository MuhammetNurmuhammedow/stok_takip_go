import { api, escapeHTML } from './api.js';
import { i18n } from './i18n.js';

export class ReportsView {
  constructor() {
    this.reportData = null;
  }

  async render(container) {
    container.innerHTML = `
      <div>
        <h2 style="margin-bottom:16px;">📊 Finansal & Stok Rapor Paneli</h2>

        <!-- Stats Grid -->
        <div class="stats-grid">
          <div class="stat-card">
            <div class="stat-label">${i18n.t('todayRevenue')}</div>
            <div class="stat-value primary" id="stat-today-rev">0.00 ${i18n.currency}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">${i18n.t('todayProfit')}</div>
            <div class="stat-value success" id="stat-today-profit">0.00 ${i18n.currency}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">${i18n.t('totalCredit')}</div>
            <div class="stat-value warning" id="stat-total-credit">0.00 ${i18n.currency}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">Kasadaki Tahmini Nakit</div>
            <div class="stat-value primary" id="stat-cash-register">0.00 ${i18n.currency}</div>
          </div>
        </div>

        <div style="display:grid; grid-template-columns:1fr; gap:16px;">
          <!-- Top Products -->
          <div class="card">
            <h3>🔥 Bu Ay En Çok Satan Ürünler</h3>
            <div class="table-responsive" style="margin-top:12px;">
              <table class="table">
                <thead>
                  <tr>
                    <th>Ürün Adı</th>
                    <th>Satış Miktarı</th>
                    <th>Toplam Ciro</th>
                  </tr>
                </thead>
                <tbody id="top-products-body">
                  <tr><td colspan="3" style="text-align:center;">Yükleniyor...</td></tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Low Stock Products -->
          <div class="card">
            <h3 style="color:var(--danger);">⚠️ ${i18n.t('lowStockWarning')}</h3>
            <div class="table-responsive" style="margin-top:12px;">
              <table class="table">
                <thead>
                  <tr>
                    <th>Ürün Adı</th>
                    <th>Barkod</th>
                    <th>Mevcut Stok</th>
                    <th>Min. Seviye</th>
                  </tr>
                </thead>
                <tbody id="low-stock-body">
                  <tr><td colspan="4" style="text-align:center;">Yükleniyor...</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    `;

    await this.loadReport();
  }

  async loadReport() {
    try {
      const res = await api.get('/reports/dashboard');
      this.reportData = res.data;
      this.renderReport();
    } catch (err) {}
  }

  renderReport() {
    if (!this.reportData) return;
    const d = this.reportData;

    document.getElementById('stat-today-rev').textContent = i18n.formatMoney(d.today_revenue);
    document.getElementById('stat-today-profit').textContent = i18n.formatMoney(d.today_profit);
    document.getElementById('stat-total-credit').textContent = i18n.formatMoney(d.total_credit);
    document.getElementById('stat-cash-register').textContent = i18n.formatMoney(d.cash_in_register);

    // Top products
    const topBody = document.getElementById('top-products-body');
    if (!d.top_products || d.top_products.length === 0) {
      topBody.innerHTML = `<tr><td colspan="3" style="text-align:center;">Satış verisi yok</td></tr>`;
    } else {
      topBody.innerHTML = d.top_products.map((p) => `
        <tr>
          <td><strong>${escapeHTML(p.name)}</strong></td>
          <td>${p.total_quantity} adet</td>
          <td>${i18n.formatMoney(p.total_revenue)}</td>
        </tr>
      `).join('');
    }

    // Low stock products
    const lowBody = document.getElementById('low-stock-body');
    if (!d.low_stock_products || d.low_stock_products.length === 0) {
      lowBody.innerHTML = `<tr><td colspan="4" style="text-align:center; color:var(--success);">Tüm stok seviyeleri yeterli! 🎉</td></tr>`;
    } else {
      lowBody.innerHTML = d.low_stock_products.map((p) => `
        <tr>
          <td><strong>${escapeHTML(p.name)}</strong></td>
          <td><code>${escapeHTML(p.barcode || '-')}</code></td>
          <td><span class="badge badge-red">${p.stock_quantity} ${escapeHTML(p.unit)}</span></td>
          <td>${p.min_stock_level} ${escapeHTML(p.unit)}</td>
        </tr>
      `).join('');
    }
  }
}
