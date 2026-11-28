import { api, escapeHTML } from './api.js';
import { i18n } from './i18n.js';
import { BarcodeScanner } from './barcode.js';
import { printReceipt } from './printer.js';

export class POSView {
  constructor() {
    this.cart = [];
    this.customers = [];
    this.searchResults = [];
    this.selectedCustomer = null;
    this.scanner = null;
  }

  destroy() {
    this.scanner?.destroy();
    this.scanner = null;
  }

  async render(container) {
    container.innerHTML = `
      <div class="pos-container">
        <!-- Left: Product Search & Cart -->
        <div class="card">
          <div style="display:flex; gap:8px; margin-bottom:12px;">
            <input type="text" id="pos-barcode-input" class="form-control" placeholder="${i18n.t('barcodeSearch')}" autofocus>
            <button id="btn-scan-camera" class="btn btn-secondary btn-icon" title="${i18n.t('scanBarcode')}">
              <svg width="20" height="20" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 9a2 2 0 012-2h.93a2 2 0 001.664-.89l.812-1.22A2 2 0 0110.07 4h3.86a2 2 0 011.664.89l.812 1.22A2 2 0 0018.07 7H19a2 2 0 012 2v9a2 2 0 01-2 2H5a2 2 0 01-2-2V9z"/><circle cx="12" cy="13" r="3"/></svg>
            </button>
          </div>

          <!-- Camera scanner element -->
          <div id="camera-reader" class="hidden" style="margin-bottom:12px;"></div>

          <!-- Search results quick-select -->
          <div id="pos-search-results" class="hidden" style="margin-bottom:12px;"></div>

          <!-- Cart items list -->
          <h4 style="margin-bottom:8px;">${i18n.t('cart')}</h4>
          <div class="pos-cart-list" id="cart-list">
            <div style="padding:20px; text-align:center; color:var(--text-muted);">Sepetiniz boş</div>
          </div>
        </div>

        <!-- Right: Checkout & Totals -->
        <div class="card">
          <h3 style="margin-bottom:12px;">Ödeme Ekranı</h3>
          
          <div class="form-group">
            <label class="form-label">${i18n.t('customer')}</label>
            <select id="pos-customer-select" class="form-control">
              <option value="">${i18n.t('selectCustomer')}</option>
            </select>
          </div>

          <div style="background:var(--bg-surface); padding:14px; border-radius:var(--radius-sm); margin-bottom:12px;">
            <div style="display:flex; justify-content:space-between; margin-bottom:6px;">
              <span>${i18n.t('subtotal')}:</span>
              <strong id="pos-subtotal">0.00 ${i18n.currency}</strong>
            </div>
            <div style="display:flex; justify-content:space-between; margin-bottom:6px;">
              <span>Veresiye Farkı:</span>
              <input type="number" id="pos-extra-fee" class="form-control" style="width:80px; padding:4px; text-align:right;" value="0" step="0.5">
            </div>
            <div style="display:flex; justify-content:space-between; font-size:1.2rem; font-weight:800; color:var(--primary); border-top:1px solid var(--border-color); padding-top:6px;">
              <span>${i18n.t('total')}:</span>
              <span id="pos-total">0.00 ${i18n.currency}</span>
            </div>
          </div>

          <div class="form-group">
            <label class="form-label">Ödenen Nakit Miktar</label>
            <input type="number" id="pos-cash-paid" class="form-control" placeholder="0.00" step="0.01">
          </div>

          <div style="background:var(--warning-bg); color:var(--warning); padding:10px; border-radius:var(--radius-sm); margin-bottom:14px; font-weight:600; font-size:0.85rem;" id="pos-credit-warning">
            Kalan Veresiye: 0.00 ${i18n.currency}
          </div>

          <button id="btn-complete-sale" class="btn btn-success btn-lg" style="width:100%;">
            🛒 ${i18n.t('completeSale')}
          </button>
        </div>
      </div>
    `;

    this.bindEvents();
    await this.loadCustomers();

    // Init scanner
    this.scanner = new BarcodeScanner((code) => this.handleBarcodeScan(code));
  }

