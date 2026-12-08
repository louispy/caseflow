# TASK-2: Buka tiket saat COD yang diterima tidak sesuai

**Jenis:** Fitur · **Diminta oleh:** Finance

## Tujuan

Untuk paket cash-on-delivery (COD), kurir menerima uang dari penerima. Jika
jumlah yang diterima untuk paket yang sudah terkirim berbeda dari jumlah yang
seharusnya, Finance butuh CS untuk segera menyelidikinya.

## Perilaku yang diharapkan

- Paket yang statusnya `DELIVERED`, punya nilai COD lebih dari nol, dan jumlah
  yang diterima berbeda dari nilai COD tersebut, mendapat satu tiket:
  - kategori `cod-mismatch`
  - prioritas `HIGH`
  - ringkasan berisi kedua jumlah dalam rupiah, contoh:
    `COD mismatch: expected Rp250000, collected Rp200000.`
- Paket non-COD (nilai COD 0) diabaikan.
- Paket yang belum terkirim diabaikan.
- Paket yang sudah punya tiket `cod-mismatch` yang masih terbuka tidak mendapat tiket kedua.

## Batasan

- Tidak ada nama, nomor HP, atau alamat penerima di bagian mana pun dari tiket.

## Selesai jika

- [ ] Ada test untuk: jumlah tidak sesuai, jumlah sama persis, non-COD, belum terkirim.
- [ ] Ada test yang membuktikan ringkasan tidak berisi data penerima.
- [ ] `make check` lolos.
- [ ] Di dashboard, **Find problem parcels** membuka tiket `cod-mismatch` hanya untuk CF1008.
