// i18n Translation Dictionary for TR, RU, TK

const translations = {
  tr: {
    appTitle: "Stok & POS",
    dashboard: "Panel",
    pos: "POS Satış",
    products: "Ürünler",
    customers: "Müşteriler",
    reports: "Raporlar",
    settings: "Ayarlar",
    logout: "Çıkış Yap",
    login: "Giriş Yap",
    username: "Kullanıcı Adı",
    password: "Şifre",
    todayRevenue: "Bugün Ciro",
    todayProfit: "Bugün Net Kâr",
    salesCount: "Satış Adedi",
    totalCredit: "Toplam Veresiye",
    lowStockWarning: "Düşük Stok Uyarısı",
    outOfStock: "Tükendi",
    criticalStock: "Kritik",
    adequateStock: "Yeterli",
    barcodeSearch: "Barkod veya Ürün Ara...",
    addToCart: "Sepete Ekle",
    cart: "Sepet",
    subtotal: "Ara Toplam",
    total: "Toplam",
    cash: "Nakit",
    credit: "Veresiye",
    completeSale: "Satışı Tamamla",
    customer: "Müşteri",
    selectCustomer: "Müşteri Seçin (Opsiyonel)",
    scanBarcode: "Kamera ile Tara",
    supplier: "Tedarikçi",
    purchases: "Mal Girişleri",
    expenses: "Giderler",
    printReceipt: "Fiş Yazdır",
    refund: "İade Et",
    cancel: "İptal",
    save: "Kaydet",
    delete: "Sil",
    success: "İşlem Başarılı",
    error: "Bir Hata Oluştu",
    tenantManagement: "Market Yönetimi",
  },
  ru: {
    appTitle: "Склад & POS",
    dashboard: "Панель",
    pos: "POS Продажа",
    products: "Товары",
    customers: "Клиенты",
    reports: "Отчеты",
    settings: "Настройки",
    logout: "Выйти",
    login: "Войти",
    username: "Имя пользователя",
    password: "Пароль",
    todayRevenue: "Выручка сегодня",
    todayProfit: "Прибыль сегодня",
    salesCount: "Кол-во продаж",
    totalCredit: "Общий долг",
    lowStockWarning: "Мало на складе",
    outOfStock: "Закончился",
    criticalStock: "Критично",
    adequateStock: "Достаточно",
    barcodeSearch: "Поиск по штрихкоду...",
    addToCart: "В корзину",
    cart: "Корзина",
    subtotal: "Промежуточный итог",
    total: "Итого",
    cash: "Наличными",
    credit: "В долг",
    completeSale: "Завершить продажу",
    customer: "Клиент",
    selectCustomer: "Выберите клиента",
    scanBarcode: "Сканировать",
    supplier: "Поставщик",
    purchases: "Закупки",
    expenses: "Расходы",
    printReceipt: "Печать чека",
    refund: "Возврат",
    cancel: "Отмена",
    save: "Сохранить",
    delete: "Удалить",
    success: "Успешно",
    error: "Ошибка",
    tenantManagement: "Управление магазинами",
  },
  tk: {
    appTitle: "Stok & POS",
    dashboard: "Panel",
    pos: "POS Satış",
    products: "Harytlar",
    customers: "Müşderiler",
    reports: "Hesabatlar",
    settings: "Sazlamalar",
    logout: "Çykyş",
    login: "Giriş",
    username: "Ulanyjy ady",
    password: "Açar sözi",
    todayRevenue: "Şugünki söwda",
    todayProfit: "Şugünki sap peýda",
    salesCount: "Söwda sany",
    totalCredit: "Jemi nesiýa",
    lowStockWarning: "Azalan harytlar",
    outOfStock: "Gutardy",
    criticalStock: "Kritiki",
    adequateStock: "Ýeterlik",
    barcodeSearch: "Ştrihkod ýa-da haryt gözle...",
    addToCart: "Sebede goş",
    cart: "Sebet",
    subtotal: "Ara jemi",
    total: "Jemi",
    cash: "Nagty",
    credit: "Nesiýe",
    completeSale: "Söwdany tamamla",
    customer: "Müşderi",
    selectCustomer: "Müşderi saýlaň",
    scanBarcode: "Kamera bilen skan et",
    supplier: "Üpjün ediji",
    purchases: "Haryt girişi",
    expenses: "Chykdajylar",
    printReceipt: "Çek çap et",
    refund: "Yzyna kaytar",
    cancel: "Ýatyr",
    save: "Ýatda sakla",
    delete: "Poz",
    success: "Üstünlikli",
    error: "Ýalňyşlyk ýüze çykdy",
    tenantManagement: "Market dolandyryşy",
  }
};

class I18nService {
  constructor() {
    this.currentLang = localStorage.getItem('app_lang') || 'tr';
    this.currency = '₼';
  }

  setLang(lang) {
    if (translations[lang]) {
      this.currentLang = lang;
      localStorage.setItem('app_lang', lang);
      this.updateDOM();
    }
  }

  t(key) {
    return translations[this.currentLang]?.[key] || translations.tr[key] || key;
  }

  formatMoney(amount) {
    const num = parseFloat(amount) || 0;
    return `${num.toFixed(2)} ${this.currency}`;
  }

  updateDOM() {
    document.querySelectorAll('[data-i18n]').forEach((el) => {
      const key = el.getAttribute('data-i18n');
      if (key) {
        el.textContent = this.t(key);
      }
    });
    document.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
      const key = el.getAttribute('data-i18n-placeholder');
      if (key) {
        el.placeholder = this.t(key);
      }
    });
  }
}

export const i18n = new I18nService();