  async loadCustomers() {
    try {
      const res = await api.get('/customers?limit=100');
      this.customers = res.data || [];
      const select = document.getElementById('pos-customer-select');
      this.customers.forEach((c) => {
        const opt = document.createElement('option');
        opt.value = c.id;
        opt.textContent = `${c.name} (${c.phone || 'Telefon yok'})`;
        select.appendChild(opt);
      });
    } catch (err) {}
  }

  async handleBarcodeScan(code) {
    const resultsEl = document.getElementById('pos-search-results');
    if (resultsEl) {
      resultsEl.classList.add('hidden');
      resultsEl.innerHTML = '';
    }

    try {
      const res = await fetch(`/api/v1/products/barcode/${encodeURIComponent(code)}`, {
        headers: api.getHeaders(),
      });
      const data = await res.json().catch(() => ({}));
      if (res.ok && data.success && data.data) {
        this.addToCart(data.data);
        return;
      }
    } catch (err) {}

    // Fallback to product name/barcode search
    try {
      const res = await api.get(`/products?search=${encodeURIComponent(code)}&limit=5`);
      const matches = res.data || [];
      if (matches.length === 1) {
        this.addToCart(matches[0]);
      } else if (matches.length > 1 && resultsEl) {
        this.searchResults = matches;
        resultsEl.innerHTML = `
          <div class="pos-cart-list" style="background:var(--bg-surface);">
            ${matches.map((p, idx) => `
              <div class="cart-item pos-search-item" data-index="${idx}" style="cursor:pointer;">
                <div>
                  <div style="font-weight:600;">${escapeHTML(p.name)}</div>
                  <div style="font-size:0.8rem; color:var(--text-muted);">${escapeHTML(p.barcode || '-')} · Stok: ${p.stock_quantity}</div>
                </div>
                <strong>${i18n.formatMoney(p.sale_price)}</strong>
              </div>
            `).join('')}
          </div>
        `;
        resultsEl.classList.remove('hidden');
      } else {
        api.showToast(`Ürün bulunamadı: ${code}`, 'error');
      }
    } catch (err) {}
  }

  addToCart(product) {
    const existing = this.cart.find((i) => i.product_id === product.id);
    if (existing) {
      if (existing.quantity >= product.stock_quantity) {
        api.showToast('Yetersiz stok!', 'error');
        return;
      }
      existing.quantity += 1;
    } else {
      if (product.stock_quantity < 1) {
        api.showToast('Ürün stokta yok!', 'error');
        return;
      }
      this.cart.push({
        product_id: product.id,
        name: product.name,
        unit_price: product.sale_price,
        quantity: 1,
        max_stock: product.stock_quantity,
      });
    }
    this.renderCart();
  }

  renderCart() {
    const list = document.getElementById('cart-list');
    if (this.cart.length === 0) {
      list.innerHTML = `<div style="padding:20px; text-align:center; color:var(--text-muted);">Sepetiniz boş</div>`;
      this.updateTotals();
      return;
    }

    list.innerHTML = this.cart.map((item, index) => `
      <div class="cart-item">
        <div>
          <div style="font-weight:600;">${escapeHTML(item.name)}</div>
          <div style="font-size:0.8rem; color:var(--text-muted);">${i18n.formatMoney(item.unit_price)}</div>
        </div>
        <div class="qty-control">
          <button class="qty-btn" data-action="dec" data-index="${index}">-</button>
          <span style="font-weight:700; width:24px; text-align:center;">${item.quantity}</span>
          <button class="qty-btn" data-action="inc" data-index="${index}">+</button>
          <button class="btn btn-danger btn-icon" style="width:28px; height:28px; margin-left:6px;" data-action="del" data-index="${index}">✕</button>
        </div>
      </div>
    `).join('');

    this.updateTotals();
  }

