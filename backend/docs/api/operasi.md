# Operasi API: User dan Admin

Semua path berawalan `/api`. Contoh permintaan dan respons nyata ada di [contoh.md](contoh.md).

## Konvensi

Amplop JSend: `{"status":"success","data":…}` atau `{"status":"fail","data":…}`. `data` pada `fail` berisi `message`
(kadang dengan `redirect`, yaitu path halaman web), atau pesan per field untuk kesalahan validasi. Waktu memakai
RFC3339 UTC. PDF, audio, dan video dikirim sebagai berkas, bukan JSend.

| Status | Arti |
|---|---|
| 401 | Belum login, atau sesi sudah digantikan, di-logout, atau kedaluwarsa |
| 403 | Tidak punya hak akses atau peran, prasyarat belum terpenuhi, atau permintaan lintas situs |
| 404 | Tidak ada, atau bukan milik Anda |
| 409 | Bentrok dengan keadaan: waktu bagian habis, tes sudah selesai, konten terbit tidak boleh diubah |
| 415 / 422 / 429 | Tipe konten salah / validasi / terlalu sering |

Autentikasi memakai cookie `l2_access` dan `l2_refresh`, atau `Authorization: Bearer <access_token>` (berlaku 15
menit; pembaruan hanya lewat cookie `l2_refresh`). Permintaan yang mengubah data harus membawa header `Origin` yang
diizinkan, kecuali klien Bearer tanpa cookie.

**Satu akun, satu sesi.** Login atau registrasi baru menggantikan sesi sebelumnya. Perangkat lama menerima 401 pada
permintaan berikutnya, termasuk saat refresh.

## Hak akses

| Sumber (`kind`) | Cakupan | Masa berlaku |
|---|---|---|
| `subscription` | `features` yang dicatat Admin: `materials`, `practice`, `mock_test` (default ketiganya) | `starts_at` sampai `ends_at` |
| `private_class` | `practice` dan `mock_test` | 12 bulan kalender sejak `starts_at` |

Semua hak yang masih berlaku digabung. Hak diperiksa pada setiap pengiriman materi, media, soal, dan PDF, termasuk
percobaan yang sedang berjalan. Admin selalu lolos. Daftar katalog (`/learn`, `/practice`, `/tryouts`) dan hasil skor
sendiri (`/results/{token}`) tetap bisa dibaca tanpa hak aktif. Pre-test gratis untuk semua akun.

## Operasi User

### Akun

| Operasi | Permintaan |
|---|---|
| Registrasi (selalu peran `user`) | `POST /auth/register` `{name, email, password, password_confirmation}` |
| Login / logout / refresh | `POST /auth/login` `{email, password, remember?}`, `POST /auth/logout`, `POST /auth/refresh` |
| Akun saat ini | `GET /auth/me` |

Lupa password, verifikasi email, profil, dan pengaturan tidak berubah.

### Pre-test

| Operasi | Permintaan |
|---|---|
| Status dan soal | `GET /pretest` → `{taken, level, test}`. `taken:false` berarti belum mengikuti; berbeda dari level `A1` |
| Audio (bila ada) | `GET /pretest/audio` |
| Kirim | `POST /pretest/attempts` `{attempt_id, set_id, answers:[{question_id, selected \| text}]}` → `{score, total, level}` |

`attempt_id` adalah UUID huruf kecil buatan klien. Pre-test hanya sekali: id yang sama mengembalikan hasil tersimpan
(200), percobaan lain ditolak (409). Kunci pre-test tidak pernah dikirim.

### Materi video dan kuis

Urutan: skill (`listening`, `reading`, `writing`) → level (A1…C1) → posisi.

| Operasi | Permintaan |
|---|---|
| Katalog | `GET /learn` |
| Detail (mencatat "terakhir dibuka") | `GET /learn/{lesson}` |
| Video (mendukung `Range`) | `GET /learn/{lesson}/video` |
| Lapor bagian yang ditonton | `POST /learn/{lesson}/progress` `{from, to}` dalam detik |
| Soal kuis, tanpa kunci | `GET /learn/{lesson}/quiz` |
| Jawab satu soal | `POST /learn/{lesson}/quiz/{question}` `{selected}` → benar/salah dan pembahasan |

Video selesai bila bagian yang dilaporkan mencakup 90% durasi dan masuk akal menurut jam server (paling cepat 2×,
ditambah toleransi 5 detik). Kuis terbuka setelah itu. Materi berikutnya terbuka bila video sebelumnya selesai **dan**
ketiga soalnya sudah dijawab, benar atau salah. Jawaban ulang tidak menambah hitungan.

