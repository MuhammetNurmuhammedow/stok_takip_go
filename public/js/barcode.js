import { api } from './api.js';

export class BarcodeScanner {
  constructor(onScanCallback) {
    this.onScan = onScanCallback;
    this.html5QrCode = null;
    this.buffer = '';
    this.lastKeyTime = 0;

    // Attach USB Barcode reader listener
    this.handleKeyDown = (e) => {
      // Ignore if active element is a text input (except barcode input)
      const activeEl = document.activeElement;
      if (activeEl && activeEl.tagName === 'INPUT' && activeEl.id !== 'pos-barcode-input') {
        return;
      }

      const currentTime = Date.now();
      if (currentTime - this.lastKeyTime > 50) {
        this.buffer = ''; // Reset buffer if typing speed is human (>50ms between keys)
      }
      this.lastKeyTime = currentTime;

      if (e.key === 'Enter') {
        if (this.buffer.length > 2) {
          e.preventDefault();
          this.onScan(this.buffer);
          this.buffer = '';
        }
      } else if (e.key.length === 1) {
        this.buffer += e.key;
      }
    };
    window.addEventListener('keydown', this.handleKeyDown);
  }

  async destroy() {
    if (this.handleKeyDown) {
      window.removeEventListener('keydown', this.handleKeyDown);
      this.handleKeyDown = null;
    }
    await this.stopCamera();
  }

  // Camera Barcode scanner using html5-qrcode
  async startCamera(elementId) {
    if (typeof Html5Qrcode === 'undefined') {
      api.showToast('Kamera barkod kütüphanesi yüklenemedi', 'error');
      return;
    }

    try {
      this.html5QrCode = new Html5Qrcode(elementId);
      await this.html5QrCode.start(
        { facingMode: 'environment' }, // Rear camera
        { fps: 15, qrbox: { width: 250, height: 150 } },
        (decodedText) => {
          this.onScan(decodedText);
          this.stopCamera();
        },
        () => {} // Silent scan error
      );
    } catch (err) {
      api.showToast('Kamera açılamadı. HTTPS veya kamera iznini kontrol edin.', 'error');
    }
  }

  async stopCamera() {
    if (this.html5QrCode && this.html5QrCode.isScanning) {
      await this.html5QrCode.stop();
      this.html5QrCode = null;
    }
  }
}
