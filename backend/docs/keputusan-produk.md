# Keputusan produk dan catatan rilis

## Keputusan yang masih diperlukan

Setiap baris sudah punya perilaku default di kode. Ubah bila tim memutuskan lain.

| # | Keputusan | Default yang dipakai sekarang | Pemilik |
|---|---|---|---|
| 1 | Login perangkat kedua | Menggantikan sesi lama | Produk |
| 2 | Pemicu tanggal mulai hak kelas | Diisi Admin (`starts_at`), default saat dicatat; tidak otomatis dari jadwal atau pembayaran | Produk |
| 3 | Integrasi video | Berkas MP4/WebM diunggah ke server; durasi diisi Admin; progres dilaporkan pemutar | Agha |
| 4 | Kriteria selesai menonton | 90% durasi, kecepatan paling tinggi 2× + 5 detik. Klien yang memalsukan laporan dengan tempo wajar tidak terdeteksi | Agha |
| 5 | Pemetaan skor ke level | Aturan `level_rules` per set. Pre-test pengembangan (4 soal) hanyalah contoh, tidak dibuat di production | Tim bahasa |
| 6 | Pre-test ulang | Hanya sekali; belum ada operasi Admin untuk mereset | Produk, tim bahasa |
| 7 | Speaking | Hanya kategori; tanpa format soal, jawaban, atau penilaian | Tim bahasa |
| 8 | Durasi dan skor mock test | 35 / 25 / 55 menit (bisa diubah per bagian) dan tabel konversi yang sudah ada | Tim asesmen |
| 9 | Urutan bagian | Listening, Structure, Reading (bisa diubah per paket) | Tim asesmen |
| 10 | Selesai saat waktu habis atau ada jawaban kosong | Tes berakhir, tetapi **tidak** memenuhi syarat ekspor | Tim asesmen |
| 11 | Isi "pembahasan" di PDF | Memuat kunci, pada kedua mode | Tim asesmen |
| 12 | Kapan kunci boleh ditinjau | Segera setelah percobaan selesai | Tim asesmen |
| 13 | Pelanggaran saat tes | Aturan lama dipertahankan: 2 *strike* mengakhiri tes; jeda antarbagian maksimal 10 detik; tanpa *grace period* | Tim asesmen |
| 14 | Cakupan paket langganan | Dicatat per hak (`features`); belum ada katalog paket atau integrasi pembayaran | Produk |
| 15 | Akses setelah hak berakhir | Katalog dan skor sendiri tetap terbaca; soal, media, peninjauan, dan PDF ditolak | Produk |
| 16 | Definisi aktivitas belajar (untuk *streak*) | Lihat [operasi.md](api/operasi.md#ringkasan-dan-blog); zona waktu dari `APP_TIMEZONE` | Produk |
| 17 | Materi di bawah level pre-test | Terbuka tanpa syarat video dan kuis (perilaku penempatan lama dipertahankan) | Produk, tim bahasa |

## Dampak saat dipasang pada data lama

- Semua pengguna harus login ulang.
- Pengguna tanpa hak akses tidak bisa lagi membuka materi, latihan, dan mock test. Catat hak mereka sebelum rilis.
- Level hanya berasal dari pre-test; pengguna lama tampil "belum mengikuti".
- Materi lama menjadi draf sampai video dan kuisnya lengkap. Seeder non-production menerbitkan materi contoh.
- Percobaan yang sedang berjalan mengikuti jam server yang baru. Jangan ubah urutan bagian selama percobaan lama itu
  masih berjalan, karena percobaan tersebut belum menyimpan jadwalnya.
- Paket yang sudah punya percobaan terkunci; salin untuk mengubahnya.
- Migrasi dijalankan oleh `cmd/migrate` atau saat API start. Cadangkan basis data lebih dulu.

## Perubahan yang perlu diikuti frontend

- Path `/api/exams/...` menjadi `/api/tryout_toefl_itp/...`.
- `POST /api/learn/{lesson}/quiz` diganti jawaban per soal; tambah pelaporan progres video.
- Tangani 401 karena sesi digantikan dan 403 karena hak akses atau prasyarat.
- Bagian mock test bisa berpindah sendiri saat tenggat; baca keadaan dari server.
- Konten terbit menolak perubahan (409); sediakan alur salin.

## Belum tersedia

- CRUD Admin untuk artikel Blog (hanya baca; isi dari sumber yang ada).
- Reset pre-test.
- Pembersihan berkas audio atau video yatim selain saat diganti atau dihapus.