  updateTotals() {
    const subtotal = this.cart.reduce((sum, item) => sum + (parseFloat(item.unit_price) * item.quantity), 0);
    const extraFee = parseFloat(document.getElementById('pos-extra-fee')?.value || 0);
    const total = subtotal + extraFee;

    const cashPaidInput = document.getElementById('pos-cash-paid');
    const cashPaid = parseFloat(cashPaidInput?.value || total);

    const credit = Math.max(0, total - cashPaid);

    document.getElementById('pos-subtotal').textContent = i18n.formatMoney(subtotal);
    document.getElementById('pos-total').textContent = i18n.formatMoney(total);

    const warningEl = document.getElementById('pos-credit-warning');
    if (warningEl) {
      warningEl.textContent = `Kalan Veresiye Borç: ${i18n.formatMoney(credit)}`;
    }
  }

  bindEvents() {
    const input = document.getElementById('pos-barcode-input');
    input?.addEventListener('keypress', (e) => {
      if (e.key === 'Enter' && input.value.trim()) {
        this.handleBarcodeScan(input.value.trim());
        input.value = '';
      }
    });

    document.getElementById('btn-scan-camera')?.addEventListener('click', () => {
      const readerEl = document.getElementById('camera-reader');
      readerEl.classList.toggle('hidden');
      if (!readerEl.classList.contains('hidden')) {
        this.scanner.startCamera('camera-reader');
      } else {
        this.scanner.stopCamera();
      }
    });

    document.getElementById('cart-list')?.addEventListener('click', (e) => {
      const btn = e.target.closest('[data-action]');
      if (!btn) return;
      const action = btn.dataset.action;
      const index = parseInt(btn.dataset.index);

      if (action === 'inc') {
        if (this.cart[index].quantity < this.cart[index].max_stock) {
          this.cart[index].quantity += 1;
        } else {
          api.showToast('Yetersiz stok!', 'error');
        }
      } else if (action === 'dec') {
        if (this.cart[index].quantity > 1) {
          this.cart[index].quantity -= 1;
        } else {
          this.cart.splice(index, 1);
        }
      } else if (action === 'del') {
        this.cart.splice(index, 1);
      }
      this.renderCart();
    });

    document.getElementById('pos-search-results')?.addEventListener('click', (e) => {
      const itemEl = e.target.closest('.pos-search-item');
      if (!itemEl) return;
      const product = this.searchResults[parseInt(itemEl.dataset.index, 10)];
      if (product) {
        this.addToCart(product);
      }
      const resultsEl = document.getElementById('pos-search-results');
      resultsEl.classList.add('hidden');
      resultsEl.innerHTML = '';
    });

    document.getElementById('pos-extra-fee')?.addEventListener('input', () => this.updateTotals());
    document.getElementById('pos-cash-paid')?.addEventListener('input', () => this.updateTotals());

    document.getElementById('btn-complete-sale')?.addEventListener('click', () => this.submitSale());
  }

  async submitSale() {
    if (this.cart.length === 0) {
      api.showToast('Sepet boş!', 'error');
      return;
    }

    const customerId = document.getElementById('pos-customer-select').value;
    const extraFee = parseFloat(document.getElementById('pos-extra-fee').value || 0);
    const subtotal = this.cart.reduce((sum, item) => sum + (parseFloat(item.unit_price) * item.quantity), 0);
    const total = subtotal + extraFee;
    const cashPaidInput = document.getElementById('pos-cash-paid').value;
    const cashPaid = cashPaidInput !== '' ? parseFloat(cashPaidInput) : total;

    if (total - cashPaid > 0 && !customerId) {
      api.showToast('Veresiye satış için müşteri seçilmesi zorunludur!', 'error');
      return;
    }

    const payload = {
      customer_id: customerId,
      items: this.cart.map((i) => ({ product_id: i.product_id, quantity: i.quantity })),
      cash_paid: cashPaid,
      credit_extra_fee: extraFee,
    };

    try {
      const res = await api.post('/sales', payload);
      api.showToast('Satış başarıyla tamamlandı!', 'success');

      // Offer receipt printing
      if (res.data) {
        printReceipt(res.data);
      }

      this.cart = [];
      const cashInput = document.getElementById('pos-cash-paid');
      const extraInput = document.getElementById('pos-extra-fee');
      const custSelect = document.getElementById('pos-customer-select');
      if (cashInput) cashInput.value = '';
      if (extraInput) extraInput.value = '0';
      if (custSelect) custSelect.value = '';
      this.renderCart();
    } catch (err) {}
  }
}
