## Git Workflow
- Setelah setiap tugas atau fitur selesai dikerjakan dan terverifikasi tanpa error, selalu buat `git commit` dengan pesan commit yang jelas (Conventional Commits).

# Aturan AI untuk pesan commit Git

Gunakan **Conventional Commits 1.0.0** saat menulis atau meninjau pesan commit. Dasarkan pesan pada diff atau ringkasan perubahan yang diberikan. Jika kamu bekerja langsung di repositori, gunakan perubahan yang akan masuk ke commit. Untuk perubahan yang sudah di-stage, periksa `git diff --cached`. Jika pengguna hanya meminta pesan commit, keluarkan teks siap tempel tanpa pengantar atau pagar kode.

## Tulis judul commit

```text
<type>[(<scope>)][!]: <deskripsi>

<body opsional>

<footer opsional>
```

Tanda `[]` menandai bagian opsional dan `<>` menandai isian. Judul saja sudah cukup untuk perubahan sederhana, misalnya `docs: perjelas cara menjalankan migrasi`.

- **Tipe wajib.** Awali judul dengan kata benda yang menunjukkan jenis perubahan, misalnya `feat` atau `fix`.
- **Scope opsional.** Gunakan kata benda yang menamai bagian repositori dan apit dengan tanda kurung, seperti `(auth)`, `(api)`, atau `(impor)`.
- **Deskripsi wajib.** Setelah tipe, scope, dan penanda `!` jika digunakan, tulis titik dua dan satu spasi. Langsung ringkas perubahan konkret dalam satu baris. Contoh lengkapnya adalah `fix(impor): pertahankan nol di awal NISN saat membaca CSV`.
- Ikuti bahasa dan gaya penulisan repositori. Saat memvalidasi struktur, terima variasi kapitalisasi pada tipe, scope, dan token footer biasa. Jika repositori belum memiliki konvensi kapitalisasi, utamakan tipe berhuruf kecil.

## Pilih tipe berdasarkan tujuan perubahan

| Tipe | Kapan digunakan |
| --- | --- |
| `feat` | Wajib untuk penambahan fitur pada aplikasi atau pustaka. |
| `fix` | Wajib untuk perbaikan bug. |
| `docs` | Memperbarui dokumentasi. |
| `style` | Merapikan format kode, misalnya indentasi atau spasi. |
| `refactor` | Menata ulang kode sambil mempertahankan perilakunya. |
| `perf` | Meningkatkan kinerja, misalnya mengurangi jumlah kueri. |
| `test` | Menambah atau memperbaiki pengujian. |
| `build` | Mengubah sistem build atau dependensi proyek. |
| `ci` | Mengubah konfigurasi atau alur continuous integration. |
| `chore` | Melakukan pemeliharaan rutin repositori. |
| `revert` | Membatalkan perubahan dari satu atau beberapa commit sebelumnya. |

Tipe selain `feat` dan `fix` merupakan pilihan. Tim boleh memakai tipe tambahan sesuai konvensi repositori. Jika fitur baru disertai pengujiannya dalam satu commit, gunakan `feat`. Jika perubahan memiliki tujuan yang dapat berdiri sendiri, seperti menambah fitur dan memperbaiki bug lain, pisahkan menjadi beberapa commit bila memungkinkan.

## Tandai perubahan yang memutus kompatibilitas

Periksa apakah pengguna API atau konfigurasi lama perlu menyesuaikan kode atau pengaturannya. Jika ya, tandai *breaking change* pada commit jenis apa pun. Gunakan salah satu atau kedua cara berikut.

1. Letakkan `!` **tepat sebelum titik dua** dan jelaskan perubahan yang memutus kompatibilitas di judul. Contohnya `feat(api)!: ganti parameter page dengan cursor pada daftar transaksi`. Bentuk tanpa scope juga valid, seperti `build!: naikkan versi minimum Node.js untuk build menjadi 18`.
2. Tambahkan footer `BREAKING CHANGE: <deskripsi>`. Gunakan huruf kapital, titik dua, dan satu spasi. Bentuk `BREAKING-CHANGE: <deskripsi>` memiliki arti yang sama. Jelaskan perilaku lama yang terdampak dan cara beradaptasi jika diketahui.

```text
fix(config): dahulukan variabel lingkungan saat membaca konfigurasi

BREAKING CHANGE: Jika kunci yang sama ada di berkas dan di lingkungan, nilai dari
lingkungan kini digunakan. Hapus variabel tersebut untuk memakai nilai dari berkas.
```

Untuk **Semantic Versioning (SemVer)**, perubahan yang memutus kompatibilitas berarti **MAJOR** apa pun tipenya. Untuk perubahan yang tetap kompatibel, `feat` berarti **MINOR** dan `fix` berarti **PATCH**. Dampak tipe lain pada versi mengikuti kebijakan rilis proyek.

## Tambahkan body dan footer bila diperlukan

- Mulai body setelah satu baris kosong dari judul. Gunakan paragraf bebas untuk menjelaskan alasan atau konteks yang belum terlihat dari judul.
- Letakkan blok footer setelah satu baris kosong dari body, atau dari judul bila body dihilangkan. Tulis setiap footer baru di baris tersendiri.
- Untuk footer biasa, gunakan `Token: nilai` atau `Token #nilai`. Gunakan tanda hubung untuk token yang terdiri dari beberapa kata, misalnya `Reviewed-by`. Token khusus `BREAKING CHANGE` boleh mengandung spasi.
- Nilai footer boleh memuat spasi dan beberapa baris. Nilainya berakhir ketika baris berikutnya memulai pasangan token dan pemisah yang valid. Cantumkan nomor isu, identitas peninjau, dan SHA hanya jika didukung oleh konteks yang tersedia.

```text
fix(pencarian): cegah respons lama menimpa hasil terbaru

Saat pengguna mengetik cepat, respons dari pencarian sebelumnya bisa tiba
belakangan dan mengganti hasil yang sedang ditampilkan.

Simpan ID permintaan terakhir dan tampilkan respons yang cocok dengan ID itu.

Fixes #42
Refs: #51
```

## Tangani revert dan squash

Saat membatalkan commit, utamakan tipe `revert` dan cantumkan SHA commit asal yang diketahui pada footer `Refs:`. Penentuan versi untuk revert mengikuti kebijakan rilis proyek.

```text
revert(pencarian): pulihkan urutan hasil sebelumnya

Refs: 676104e, a215868
```

Untuk *squash merge*, tulis pesan yang merangkum hasil akhir seluruh perubahan dalam pull request. Jika tipe yang keliru diketahui sebelum penggabungan atau rilis, perbaiki pesannya. Untuk commit yang sudah dirilis, ikuti prosedur koreksi proyek.

Diadaptasi ke dalam bahasa Indonesia sebagai instruksi untuk AI dari [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/), berlisensi [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).


- Jangan tambahkan trailer `Co-Authored-By` atau atribusi AI apa pun pada pesan commit.
