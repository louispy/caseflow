# TASK-1: Buka tiket untuk paket yang tertahan

**Jenis:** Fitur · **Diminta oleh:** Operations

## Tujuan

Pelanggan menghubungi CS saat paketnya berhenti bergerak, dan saat itu mereka
sudah kesal. Caseflow harus tahu lebih dulu: jika sebuah paket **tidak punya
scan baru lebih dari 24 jam**, buka tiket supaya CS bisa menindaklanjuti ke hub.

## Di luar cakupan

- Mengirim notifikasi ke pelanggan.
- Mengubah SLA.
- Mengubah dashboard.

## Perilaku yang diharapkan

- Paket yang scan terakhirnya **lebih dari 24 jam yang lalu** dan statusnya
  belum final (bukan `DELIVERED` atau `RETURNED`) mendapat satu tiket:
  - kategori `stuck-parcel`
  - prioritas `NORMAL`
  - ringkasan berisi sudah berapa lama sejak scan terakhir dan di mana, contoh:
    `No scan for 30 hours. Last scan: AT_HUB at Hub Jakarta East.`
- Tepat 24 jam **belum** dianggap tertahan.
- Paket yang belum pernah di-scan sama sekali diabaikan.
- Paket yang sudah punya tiket `stuck-parcel` yang masih terbuka tidak mendapat tiket kedua.
- Paket yang sudah terkirim atau dikembalikan tidak pernah mendapat tiket ini.

## Batasan

- Tidak ada nama, nomor HP, atau alamat penerima di bagian mana pun dari tiket.
- Tidak boleh bergantung pada jam sebenarnya saat test dijalankan.

## Selesai jika

- [ ] Ada test untuk 23 jam 59 menit (tidak ada tiket) dan 24 jam 1 menit (ada tiket).
- [ ] Ada test untuk: belum pernah di-scan, status final, sudah punya tiket terbuka.
- [ ] Ada test yang membuktikan ringkasan tidak berisi data penerima.
- [ ] `make check` lolos.
- [ ] Di dashboard, **Find problem parcels** membuka tiket `stuck-parcel` untuk CF1002,
      CF1004, dan CF1011, tetapi tidak untuk CF1003. Klik sekali lagi tidak membuka tiket baru.
