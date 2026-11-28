import { escapeHTML } from './api.js';
import { i18n } from './i18n.js';

export function printReceipt(sale) {
  let receiptContainer = document.getElementById('printable-receipt');
  if (!receiptContainer) {
    receiptContainer = document.createElement('div');
    receiptContainer.id = 'printable-receipt';
    document.body.appendChild(receiptContainer);
  }

  const dateStr = new Date(sale.sale_date).toLocaleString('tr-TR');

  let itemsHTML = '';
  sale.items.forEach((item) => {
    itemsHTML += `
      <div style="display:flex; justify-content:space-between; margin-bottom: 4px;">
        <span>${escapeHTML(item.name)} x${item.quantity}</span>
        <span>${i18n.formatMoney(item.subtotal)}</span>
      </div>
    `;
  });

  const extraFee = parseFloat(sale.credit_extra_fee) || 0;

  receiptContainer.innerHTML = `
    <div style="text-align: center; border-bottom: 1px dashed #000; padding-bottom: 8px; margin-bottom: 8px;">
      <h3 style="margin:0;">SATIŞ FİŞİ</h3>
      <div style="font-size: 11px;">Tarih: ${escapeHTML(dateStr)}</div>
      ${sale.customer_name ? `<div style="font-size: 11px;">Müşteri: ${escapeHTML(sale.customer_name)}</div>` : ''}
      <div style="font-size: 11px;">Satıcı: ${escapeHTML(sale.sold_by_name || 'Satıcı')}</div>
    </div>
    
    <div style="border-bottom: 1px dashed #000; padding-bottom: 8px; margin-bottom: 8px;">
      ${itemsHTML}
    </div>

    <div style="text-align: right; font-size: 13px; font-weight: bold;">
      <div>Ara Toplam: ${i18n.formatMoney(sale.subtotal)}</div>
      ${extraFee > 0 ? `<div>Veresiye Farkı: ${i18n.formatMoney(extraFee)}</div>` : ''}
      <div style="font-size: 15px; margin-top:4px;">GENEL TOPLAM: ${i18n.formatMoney(sale.total_amount)}</div>
    </div>

    <div style="margin-top: 8px; font-size: 11px; border-top: 1px dashed #000; padding-top: 4px;">
      <div>Ödenen Nakit: ${i18n.formatMoney(sale.cash_paid)}</div>
      <div>Veresiye Borç: ${i18n.formatMoney(sale.credit_amount)}</div>
    </div>

    <div style="text-align: center; margin-top: 12px; font-size: 10px;">
      Teşekkür Ederiz! Yine Bekleriz.
    </div>
  `;

  window.print();
}