**Pengaruh pre-test.** Semua materi di level **di bawah** hasil pre-test terbuka tanpa prasyarat. Mulai dari level
hasil pre-test ke atas, urutan berlaku per skill: materi pertama tiap skill terbuka, berikutnya menunggu materi
sebelumnya selesai. Tanpa pre-test, urutan dimulai dari A1.

### Latihan mandiri

| Operasi | Permintaan |
|---|---|
| Katalog | `GET /practice?skill=` (`listening`, `reading`, `structure`, `written_expression`, `speaking`) |
| Soal tanpa kunci / audio | `GET /practice/{set}`, `GET /practice/{set}/audio` |
| Kirim jawaban final | `POST /practice/{set}/attempts` `{attempt_id, answers:[…]}` → 201 baru, 200 ulang |
| Hasil tersimpan | `GET /practice-attempts/{id}` (pemilik atau Admin) |
| PDF | `GET /practice/{set}/export` |

Tidak ada batas waktu dan tidak ada draf di server: yang disimpan hanya kiriman final. Pengerjaan baru memakai
`attempt_id` baru. Hasil berisi benar/salah, kunci, pembahasan, dan (Listening) transkrip.

PDF: `listening` hanya transkrip, setelah latihannya dikirim; `structure` soal dan opsi tanpa kunci;
`written_expression` prompt. Kategori lain 404.

### Mock test TOEFL ITP

| Operasi | Permintaan |
|---|---|
| Daftar, detail, riwayat | `GET /tryouts`, `GET /tryouts/{code}`, `GET /tryouts/history` |
| Mulai atau lanjutkan | `POST /tryouts/{code}/start` → `{token}` |
| Keadaan, soal bagian aktif, sisa waktu | `GET /tryout_toefl_itp/{token}` |
| Simpan jawaban | `POST /tryout_toefl_itp/{token}/answer` `{question_id, answer, is_flagged?, time_spent_seconds?, current_index?}` |
| Kirim bagian | `POST /tryout_toefl_itp/{token}/next-section` `{section_id, answers?}` |
| Akhiri tes | `POST /tryout_toefl_itp/{token}/finish` |
| Kejadian dari klien | `POST /tryout_toefl_itp/{token}/events` `{type, stimulus_id?, meta?}` |
| Audio | `GET /tryout_toefl_itp/{token}/stimuli/{stimulus}/audio` |
| Skor / peninjauan | `GET /results/{token}`, `GET /evaluations/{token}` |
| PDF | `GET /tryout_toefl_itp/{token}/export?mode=` |

Nilai `type` kejadian: `visibility_hidden`, `window_blur`, `fullscreen_exit`, `copy_attempt`, `paste_attempt`,
`context_menu`, `audio_play`, `audio_ended`. Server menambahkan `answer_after_deadline` dan `answer_closed_section`.

Urutan dan durasi bagian dikunci saat tes dimulai. `next-section` dipanggil dua kali: sekali mengirim bagian (jeda
maksimal 10 detik), sekali lagi membuka bagian berikutnya; setelah 10 detik bagian berikutnya mulai sendiri. Saat
tenggat lewat, bagian ditutup dan bagian berikutnya mulai tepat pada tenggat itu, juga bila User tidak mengirim apa
pun. Jawaban untuk bagian tertutup ditolak (409) dan dicatat sebagai sinyal.

`/results` memuat `section_outcomes` (`submitted`, `time_up`, `anti_cheat`; bagian yang tidak pernah dibuka tidak
tercantum) dan `export_eligible`. Ekspor hanya bila ketiga bagian `submitted` dan tidak ada jawaban kosong; selain itu
409. Mode:

- `questions_explanations`: soal, kunci, pembahasan, transkrip.
- `all_with_user_answers`: sama, ditambah jawaban User pada percobaan tersebut.

### Ringkasan dan Blog

| Operasi | Permintaan |
|---|---|
| Ringkasan pribadi | `GET /dashboard` |
| Artikel terbit | `GET /posts/{slug}`; daftar *featured* ada di `featured_posts` pada ringkasan |

- `progress.materials_done` / `materials_total`: materi selesai dari materi terbit.
- `progress.practices_done` / `practices_total` dan `access.practices_remaining`: satuannya **set latihan** (bukan
  percobaan) untuk `listening`, `reading`, `structure`.
- `access`: `null` bila tidak ada hak aktif; `coverage` (fitur → berakhir), `days_left`, `remaining {months, days}`.
  `materials_remaining` / `practices_remaining` bernilai `null` bila tidak tercakup.
