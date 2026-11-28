# 🛒 Stok, POS & Veresiye Yönetim Sistemi (Go + MongoDB)

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-v2.52-00ACD7?logo=go&logoColor=white)](https://gofiber.io/)
[![MongoDB](https://img.shields.io/badge/MongoDB-7.0%2B-47A248?logo=mongodb&logoColor=white)](https://www.mongodb.com/)
[![PWA](https://img.shields.io/badge/PWA-Mobile--First-5A0FC8)](https://web.dev/progressive-web-apps/)

**Go (Golang)**, **Fiber v2** ve **MongoDB** kullanılarak geliştirilmiş; multi-tenant mimariye, 4 katmanlı rol bazlı yetkilendirmeye (RBAC), FIFO veresiye tahsilatına, kamera/USB barkod taramaya ve termal fiş yazdırma desteğine sahip modern stok, POS ve veresiye yönetim sistemi.

---

## 🚀 Öne Çıkan Özellikler

- **Multi-Tenant Mimari:** Her market/mağaza verisi `tenant_id` izolasyonu ve lisans süresi kontrolü ile yönetilir.
- **ACID Transaction Desteği:** MongoDB Replica Set üzerinde satış, stok düşümü, veresiye borç güncelleme, iade/iptal ve mal girişi işlemlerinde veri bütünlüğü korunur (standalone MongoDB ortamında da otomatik fallback ile çalışır).
- **Hassas Finansal Hesaplamalar:** Fiyat, tutar, kâr ve bakiye alanlarında yuvarlama hatalarını önlemek için MongoDB `Decimal128` ve özel `utils/decimal.go` yardımcıları kullanılır.
- **FIFO Veresiye Tahsilatı:** Müşteri ödemeleri en eski ödenmemiş satış kaydından başlayarak (First-In, First-Out) dağıtılır.
- **Otomatik İade & Mal Girişi Reversalı:** Satış iptal edildiğinde stok ve müşteri veresiye bakiyesi geri yüklenir; mal girişi silindiğinde stok ve tedarikçi bakiyesi geri alınır.
- **Mobile-First POS & PWA:** USB barkod okuyucu ve `html5-qrcode` kamera tarama desteği, karanlık/aydınlık tema, 80mm termal fiş yazdırma (`window.print`) ve Service Worker önbellekleme.
- **Çoklu Dil (i18n):** Türkçe (`tr`), Rusça (`ru`) ve Türkmence (`tk`) arayüz desteği. Varsayılan para birimi: `₼`.
- **Auto-TLS / HTTPS:** Mobil cihazlarda kamera erişimi için `ENABLE_HTTPS=true` ile otomatik self-signed sertifika (`cert.pem`, `key.pem`) üretimi ve HTTP → HTTPS yönlendirmesi.

---

## 🧱 Teknoloji Yığını & Dizin Yapısı

- **Backend:** Go 1.22+, Fiber v2, `golang-jwt/jwt/v5`, `mongo-driver`, `bcrypt`, `godotenv`
- **Frontend:** Vanilla JS (ES Modules), CSS3 (Mobile-First, Dark/Light tema), PWA (`manifest.json`, `sw.js`), `html5-qrcode`
- **Veritabanı:** MongoDB 7+ (Docker Compose ile tek komutla Replica Set `rs0`)

```text
stok_takip_go/
├── cmd/
│   ├── server/main.go          # Uygulama giriş noktası (HTTP/HTTPS, Fiber, DI)
│   └── seed/main.go            # Örnek market, ürün, müşteri ve satış verisi yükleyici
├── internal/
│   ├── config/                 # .env yapılandırma yükleyici
│   ├── database/               # MongoDB bağlantısı ve multi-tenant index tanımları
│   ├── handlers/               # REST API HTTP handler'ları ve router
│   ├── middleware/             # JWT doğrulama, RBAC, HTTPS redirect, logger
│   ├── models/                 # Veri modelleri (Tenant, User, Product, Sale, vb.)
│   ├── services/               # İş mantığı (POS, FIFO tahsilat, raporlama, iade)
│   └── utils/                  # Decimal128 yardımcıları, TLS sertifika üretimi, pagination
├── public/                     # Statik SPA & PWA dosyaları
│   ├── customer-portal/        # Müşteri salt-okunur borç/fiş takip portalı
│   ├── icons/                  # PWA uygulama ikonu
│   └── js/                     # Modüler frontend görünümleri (POS, Ürünler, Müşteriler, Raporlar, Marketler)
├── docker-compose.yml          # MongoDB 7 Replica Set (rs0) tanımı
├── .env.example                # Örnek ortam değişkenleri
└── KULLANIM_KILAVUZU.md        # Detaylı kurulum, çalıştırma ve sorun giderme rehberi
```

---

## 🔐 Yetkilendirme Mimarisi (4 Katmanlı RBAC)

| Rol | Yetki Seviyesi | Erişim Hakları |
|---|---|---|
| `super_admin` | Uygulama Sahibi | Tüm marketleri (Tenants) oluşturur, lisans sürelerini günceller, askıya alır veya siler. |
| `store_admin` | Market Sahibi | Ürün, kategori, tedarikçi, müşteri, mal girişi, gider yönetimi, satış iadesi ve finansal raporlar. |
| `seller` | Satıcı / Kasiyer | POS satış ekranı, barkod okutma, müşteri ekleme, FIFO veresiye tahsilatı, ürün listeleme. |
| `customer` | Müşteri Portalı | `/customer-portal/` üzerinden yalnızca kendi veresiye borcunu, geçmiş fişlerini ve ödemelerini görür. |

---

## 🛠️ Kurulum & Hızlı Başlangıç

### Gereksinimler

- [Go 1.22+](https://go.dev/dl/)
- [Docker & Docker Compose](https://www.docker.com/) (veya harici MongoDB / MongoDB Atlas)

### 1. Ortam Değişkenlerini Hazırlama

```bash
cp .env.example .env
```

Windows PowerShell için:

```powershell
Copy-Item .env.example .env
```

> Güvenlik için canlı ortamlarda `.env` içindeki `JWT_SECRET` ve `SEED_ADMIN_PASSWORD` değerlerini mutlaka değiştirin. `.env` dosyası `.gitignore` ile korunmaktadır ve Git'e dahil edilmez.

### 2. MongoDB'yi Başlatma (Docker Replica Set)

```bash
docker compose up -d
```

### 3. Bağımlılıkları İndirme ve Sunucuyu Başlatma

```bash
go mod tidy
go run cmd/server/main.go
```

Sunucu varsayılan olarak `http://localhost:3000` adresinde açılır (`ENABLE_HTTPS=true` ise `https://localhost:3443`).

### 4. Demo Verisi Yükleme (Opsiyonel)

Test için örnek bir market (`Gülşat Süpermarket`), barkodlu ürünler, veresiye borçlu müşteriler ve demo kullanıcılar eklemek için:

```bash
go run cmd/seed/main.go
```

#### Demo Kullanıcı Hesapları

| Rol | Kullanıcı Adı | Şifre | Kaynak |
|---|---|---|---|
| Super Admin | `admin` | `admin123` | Sunucu ilk çalıştırmada otomatik oluşturur |
| Market Sahibi (`store_admin`) | `gulsat_admin` | `pass123` | `cmd/seed/main.go` |
| Kasiyer (`seller`) | `kasiyer1` | `pass123` | `cmd/seed/main.go` |
| Müşteri (`customer`) | `ahmet_musteri` | `pass123` | `cmd/seed/main.go` |

---

## ⚙️ Ortam Değişkenleri (`.env`)

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `MONGODB_URI` | `mongodb://localhost:27017/?replicaSet=rs0` | MongoDB bağlantı adresi |
| `DB_NAME` | `stok_takip` | Veritabanı adı |
| `JWT_SECRET` | `default-secret-change-me` | JWT imzalama anahtarı (en az 32 karakter önerilir) |
| `JWT_EXPIRY_HOURS` | `72` | Token geçerlilik süresi (saat) |
| `HTTP_PORT` | `3000` | HTTP sunucu portu |
| `HTTPS_PORT` | `3443` | HTTPS sunucu portu |
| `ENABLE_HTTPS` | `false` | `true` yapıldığında HTTPS + HTTP yönlendirme aktif olur |
| `TLS_CERT_FILE` | `""` | Özel TLS sertifika yolu (boşsa `AUTO_TLS` kullanılır) |
| `TLS_KEY_FILE` | `""` | Özel TLS anahtar yolu |
| `AUTO_TLS` | `true` | Sertifika yolu verilmezse otomatik `cert.pem` / `key.pem` üretir |
| `DEFAULT_CURRENCY` | `₼` | Varsayılan para birimi |
| `DEFAULT_LANG` | `tr` | Varsayılan dil (`tr`, `ru`, `tk`) |
| `SEED_ADMIN_USERNAME` | `admin` | İlk Super Admin kullanıcı adı (`SUPER_ADMIN_USERNAME` de desteklenir) |
| `SEED_ADMIN_PASSWORD` | `admin123` | İlk Super Admin şifresi (`SUPER_ADMIN_PASSWORD` de desteklenir) |

---

## 🌐 REST API Endpoint Özeti (`/api/v1`)

| Grup | Method & Yol | Yetki | Açıklama |
|---|---|---|---|
| **Auth** | `POST /auth/login` | Public | JWT token ile giriş |
| | `GET /auth/me` | Authenticated | Aktif kullanıcı profili |
| **Tenants** | `GET / POST /admin/tenants` | `super_admin` | Marketleri listele / yeni market & admin oluştur |
| | `PUT / DELETE /admin/tenants/:id` | `super_admin` | Market güncelle / askıya al / sil |
| **Ürünler** | `GET /products`, `GET /products/barcode/:barcode`, `GET /products/low-stock` | `store_admin`, `seller` | Ürün arama, barkod sorgulama, düşük stoklar |
| | `POST / PUT / DELETE /products(/:id)` | `store_admin` | Ürün ekle / güncelle / sil |
| **Kategoriler** | `GET /categories`, `POST / PUT / DELETE /categories(/:id)` | `seller` (GET), `store_admin` | Kategori yönetimi |
| **Satış (POS)** | `GET / POST /sales` | `store_admin`, `seller` | Satış geçmişi & POS satışı oluşturma |
| | `POST /sales/:id/refund` | `store_admin` | Satış iptali/iadesi (stok & veresiye geri yükleme) |
| **Tedarik** | `GET / POST / PUT / DELETE /suppliers(/:id)` | `store_admin` | Tedarikçi yönetimi |
| | `GET / POST / DELETE /purchases(/:id)` | `store_admin` | Mal girişi ve stok/bakiye reversalı ile silme |
| **Müşteriler** | `GET / POST / PUT /customers(/:id)` | `store_admin`, `seller` | Müşteri yönetimi |
| | `POST /customers/:id/pay`, `GET /customers/:id/sales`, `GET /customers/:id/payments` | `store_admin`, `seller` | FIFO veresiye tahsilatı ve hesap hareketleri |
| **Gider & Rapor** | `GET / POST / DELETE /expenses(/:id)` | `store_admin` | İşletme giderleri |
| | `GET /reports/dashboard` | `store_admin` | Günlük/haftalık/aylık ciro, kâr, kasa ve düşük stok raporu |
| **Müşteri Portalı** | `GET /customer-portal/summary`, `/purchases`, `/payments` | `customer` | Müşteriye özel borç, alışveriş ve ödeme geçmişi |

---

## 🧪 Test & Derleme

Birim testleri ve statik kontrolleri çalıştırmak için:

```bash
go vet ./...
go test -v ./...
```

Production binary derlemek için:

```bash
go build -o stok_takip ./cmd/server
```

Daha ayrıntılı çalıştırma ve sorun giderme adımları için [KULLANIM_KILAVUZU.md](KULLANIM_KILAVUZU.md) dosyasına göz atabilirsiniz.
