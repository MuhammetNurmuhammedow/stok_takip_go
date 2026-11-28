# 📘 Stok & POS Sistemi — Kurulum, Çalıştırma, Kapatma ve Yeniden Başlatma Kılavuzu

Bu belge, sistemin nasıl kurulacağını, çalıştırılacağını, durdurulacağını ve yeniden başlatılacağını adım adım açıklar.

---

## 📋 Ön Gereksinimler

| Yazılım | Minimum Versiyon | Kontrol Komutu |
|---------|-----------------|----------------|
| Go | 1.22+ | `go version` |
| MongoDB | 7.0+ (Docker veya Atlas) | `mongod --version` veya Docker |
| Docker Desktop | (Opsiyonel - Lokal MongoDB için) | `docker --version` |

---

## 1️⃣ İlk Kurulum (Sadece Bir Kez)

Proje kök dizinine geçin (`stok_takip_go/`).

### A) .env Dosyası Oluşturma

`.env.example` dosyasını kopyalayıp `.env` olarak kaydedin ve kendi ortamınıza göre düzenleyin:

```powershell
Copy-Item .env.example .env
```

Linux / macOS için:

```bash
cp .env.example .env
```

`.env` dosyası örneği:

```env
# MongoDB
MONGODB_URI=mongodb://localhost:27017/?replicaSet=rs0
DB_NAME=stok_takip

# JWT
JWT_SECRET=change-me-to-a-strong-secret-key-at-least-32-chars
JWT_EXPIRY_HOURS=72

# Server
HTTP_PORT=3000
HTTPS_PORT=3443
ENABLE_HTTPS=false
TLS_CERT_FILE=
TLS_KEY_FILE=
AUTO_TLS=true

# Defaults
DEFAULT_CURRENCY=₼
DEFAULT_LANG=tr

# Super Admin (İlk açılışta otomatik oluşturulur)
SEED_ADMIN_USERNAME=admin
SEED_ADMIN_PASSWORD=admin123
```

> **Not:** MongoDB Atlas kullanıyorsanız `MONGODB_URI` satırını Atlas bağlantı dizesiyle değiştirin:
> `MONGODB_URI=mongodb+srv://kullanici:sifre@cluster.mongodb.net/stok_takip`

### B) Go Bağımlılıklarını İndirme

```powershell
go mod tidy
```

---

## 2️⃣ MongoDB Başlatma

### Yöntem A: Docker ile Lokal MongoDB (Önerilen)

```powershell
# Docker Desktop'ın açık olduğundan emin olun
docker compose up -d
```

Kontrol:
```powershell
docker ps
# "stok_takip_mongo" container'ı healthy / running olmalı
```

### Yöntem B: MongoDB Atlas (Bulut)

`.env` dosyasındaki `MONGODB_URI` değerini Atlas URI'niz ile değiştirin. Docker gerekmez.

### Yöntem C: Lokal MongoDB (Kurulu ise)

Eğer MongoDB bilgisayarınıza kuruluysa, Replica Set modunda başlatın:
```powershell
mongod --replSet rs0 --dbpath C:\data\db
```

---

## 3️⃣ Demo Verisi Yükleme (Opsiyonel)

Test amaçlı örnek market (`Gülşat Süpermarket`), ürünler, müşteriler ve kullanıcı hesapları oluşturmak için:

```powershell
go run cmd/seed/main.go
```

---

## 4️⃣ Sistemi Çalıştırma

### A) Geliştirme Modunda (`go run`)

```powershell
go run cmd/server/main.go
```

Başarılı çıktı:
```
🔑 Super Admin verified/seeded
🚀 HTTP Server listening on http://localhost:3000
```

### B) Derlenmiş Binary ile (Production)

```powershell
# Derleme (Windows)
go build -o stok_takip.exe cmd/server/main.go

# Çalıştırma
.\stok_takip.exe
```

### C) Erişim

Tarayıcınızı açın:
- **HTTP:** http://localhost:3000
- **HTTPS:** https://localhost:3443 (`ENABLE_HTTPS=true` ise)

İlk giriş bilgileri:
- **Kullanıcı Adı:** `admin`
- **Şifre:** `admin123`

---

## 5️⃣ Sistemi Durdurma (Kapatma)

### Go Sunucusunu Durdurmak

Terminal penceresinde `Ctrl + C` tuşlarına basın.

### MongoDB Docker Container'ını Durdurmak

```powershell
docker compose down
```

> **Not:** `docker compose down` veritabanı verilerini SILMEZ. Veriler `mongodb_data` Docker volume'ında kalır.

---

## 6️⃣ Veritabanını Sıfırlama (Tüm Verileri Silme)

> ⚠️ **DİKKAT:** Bu işlem TÜM verileri kalıcı olarak siler!

```powershell
# Docker volume'unu sil
docker compose down -v

# Tekrar başlat (boş veritabanı ile)
docker compose up -d
go run cmd/server/main.go
```

---

## 7️⃣ HTTPS Modunu Etkinleştirme (Mobil Kamera Barkod Tarama İçin)

`.env` dosyasında:
```env
ENABLE_HTTPS=true
AUTO_TLS=true
```

Sunucu `TLS_CERT_FILE` / `TLS_KEY_FILE` boş ise otomatik olarak `cert.pem` ve `key.pem` self-signed sertifikaları oluşturur ve HTTP isteklerini HTTPS portuna yönlendirir. Tarayıcıda `https://localhost:3443` adresini açıp güvenlik uyarısını onaylayın.

---

## 8️⃣ Sık Karşılaşılan Sorunlar

| Sorun | Çözüm |
|-------|-------|
| `Failed to connect to MongoDB` | MongoDB çalışıyor mu? `docker ps` ile kontrol edin. |
| `missing go.sum entry` | `go mod tidy` komutunu çalıştırın. |
| Port 3000 meşgul | `.env` dosyasında `HTTP_PORT=3001` yapın. |
| Kamera barkod çalışmıyor | HTTPS modunu etkinleştirin (bkz. Bölüm 7). |
| Docker hata veriyor | Docker Desktop'ı açın ve yeniden deneyin. |

---

## 📱 Mobil Erişim (Aynı Ağda)

Bilgisayarınızın IP adresini öğrenin (`ipconfig` veya `hostname -I`), ardından telefonunuzdan `http://BILGISAYAR_IP:3000` (veya HTTPS açıksa `https://BILGISAYAR_IP:3443`) adresini açın.

---

## 🔑 Varsayılan & Demo Giriş Bilgileri

| Rol | Kullanıcı Adı | Şifre | Açıklama |
|-----|---------------|-------|----------|
| Super Admin | `admin` | `admin123` | Sunucu ilk açılışta oluşturur |
| Market Sahibi (`store_admin`) | `gulsat_admin` | `pass123` | `cmd/seed` çalıştırılınca oluşur |
| Kasiyer (`seller`) | `kasiyer1` | `pass123` | `cmd/seed` çalıştırılınca oluşur |
| Müşteri (`customer`) | `ahmet_musteri` | `pass123` | `cmd/seed` çalıştırılınca oluşur |