- `streak`: `active_dates`, `current`, `longest`, dalam zona `APP_TIMEZONE`. Aktivitas belajar: membuka materi,
  melapor tontonan, menjawab kuis, mengirim pre-test atau latihan, memulai dan menyelesaikan mock test.
- `last_activity`: materi yang terakhir dibuka, selesai atau belum.

## Operasi Admin

Semua di bawah `/admin` dan hanya untuk peran `admin` (selain itu 403). Peran admin tidak bisa diberikan lewat API:
`UPDATE users SET role = 'admin' WHERE email = '…';`.

### Peserta dan hak akses

| Operasi | Permintaan |
|---|---|
| Ringkasan agregat | `GET /admin/summary` |
| Peserta / progres per peserta | `GET /admin/users`, `GET /admin/users/{user}/progress` |
| Lihat / beri / cabut hak | `GET`, `POST /admin/users/{user}/access-grants`, `DELETE …/{grant}` |

`POST` hak: `{kind, plan | class_name, features?, starts_at?, ends_at?}`. `starts_at` default sekarang. `ends_at` wajib
untuk langganan dan diabaikan untuk kelas privat.

### Materi video

| Operasi | Permintaan |
|---|---|
| Daftar / detail | `GET /admin/materials`, `GET /admin/materials/{lesson}` |
| Buat draf / ubah, publikasi, tarik | `POST /admin/materials`, `PUT …/{lesson}` `{skill, level, position, title, intro?, minutes?, published}` |
| Unggah / pratinjau video | `POST …/{lesson}/video?duration_seconds=` (field `video`, MP4/WebM ≤ 200 MiB), `GET …/video` |
| Tiga soal kuis | `PUT …/{lesson}/quiz` `{questions:[{prompt, options, correct_index, explanation}]}` |
| Hapus | `DELETE …/{lesson}` (409 bila sudah pernah dibuka) |

Publikasi memerlukan video dan tepat tiga soal lengkap. `duration_seconds` dipercaya dari Admin; server tidak membaca
durasi dari berkas.

### Latihan dan pre-test

| Operasi | Permintaan |
|---|---|
| Daftar / detail dengan kunci | `GET /admin/practice-sets?skill=`, `GET …/{set}` |
| Buat draf / ubah, publikasi, tarik | `POST /admin/practice-sets`, `PUT …/{set}` `{skill, title, passage?, transcript?, level_rules?, active}` |
| Isi soal | `PUT …/{set}/questions` `{questions:[{type, prompt, options, correct_index, accepted, explanation}]}` |
| Audio | `POST …/{set}/audio` (field `audio`, ≤ 20 MiB), `GET …/audio` |
| Salin / hapus draf | `POST …/{set}/duplicate`, `DELETE …/{set}` |

`skill`: `listening`, `reading`, `structure`, `written_expression`, `speaking`, `pretest`. `type`: `mcq` atau
`fill_blank` (`accepted` berisi jawaban yang diterima; huruf besar/kecil diabaikan). Syarat publikasi: Listening =
audio, transkrip, pilihan ganda; Reading = bacaan, pilihan ganda; Structure = soal; Written Expression = prompt di
`passage`; Pre-test = soal dan `level_rules` `[{level, min_percent}]` untuk A2, B1, B2, C1. Konten yang sudah terbit
tidak bisa diubah (409): salin, ubah salinannya, publikasikan, tarik yang lama. Hanya satu pre-test aktif.

### Mock test

Endpoint penyusunan yang sudah ada (`/admin/tryouts`, `…/sections`, `…/stimuli`, `…/questions`,
`/admin/score-conversions`, `…/participants`, `…/item-stats`) tetap dipakai. Durasi diatur per bagian
(`PUT …/sections/{section}`). Tambahan:

| Operasi | Permintaan |
|---|---|
| Urutan bagian | `PUT /admin/tryouts/{tryout}/section-order` `{order:["listening","structure","reading"]}` |
| Salin paket | `POST /admin/tryouts/{tryout}/duplicate` `{code}` |
| Sinyal kecurangan | `GET /admin/tryouts/{tryout}/participants/{token}/events` |

Bagian "Writing" pada spesifikasi adalah bagian `structure` (*Structure and Written Expression*). Setelah paket punya
percobaan, soal, stimulus, audio, dan durasinya terkunci (409): salin paketnya. Urutan bagian masih boleh diubah dan
hanya berlaku untuk percobaan baru.
