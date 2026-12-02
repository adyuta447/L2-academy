# PLAN.md: API simulasi bergaya TOEFL ITP untuk L2 Academy

Dokumen ini rencana eksekusi untuk agent yang menulis kode. Kerjakan fase **berurutan F0 → F9**.
Setiap fase bisa dikerjakan tanpa menebak. Kalau rencana diam soal sesuatu, ambil opsi terkecil yang benar
dan tambahkan ke daftar asumsi di §1.2 (nomor lanjutan `A-xx`).

## 00.
- Buatkan docker-compose.yml dan Dockerfile untuk API (postgresql, deployment, dll.)

## 0. Aturan untuk agent pelaksana

- walaupun di plan ini ada untuk frontend. JANGAN SENTUH/EDIT/MODIFY frontend. Kerjakan hanya di folder ini (backend) jangan ke folder lain.
- Baca §1–§5 dan fase yang sedang dikerjakan sebelum menulis kode. §5 adalah kontrak API; jangan menyimpang.
- Semua perintah dijalankan dari `backend/` kecuali disebut lain.
- **Jangan commit.** Jangan ubah `frontend/` di fase mana pun kecuali F8, dan hanya file yang terdaftar di F8.
- Dependency baru yang diizinkan hanya `github.com/pressly/goose/v3` (F1). `golang.org/x/crypto` (bcrypt),
  `github.com/golang-jwt/jwt/v5`, dan `github.com/go-playground/validator/v10` sudah ada di module graph sebagai
  indirect; `go mod tidy` akan menjadikannya direct. **Testify tidak ada di go.mod: pakai `testing` stdlib.**
- Skill yang wajib diikuti: `.claude/skills/gin` (`ShouldBind*`, `http.Server` + `Shutdown`),
  `.agents/skills/golang-error-handling` (wrap `%w`, `errors.Is`/`errors.AsType`, log *atau* return, jangan dua-duanya),
  `golang-database` (tangani not-found eksplisit, context di setiap query, transaksi), `golang-security`
  (cookie, filesystem, secrets), `golang-testing` (table-driven, `t.Run`), `golang-naming`, `golang-code-style`.
- Kode baru memakai `log/slog`, bukan `log.Printf`. Komentar hanya untuk *why* yang tidak terlihat dari kode.
- Fase dianggap selesai bila `go build ./... && go vet ./... && go test ./...` hijau, `go test -tags=integration -p 1 ./...`
  hijau (sejak F1, Postgres harus jalan), dan perintah verifikasi fase itu memberi hasil yang tertulis.

Helper shell untuk contoh `curl` di seluruh dokumen:

```bash
export API=http://localhost:8080 O='Origin: http://localhost:3000' J='Content-Type: application/json'
login() { curl -s -c "/tmp/l2-$1.txt" -H "$O" -H "$J" -d "{\"email\":\"$1@l2-academy.test\",\"password\":\"password123\"}" $API/api/auth/login; }
# pakai: login admin; curl -s -b /tmp/l2-admin.txt $API/api/auth/me | jq
```

---

## 1. Ringkasan dan asumsi

### 1.1 Ringkasan

Backend Go (Gin + GORM + PostgreSQL 17) menyediakan API JSON berformat JSend untuk frontend Next.js 16 yang sudah ada:
auth JWT via cookie httpOnly, profil, dashboard, learn, dan **simulasi bergaya TOEFL ITP Level 1**: 3 section dengan
urutan tetap, 140 soal pilihan ganda A–D, skor skala 310–677, dan level CEFR. Alur ujian sepenuhnya ditentukan server:
deadline section, kunci section, jeda antar section, autosave idempoten, anti-cheat, dan skoring transaksional.
Admin mengelola paket, durasi section, stimulus (passage/audio), soal, tabel konversi skor, serta melihat statistik.
Fitur ini **bukan** produk resmi ETS. Semua konten seed original.

Angka domain (tersimpan sebagai data, lihat Lampiran A):

| Section | Isi | Soal | Waktu | Skala |
|---|---|---|---|---|
| Listening Comprehension | Part A 30 · Part B 8 (2 percakapan) · Part C 12 (3 talk) | 50 | 35 mnt | 31–68 |
| Structure & Written Expression | Structure 15 · Written Expression 25 | 40 | 25 mnt | 31–68 |
| Reading Comprehension | 5 passage × 10 soal | 50 | 55 mnt | 31–67 |
| **Total** | | **140** | **115 mnt** | **310–677** |

Status verifikasi (Desember 2026):
- Jumlah soal, waktu, dan skala per section serta total 310–677 cocok dengan halaman ETS *Test Content*
  (ets.org/toefl/itp/test-content.html, dibaca lewat hasil pencarian karena halaman menolak fetch otomatis).
- Cut score CEFR per section cocok dengan PDF ETS *TOEFL ITP Level 1 score descriptors* (© 2025, dok. 10970):
  Listening 62/55/46/38, Structure 64/53/43/32, Reading 60/55/41/33 (C1/B2/B1/A2).
- Cut score total 620/543/433/343 tercantum di halaman ETS *Scoring* (ets.org/toefl/itp/scoring.html). Angka **627** untuk C1
  berasal dari studi pemetaan 2011 (ETS RM-11-33), yang memakai cut score section berbeda (L 64, S 64, R 63; total B1 460, A2 337).
  **Keputusan:** seed 620/543/433/343 karena konsisten dengan descriptor 2025. Kolom `source` mencatat asal angka.
- Rincian Part (30/8/12, 15/25, 5×10) diambil dari brief. Halaman ETS tidak bisa di-fetch langsung, jadi rincian ini
  disimpan sebagai data di blueprint dan mudah diubah.

### 1.2 Asumsi

| # | Asumsi |
|---|---|
| A-01 | Di UI/API fitur ini disebut "TOEFL ITP-style simulation". Paket seed berjudul "L2 ITP-Style Practice Test 1". Respons result membawa `disclaimer`. Tidak ada klaim resmi. |
| A-02 | Nama tabel `tryouts` dipertahankan karena path `/api/tryouts` tetap. "Section" menggantikan "subtest" di skema dan API. |
| A-03 | Riwayat = `exam_sessions` berstatus `completed`. Tabel `tryout_histories` UTBK tidak dibuat karena akan menduplikasi snapshot skor. Skor dan laporan di-snapshot ke sesi saat finish ("disimpan ke history"). |
| A-04 | Status `expired` UTBK dihapus. Waktu habis di section terakhir menghasilkan `completed` dengan `finish_reason = time_up` dan `completed_at = section_deadline_at`. |
| A-05 | `next-section` berjalan dua langkah: `in_progress → section_break` (section dikunci), lalu `section_break → in_progress` (section berikutnya mulai, timer berjalan). Klien menampilkan hitung mundur 10 detik di antara dua panggilan. Server tidak memaksa durasi jeda minimum atau maksimum. |
| A-06 | Anti-cheat ditegakkan server: dua event `visibility_hidden` saat section aktif membuat sesi di-finish otomatis (`finish_reason = anti_cheat`). Event saat `section_break` dicatat tetapi tidak dihitung strike. |
| A-07 | Audio diputar sekali, ditegakkan secara "soft": endpoint audio hanya melayani stimulus di section listening yang sedang aktif (atau sesi yang sudah selesai, untuk pembahasan). Event `audio_play` kedua untuk stimulus yang sama ditolak 409 lewat unique index. Range request tetap diizinkan karena dibutuhkan browser. Peserta yang memakai devtools tetap bisa merekam audio; risiko ini diterima. |
| A-08 | Prompt soal Listening ditampilkan sebagai teks (penyederhanaan, karena di tes asli prompt diucapkan). `transcript` tidak pernah dikirim sebelum sesi selesai. |
| A-09 | Opsi disimpan di kolom `option_a..option_d` dengan `answer_key CHAR(1)`. Klien mengirim label `"A"`–`"D"`, bukan `answer_id`. |
| A-10 | Markup Written Expression: `[A]segmen[/A] … [D]segmen[/D]`, tepat empat, urut A–D, tanpa nested. Opsi Written Expression diturunkan server dari markup ini. |
| A-11 | Tabel konversi berlaku global per section, tidak per paket. Isi seed adalah perkiraan linear `scaled = min + round(raw × (max − min) / n)` dengan `is_estimate = true`. Mengubah tabel tidak mengubah hasil lama karena skor di-snapshot. |
| A-12 | Paket hanya boleh `is_active = true` bila jumlah soal tiap part sesuai blueprint (A 30, B 8, C 12, structure 15, written_expression 25, reading 50) dan setiap soal listening/reading punya stimulus. Divalidasi saat `PUT`. |
| A-13 | Setelah paket punya minimal satu sesi: menghapus paket/stimulus/soal dan mengubah `answer_key`/`part`/`question_type`/`stimulus_id` ditolak 409. Edit teks, pembahasan, dan durasi tetap boleh. |
| A-14 | Retake diizinkan: `start` setelah sesi selesai membuat sesi baru. Maksimal satu sesi aktif per (user, paket), dijaga partial unique index. |
| A-15 | `start` butuh paket aktif dan waktu sekarang di antara `start_at` dan `end_at` (nilai null berarti terbuka). Sesi yang sudah berjalan tetap boleh diselesaikan setelah jendela tutup. |
| A-16 | Deadline di-snapshot ke `section_deadline_at` saat section mulai. Perubahan durasi oleh admin tidak memengaruhi sesi yang sedang berjalan. |
| A-17 | Level/placement user = CEFR total dari sesi selesai terakhir; tanpa sesi bernilai `null`. Learn lalu memakai A1 sebagai level kerja. Pre-test terpisah di luar cakupan. |
| A-18 | Lesson selesai bila kuis dikirim dengan skor ≥ 2/3 (`score*3 >= total*2`). Level di bawah level kerja: semua lesson terbuka (`done`/`open`). Level kerja, dan level di atasnya yang sudah terbuka: berurutan (`done`, lalu satu `current`, sisanya `locked`). Level di atas level kerja terbuka setelah semua lesson level sebelumnya selesai. Level kerja = placement, atau A1 bila placement null. |
| A-19 | "Practice" = kuis lesson. `practices_total` = jumlah lesson yang punya kuis, `practices_done` = lesson yang kuisnya pernah dikirim. `last_activity` hanya memakai kind `material` karena route frontend `/practice/*` dan `/mock-test/*` belum ada. |
| A-20 | Streak dihitung dari tabel `activity_days`, memakai hari di zona `APP_TIMEZONE` (default `Asia/Jakarta`, sama dengan `format.ts`). Poin +1 untuk kirim kuis, start ujian, dan finish ujian. `activity` = 140 hari terakhir, urut dari terlama ke terbaru. |
| A-21 | `access` (plan atau kelas) dibaca dari tabel `access_grants` tanpa CRUD; diisi lewat seeder atau SQL. |
| A-22 | `AdminSummary` disajikan di `GET /api/dashboard` (field `admin`) tanpa endpoint terpisah. Isinya: `materials` = jumlah lesson, `practice_sets` = lesson berkuis, `mock_tests` = jumlah paket, `active_learners` = user role `user` yang punya `activity_days` dalam 30 hari terakhir. |
| A-23 | Cookie: `l2_access` (Max-Age 900, 15 menit) dan `l2_refresh`, keduanya `Path=/` (agar proxy Next bisa membaca `l2_refresh`), `HttpOnly`, `SameSite=Lax`, `Secure` di production. Login tanpa "remember": refresh cookie berupa session cookie dengan TTL server 7 hari. Dengan "remember": cookie persisten 30 hari. |
| A-24 | Race saat refresh: token yang sudah dirotasi tetapi dipakai lagi ≤ 30 detik setelah rotasi mendapat access token baru tanpa refresh token baru. Lewat 30 detik, seluruh family token dicabut (reuse detection). |
| A-25 | Frontend butuh `src/proxy.ts` (nama baru middleware di Next 16) yang me-refresh access token sebelum server component render. Tanpanya user terlempar ke `/login` setiap 15 menit. Ini satu-satunya file frontend baru, dibuat di F8. **Butuh persetujuan user (lihat §8).** |
| A-26 | `GET /api/auth/me` bersifat publik dan selalu 200 dengan `{user: User \| null, password_rules}`, sama dengan perilaku `demo-api`. |
| A-27 | `confirm-password` stateless: hanya memverifikasi password. Belum ada endpoint yang mensyaratkan konfirmasi ulang, karena hapus akun dan ganti password sudah meminta password. |
| A-28 | Verifikasi email memakai link bertanda tangan HMAC tanpa tabel. `GET /api/auth/email/verify` membalas 302 (pengecualian JSend). Email terverifikasi tidak diwajibkan untuk memakai aplikasi. |
| A-29 | Email: tanpa `SMTP_HOST`, isi email ditulis ke log (khusus development). Di production `SMTP_HOST` wajib diisi; kalau kosong, server gagal start. |
| A-30 | Admin production dibuat lewat register biasa lalu `UPDATE users SET role='admin' WHERE email=…`. Di production seeder tidak membuat akun demo, tetapi konten tetap di-seed. |
| A-31 | Nama field respons memakai snake_case. Satu pengecualian: `GET /api/settings/security` mengembalikan `passwordRules` karena halaman `Security` memakai props itu apa adanya. |
| A-32 | Pagination hanya ada di `GET /api/tryouts/history`, `GET /api/admin/tryouts`, dan `GET /api/admin/tryouts/{tryout}/participants`. Parameter `page` ≥ 1, `per_page` 1–100, default 20. |
| A-33 | Input `start_at`/`end_at` admin menerima RFC3339 atau `YYYY-MM-DDTHH:mm` (dari `datetime-local`, ditafsirkan di `APP_TIMEZONE`). Output waktu selalu RFC3339 UTC dengan akhiran `Z`. |
| A-34 | Halaman `tryout/*` dan `admin/tryouts/*` di frontend tetap salinan UTBK sampai tugas migrasi frontend terpisah. Setelah F6/F7, halaman itu tidak cocok dengan respons TOEFL saat mode non-demo. Pemetaannya ditulis di `docs/api/frontend-migration.md`. Mode demo tidak terpengaruh. |
| A-35 | Tanpa middleware CORS, karena browser selalu lewat rewrite Next (same-origin). |
| A-36 | Audio placeholder seed: satu WAV hening 3 detik di key `audio/placeholder.wav`, dipakai semua stimulus listening, dengan `audio_duration_seconds = 3`. |
| A-37 | Tidak ada percentile, rata-rata nasional, maupun prediksi PTN. Statistik kohort hanya untuk p-value item dan distribusi jawaban A–D. |
| A-38 | Pembahasan (`explanation`) dan konten seed ditulis dalam bahasa Inggris sederhana, sesuai bahasa UI. |
| A-39 | **Frontend tidak disentuh sama sekali**, termasuk `src/proxy.ts` pada A-25 dan F8 (§0 melarang). Dari F8 hanya bagian `backend/docs/api/` yang dikerjakan. Konsekuensi A-25: tanpa `proxy.ts` di frontend, sesi web berakhir setiap 15 menit sampai file itu dibuat; ditulis di `docs/api/frontend-migration.md` sebagai tugas frontend. |
| A-40 | `_ "time/tzdata"` diimpor di `internal/config` (bukan `cmd/api`), agar `migrate`, `seed`, dan test juga memakai zona waktu tertanam. |
| A-41 | Graceful shutdown (`http.Server` + `Shutdown`, timeout 15 dtk) dikerjakan di F0, bukan F9, karena `cmd/api/main.go` ditulis ulang di F0. |
| A-42 | Fungsi refresh di `internal/auth` adalah method `*Tokens` (agar jam bisa disuntik di test), dan `RevokeFamily` menerima token mentah, bukan id. |
| A-43 | Compose menerbitkan Postgres hanya di `127.0.0.1:15432` (menghindari bentrok dengan Postgres lokal lain), dan `TRUSTED_PROXIES` default `127.0.0.1,::1`. Proxy di kontainer lain harus mengisi CIDR-nya; bila tidak, rate limit per-IP melihat IP proxy. |
| A-44 | Pengirim email SMTP ditulis dengan `net/smtp` + dial manual (timeout 15 dtk, STARTTLS wajib, `PlainAuth`) tanpa dependensi baru. Tanpa `SMTP_HOST` (hanya di non-produksi) email ditulis ke log. |
| A-45 | Toolchain lokal Go 1.27 memakai `encoding/json` berbasis jsonv2 yang tidak mengisi nama field pada galat `UnmarshalJSON` kustom (`flexInt`/`flexUint`). Respons 422 memakai kunci `body` di toolchain itu dan nama field di Go 1.26. Test hanya menegaskan 422 dan pesannya. |
| A-46 | Konten paket `ITP-SIM-01` ditulis dari sumber teks biasa lalu dibangun menjadi tiga file JSON di `internal/seed/data/itp-01/`. Huruf kunci ditetapkan secara mekanis (tepat 35 per huruf, tidak ada 4 sama berturut-turut). Test pack menambah dua aturan di luar Lampiran B: opsi benar tidak boleh jadi yang terpanjang di lebih dari 40% soal, dan kata yang dikutip pada soal vocabulary/reference harus ada di paragraf yang disebut. |
| A-47 | Seeder tidak pernah menimpa suntingan admin: paket yang `code`-nya sudah ada dilewati utuh, `score_conversions` dan `cefr_cut_scores` memakai `ON CONFLICT DO NOTHING`. Hanya `audio/placeholder.wav` ditulis ulang bila hilang. |
| A-48 | Karena semua stimulus seed berbagi satu file audio (A-36), file audio hanya boleh dihapus (setelah commit) bila tidak ada baris `stimuli.audio_path` lain yang merujuknya. Berlaku untuk hapus paket, hapus stimulus, dan ganti audio di F5. |
| A-49 | Layanan `seed` di compose memasang volume `uploads` yang sama dengan `api`, karena seeder menulis audio placeholder yang kemudian dilayani API. |
| A-50 | Kode paket dinormalisasi (trim + huruf besar) sebelum divalidasi, jadi `itp-test-02` diterima dan disimpan `ITP-TEST-02` (verifikasi F5 mengirim huruf kecil). |
| A-51 | `start` pada paket yang tidak aktif selalu 404, juga bagi siswa yang punya sesi berjalan; sesi itu tetap bisa dilanjutkan lewat `/api/exams/:token` (R10 hanya mengecualikan jendela waktu, bukan `is_active`). |
| A-52 | `next-section` yang tiba setelah `deadline + 5 s` memicu kunci malas (R2) dan langkah dalam satu request: sesi langsung masuk section berikutnya tanpa layar jeda. Jawaban `answers?` pada request itu dibuang (sudah lewat grace). |
| A-53 | `current_question_index` di-reset ke 0 saat section baru dimulai. `allocated_seconds` = `deadline − section_started_at`, jadi tidak terpengaruh admin yang mengubah durasi (kasus 20). `next_section` dikirim selama masih ada section berikutnya, juga saat `in_progress`. |
| A-54 | `events`: `audio_play` dan `audio_ended` wajib `stimulus_id` audio milik section aktif (selain itu 422 `stimulus_id`, 409 bila sesi sedang jeda); hanya `audio_play` yang sekali-saja (unique index). `meta` harus objek JSON ≤ 1024 byte, selain itu 422 `meta`. |
| A-55 | Urutan fase: F9 (hardening backend) dikerjakan sebelum F8 supaya `docs/api/` menjelaskan perilaku akhir (header, `X-Request-ID`, rate limit). F8 backend (`docs/api/`) belum selesai; bagian frontend F8 tidak dikerjakan (A-39). |

---

## 2. Pemetaan UTBK → TOEFL ITP

### 2.1 Konsep

| UTBK (spec) | TOEFL ITP-style (baru) | Catatan |
|---|---|---|
| `tryouts` (paket) | `tryouts` | `code`, `title`, `description`, `start_at`, `end_at`, `is_active` tetap. Default `is_active=false`. |
| 7 subtes `tryout_subtests` | 3 section `tryout_sections` | `kind ∈ {listening, structure, reading}`, `position` 1–3 tetap, dibuat otomatis saat paket dibuat. |
| `subtest_type`, `category`, `short_label` | `kind`, `title` | category/short_label dihapus. |
| `duration_minutes` DECIMAL | `duration_seconds` INT | API tetap mengekspos `duration_minutes` (angka). |
| `question_count` di subtest (editable) | target per part dari blueprint (read-only) | Admin hanya mengedit judul dan durasi. |
| `stimulus` TEXT per soal | tabel `stimuli` (audio/passage) + `questions.stimulus_id` | Satu stimulus dipakai beberapa soal. |
| `type`: PG / PG kompleks / isian | dihapus: selalu PG 4 opsi | |
| `difficulty` easy/medium/hard | dihapus | Kesulitan empiris = p-value. |
| `tryout_answers` (5 opsi, `correct_answer_id`) | `option_a..d` + `answer_key` | Klien mengirim label. |
| `correct_text_answer` | dihapus | |
| `explain` | `explanation` | |
| `empirical_difficulty_p`, `irt_weight` | `p_value` dihitung on-demand | Tanpa bobot. |
| — | `part` (A/B/C/structure/written_expression), `question_type` (reading) | Untuk breakdown akurasi. |
| `subtest_order_mode`, `subtest_sequence` | dihapus | Urutan tetap L → S → R. |
| `current_subtest_index` | `current_section` (1-based) | |
| status `subtest_break` / `expired` | `section_break` / (dihapus, lihat A-04) | |
| IRT 200–1000, total = rata-rata | tabel konversi 31–68/67, total `round((L+S+R)×10/3)` | 310–677. |
| status label, percentile, PTN | CEFR per section + total | A1 bila di bawah A2. |
| `tryout_histories` | sesi `completed` | A-03. |
| anti-cheat hanya di klien | `POST /exams/{token}/events` + strike server | A-06. |
| — | audio listening play-once, transcript di pembahasan | A-07, A-08. |

### 2.2 Endpoint

| UTBK / `endpoints.ts` sekarang | Baru | Perubahan |
|---|---|---|
| `POST /api/exams/{token}/next-subtest` | `POST /api/exams/{token}/next-section` | Rename; body `{section_id, answers?}`; dua langkah (A-05). |
| `GET/PUT /api/admin/tryouts/{t}/subtests[/{s}]` | `…/sections[/{s}]` | Rename. |
| `…/subtests/{s}/questions[/{q}]` | `…/sections/{s}/questions[/{q}]` | Rename. |
| — | `POST /api/auth/refresh`, `GET /api/auth/email/verify` | Baru. |
| — | `POST /api/exams/{token}/events`, `GET /api/exams/{token}/stimuli/{s}/audio` | Baru. |
| — | `…/sections/{s}/stimuli[/{st}[/audio]]` | Baru (CRUD stimulus + upload audio). |
| — | `GET /api/admin/score-conversions`, `PUT /api/admin/score-conversions/{kind}` | Baru. |
| — | `GET /api/admin/tryouts/{t}/participants`, `GET /api/admin/tryouts/{t}/item-stats` | Baru. |
| — | `GET /api/files/*path` | Baru (avatar publik). |
| Semua path lain di `endpoints.ts` | sama | Hanya envelope JSend yang berubah. |

### 2.3 Field per halaman frontend

Tipe lengkapnya ada di §5.4. Tabel ini menjadi isi `docs/api/frontend-migration.md` (F8).

| Halaman | UTBK (props sekarang) | TOEFL (respons baru) |
|---|---|---|
| `/tryout` | `tryouts[]` | sama, `data.tryouts[]` |
| | `subtests_count`, `actual_questions_count` | `sections_count`; `actual_questions_count` dihapus |
| | `existing_session.status`: `subtest_break`/`expired` | `in_progress`/`section_break`/`completed` |
| | `existing_session.total_score` (float IRT) | int 310–677 + `cefr_level` |
| `/tryout/[code]` | `subtests[]` (`subtest_type`, `short_label`, `category`, `order_index`, `actual_questions_count`) | `sections[]` (`kind`, `title`, `position`, `duration_minutes`, `question_count`, `parts[]`) |
| | pemilih `subtest_order_mode`, body start | dihapus; `POST start` tanpa body |
| | `existing_session.current_subtest_index`, `subtest_order_mode` | `current_section` (1-based); mode dihapus |
| `/tryout/exam/[token]` | `active_subtest` | `active_section` (null saat `section_break`) + `deadline_at` |
| | `next_subtest` | `next_section` + `break_seconds` |
| | `subtest_readonly_sequence[]` | `sections[]` dengan `status` locked/active/upcoming |
| | `session.total_subtests`, `subtest_order_mode` | `session.total_sections`; mode dihapus; + `strikes`, `max_strikes` |
| | `questions[].stimulus` (teks) | `questions[].stimulus_id` + array `stimuli[]` (passage / `audio_url` / `played`) |
| | `question`, `type`, `difficulty`, `subtest_*`, `index`, `question_number` | `prompt`, `number` (per section), `part`, `question_type` |
| | `answers[{id,label,answer}]` | `options[{label,text}]` |
| | `saved_answer_id`, `saved_text`, `is_answered` | `saved_answer` (`"A"`–`"D"`\|null); `is_answered` diturunkan dari situ |
| | body answer `answer_id`, `text_answer` | `answer`; `text_answer` dihapus; respons `remaining_seconds` |
| | anti-cheat lokal, `finish` pada strike ke-2 | `POST events {type:'visibility_hidden'}` → server finish, respons `{finished, redirect}` |
| | — | render markup `[A]…[/A]` sebagai underline berlabel |
| `/tryout/result/[token]` | `subtest_scores[]` (`irt_score`, `scaled_score` IRT, `national_mean`, `status_label`) | `sections[]` (`scaled_score` 31–68/67, `cefr`, `min`, `max`) |
| | `session.national_percentile`, `subtest_order_mode`, `ptn_predictions` | dihapus; + `score {total, cefr, is_estimate}`, `breakdown[]`, `disclaimer` |
| `/tryout/evaluation/[token]` | `subtests[]`, `answers[]` | `sections[]`, `stimuli[]` (+`transcript`), `items[]` |
| | `subtest_question_number`, `question_number` | `number` (per section) |
| | `your_answer_id`, `correct_answer_id`, `answer_options[{id,…}]` | `your_answer`/`correct_answer` (label), `options[{label,text,is_correct,pick_count,pick_percentage}]` |
| | `empirical_difficulty_p`, `irt_weight`, `type`, `difficulty`, `explain` | `p_value`, `part`, `question_type`, `explanation` |
| | query `?subtest=` | `?section=` |
| `/tryout/history` | `histories[]` | `data.items[]` + `meta` (paginated) |
| | `subtest_scores`, `percentile`, `session.subtest_order_mode` | `sections[]`, `cefr_level`, `finish_reason`; `token` di top-level |
| `/admin/tryouts` | `tryouts[]` | `items[]` + `meta`; `subtests_count` → `sections_count`; `target_questions_count` = 140 |
| `/admin/tryouts/create` | `default_subtests[]` | `default_sections[]` (`kind`, `title`, `position`, `duration_minutes`, `question_count`, `parts[]`) |
| `/admin/tryouts/[t]/edit` | `tryout` | `tryout` (sama) |
| `/admin/tryouts/[t]/subtests` | `subtests[]`, body `{title, duration_minutes, question_count}` | `sections[]` + `parts[]` target/aktual; body `{title?, duration_minutes}` |
| `/admin/…/questions` | `subtest`, `answers[]` 5 opsi, `type`, `difficulty`, `correct_text_answer`, `explain` | `section`, `stimuli[]` (untuk pilihan), `options{A..D}`, `answer_key`, `part`, `question_type`, `stimulus_id`, `explanation` |
| baru (frontend belum ada) | — | pengelola stimulus + upload audio, editor tabel konversi, peserta + statistik item |
| `/dashboard`, `/learn`, `/learn/[id]`, `/profile`, `/settings/security`, auth | — | bentuk data sama; hanya envelope JSend |

---

## 3. Arsitektur dan layout folder

Struktur yang ada (`handlers`/`models`/`router`) dipertahankan. Handler memakai GORM langsung untuk CRUD sederhana, sesuai pola sekarang.
Layer tambahan hanya untuk logika yang memang membutuhkannya:

- `internal/toefl`: aturan domain murni tanpa DB (blueprint, konversi, total, CEFR, markup). Paling mudah diuji unit.
- `internal/exam`: state machine sesi ujian, skoring transaksional, dan statistik kohort (butuh DB dan row lock).
- `internal/auth`: JWT, bcrypt, refresh token (rotasi/reuse), tanda tangan link verifikasi.
- `internal/jsend`, `internal/middleware`, `internal/storage`, `internal/mail`: utilitas kecil dengan satu tanggung jawab masing-masing.

Tidak ada repository layer dan tidak ada DI framework. Wiring manual di `cmd/api/main.go`.

```
backend/
├── cmd/
│   ├── api/main.go            # ubah: config error, time.Local=UTC, tzdata, cek migrasi tertunda, wiring, graceful shutdown (F9)
│   ├── migrate/main.go        # baru (F1): up | down | status
│   └── seed/main.go           # baru (F1): jalankan seed.Run
├── internal/
│   ├── config/config.go       # ubah (F0)
│   ├── database/
│   │   ├── database.go        # ubah (F1): hapus Migrate/AutoMigrate
│   │   ├── migrate.go         # baru (F1): goose Provider + embed
│   │   └── migrations/        # 00001_users.sql, 00002_auth.sql, 00003_learn.sql, 00004_toefl.sql
│   ├── jsend/jsend.go         # F0
│   ├── auth/                  # F1 password.go; F2 jwt.go, refresh.go, signed.go
│   ├── middleware/            # F0 bodylimit.go; F2 auth.go, origin.go, ratelimit.go; F9 logger.go
│   ├── mail/mail.go           # F2: Sender, logSender, smtpSender (net/smtp)
│   ├── storage/storage.go     # F3: Storage interface + Local (os.Root)
│   ├── models/                # user.go (ada), auth.go (F2), learn.go (F3), toefl.go (F4)
│   ├── toefl/                 # F4 blueprint.go, markup.go, estimate.go; F7 score.go
│   ├── exam/                  # F6 service.go, state.go; F7 scoring.go, stats.go
│   ├── handlers/              # handler.go, flex.go (ada), bind.go (F0), auth.go, profile.go, settings.go,
│   │                          # dashboard.go, learn.go, files.go, tryouts.go, exams.go, results.go, admin_*.go
│   ├── router/router.go       # ubah setiap fase
│   ├── seed/                  # F1 users.go; F3 learn.go; F4 toefl.go + data/itp-01/*.json; F7 demo_session.go
│   └── testutil/              # F1 (build tag integration): db.go, http.go
└── storage/uploads/           # runtime, di-gitignore
```

Urutan middleware global: `gin.Logger` (diganti logger slog di F9) → `Recovery` (JSend 500) → `BodyLimit` (1 MiB, kecuali multipart) →
`SameOrigin` (CSRF, F2) → `Authenticate` (F2, set user bila token valid, tidak pernah abort). Grup `auth` memakai `RequireAuth()`, grup
`admin` memakai `RequireAuth()` + `RequireRole("admin")`.

`handlers.Handler` bertambah field secara bertahap: `DB`, `Config` (ada), `Auth *auth.Tokens` dan `Mail mail.Sender` (F2), `Limits *middleware.Limits` (F2), `Storage storage.Storage` (F3), `Exam *exam.Service` (F6).

### 3.1 Konfigurasi (env)

| Var | Default | Dipakai untuk |
|---|---|---|
| `APP_ENV` | `local` | `production` mengaktifkan release mode dan cek ketat |
| `PORT` | `8080` | |
| `DATABASE_URL` | `postgres://l2:l2secret@localhost:5432/l2_academy?sslmode=disable` | |
| `APP_URL` | `http://localhost:3000` | origin frontend: cek `Origin`, link email, redirect verifikasi |
| `JWT_SECRET` | kosong | ≥ 32 byte. Di production wajib (gagal start). Di dev bila kosong, dibuat acak per proses + warning. |
| `COOKIE_SECURE` | `true` bila production, selain itu `false` | atribut `Secure` cookie |
| `TRUSTED_PROXIES` | `127.0.0.1,::1` | `SetTrustedProxies` (rewrite Next mengirim `X-Forwarded-For`) |
| `UPLOAD_DIR` | `./storage/uploads` | storage lokal |
| `APP_TIMEZONE` | `Asia/Jakarta` | hari streak, input `datetime-local` admin |
| `SMTP_HOST`, `SMTP_PORT` (587), `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` (`L2 Academy <no-reply@l2-academy.test>`) | | email. Production wajib `SMTP_HOST`. |
| `TEST_DATABASE_URL` | `postgres://l2:l2secret@localhost:5432/l2_academy_test?sslmode=disable` | khusus integration test |

Konstanta (bukan env): access TTL 15 menit, refresh TTL 7 hari / 30 hari (remember), grace refresh 30 detik, reset password 60 menit,
link verifikasi 60 menit, grace deadline 5 detik, jeda section 10 detik, strike maksimal 2, avatar ≤ 2 MiB, audio ≤ 20 MiB, body JSON ≤ 1 MiB,
event per sesi ≤ 500.

Cek di production (`config.Load` mengembalikan error): `JWT_SECRET` ≥ 32 byte, `APP_URL` diawali `https://`, `COOKIE_SECURE=true`, `SMTP_HOST` terisi.

---

## 4. Skema database

Semua timestamp bertipe `timestamptz`; aplikasi menulis UTC. Semua model baru wajib mendefinisikan `TableName()`
(misalnya inflector GORM belum tentu menghasilkan `stimuli`). DDL di bawah adalah isi migration (bagian `-- +goose Up`).
Bagian `Down` men-drop objek dalam urutan terbalik.

### 4.1 `00001_users.sql`: cocok dengan tabel yang sudah dibuat GORM

Skema ini diambil dari `\d users` di database lokal (dibuat oleh `AutoMigrate`). `IF NOT EXISTS` membuat migration ini no-op pada DB lama,
sekaligus membangun tabel yang identik di DB baru.

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id                       bigserial PRIMARY KEY,
    name                     varchar(255) NOT NULL,
    username                 varchar(255),
    email                    varchar(255) NOT NULL,
    email_verified_at        timestamptz,
    phone_number             varchar(20),
    phone_number_verified_at timestamptz,
    last_active_at           timestamptz,
    role                     varchar(10) NOT NULL DEFAULT 'user',
    avatar                   varchar(255),
    nisn                     varchar(20),
    school_name              varchar(255),
    school_type              varchar(50),
    grade                    varchar(50),
    graduation_year          bigint,
    province                 varchar(100),
    city                     varchar(100),
    target_ptn               varchar(255),
    target_major             varchar(255),
    target_jenjang           varchar(10),
    target_ptn_2             varchar(255),
    target_major_2           varchar(255),
    target_jenjang_2         varchar(10),
    target_ptn_3             varchar(255),
    target_major_3           varchar(255),
    target_jenjang_3         varchar(10),
    target_ptn_4             varchar(255),
    target_major_4           varchar(255),
    target_jenjang_4         varchar(10),
    bio                      text,
    password                 varchar(255) NOT NULL,
    created_at               timestamptz,
    updated_at               timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email        ON users (email);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_number ON users (phone_number);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username     ON users (username);
CREATE INDEX        IF NOT EXISTS idx_users_role         ON users (role);
-- +goose Down
DROP TABLE IF EXISTS users;
```

Email selalu disimpan lowercase dan sudah di-trim, sehingga unique index case-sensitive tetap aman.

### 4.2 `00002_auth.sql`

```sql
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'));

CREATE TABLE refresh_tokens (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    family_id  uuid NOT NULL DEFAULT gen_random_uuid(),
    token_hash bytea NOT NULL,                 -- sha256(raw token)
    remember   boolean NOT NULL DEFAULT false,
    expires_at timestamptz NOT NULL,
    rotated_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX refresh_tokens_token_hash_key ON refresh_tokens (token_hash);
CREATE INDEX refresh_tokens_user_id_idx   ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_family_id_idx ON refresh_tokens (family_id);

CREATE TABLE password_reset_tokens (
    user_id    bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    token_hash bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
```

### 4.3 `00003_learn.sql`

```sql
CREATE TABLE lessons (
    id         bigserial PRIMARY KEY,           -- seed memakai id demo: (indeks level+1)*100 + posisi, contoh 304
    level      varchar(2)  NOT NULL CHECK (level IN ('A1','A2','B1','B2','C1')),
    position   smallint    NOT NULL CHECK (position > 0),
    skill      varchar(10) NOT NULL CHECK (skill IN ('listening','reading','writing','speaking')),
    title      varchar(255) NOT NULL,
    minutes    smallint    NOT NULL CHECK (minutes > 0),
    intro      text        NOT NULL,
    audio      varchar(255),
    sections   jsonb       NOT NULL DEFAULT '[]',   -- [{heading, body: string[]}]
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (level, position)
);

CREATE TABLE lesson_quiz_questions (
    id            bigserial PRIMARY KEY,
    lesson_id     bigint   NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    position      smallint NOT NULL,
    prompt        text     NOT NULL,
    options       jsonb    NOT NULL,              -- string[] 2..6
    correct_index smallint NOT NULL CHECK (correct_index >= 0),
    UNIQUE (lesson_id, position)
);

CREATE TABLE lesson_progress (
    user_id        bigint NOT NULL REFERENCES users (id)   ON DELETE CASCADE,
    lesson_id      bigint NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    last_viewed_at timestamptz,
    quiz_attempts  integer  NOT NULL DEFAULT 0,
    best_score     smallint NOT NULL DEFAULT 0,
    completed_at   timestamptz,
    updated_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, lesson_id)
);
CREATE INDEX lesson_progress_lesson_id_idx ON lesson_progress (lesson_id);

CREATE TABLE activity_days (
    user_id bigint  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day     date    NOT NULL,
    count   integer NOT NULL DEFAULT 0 CHECK (count >= 0),
    PRIMARY KEY (user_id, day)
);
CREATE INDEX activity_days_day_idx ON activity_days (day);

CREATE TABLE access_grants (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       varchar(20) NOT NULL CHECK (kind IN ('subscription','private_class')),
    plan       varchar(100),
    class_name varchar(255),
    ends_at    timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind = 'subscription' AND plan IS NOT NULL) OR (kind = 'private_class' AND class_name IS NOT NULL))
);
CREATE INDEX access_grants_user_id_ends_at_idx ON access_grants (user_id, ends_at DESC);

CREATE TABLE posts (
    id           bigserial PRIMARY KEY,
    slug         varchar(255) NOT NULL UNIQUE,
    title        varchar(255) NOT NULL,
    excerpt      text NOT NULL,
    category     varchar(100) NOT NULL,
    image        varchar(255) NOT NULL,
    alt          varchar(255) NOT NULL,
    is_featured  boolean NOT NULL DEFAULT false,
    published_at timestamptz NOT NULL DEFAULT now(),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX posts_featured_idx ON posts (published_at DESC) WHERE is_featured;
```

### 4.4 `00004_toefl.sql`

FK `NO ACTION` (bukan `RESTRICT`) dipakai di relasi yang ikut terhapus oleh cascade dari induk yang sama, karena pemeriksaan `NO ACTION`
baru dilakukan di akhir statement. Hasilnya: menghapus paket tanpa sesi akan meng-cascade bersih, sedangkan menghapus soal/stimulus/paket
yang masih dirujuk tetap ditolak DB. Aplikasi memeriksa lebih dulu agar bisa mengembalikan 409 yang rapi.

```sql
CREATE TABLE tryouts (
    id          bigserial PRIMARY KEY,
    code        varchar(16) NOT NULL UNIQUE CHECK (code ~ '^[A-Z0-9-]{4,16}$'),
    title       varchar(255) NOT NULL,
    description text,
    start_at    timestamptz,
    end_at      timestamptz,
    is_active   boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (start_at IS NULL OR end_at IS NULL OR end_at > start_at)
);
CREATE INDEX tryouts_is_active_idx ON tryouts (is_active, start_at);

CREATE TABLE tryout_sections (
    id               bigserial PRIMARY KEY,
    tryout_id        bigint NOT NULL REFERENCES tryouts (id) ON DELETE CASCADE,
    kind             varchar(16) NOT NULL CHECK (kind IN ('listening','structure','reading')),
    position         smallint NOT NULL CHECK (position BETWEEN 1 AND 3),
    title            varchar(255) NOT NULL,
    duration_seconds integer NOT NULL CHECK (duration_seconds BETWEEN 60 AND 10800),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tryout_id, kind),
    UNIQUE (tryout_id, position)
);

CREATE TABLE stimuli (
    id                     bigserial PRIMARY KEY,
    section_id             bigint NOT NULL REFERENCES tryout_sections (id) ON DELETE CASCADE,
    kind                   varchar(8) NOT NULL CHECK (kind IN ('audio','passage')),
    position               smallint NOT NULL DEFAULT 1,
    title                  varchar(255),
    passage                text,
    audio_path             varchar(255),          -- key storage, bukan URL
    audio_duration_seconds integer CHECK (audio_duration_seconds > 0),
    transcript             text,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    CHECK (kind <> 'passage' OR passage IS NOT NULL)
);
CREATE INDEX stimuli_section_id_position_idx ON stimuli (section_id, position);

CREATE TABLE questions (
    id            bigserial PRIMARY KEY,
    section_id    bigint NOT NULL REFERENCES tryout_sections (id) ON DELETE CASCADE,
    stimulus_id   bigint REFERENCES stimuli (id) ON DELETE NO ACTION,
    position      smallint NOT NULL,
    part          varchar(20) CHECK (part IN ('A','B','C','structure','written_expression')),
    question_type varchar(16) CHECK (question_type IN ('main_idea','detail','vocabulary','reference','inference')),
    prompt        text NOT NULL,
    option_a      text NOT NULL,
    option_b      text NOT NULL,
    option_c      text NOT NULL,
    option_d      text NOT NULL,
    answer_key    char(1) NOT NULL CHECK (answer_key IN ('A','B','C','D')),
    explanation   text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX questions_section_id_position_idx ON questions (section_id, position, id);
CREATE INDEX questions_stimulus_id_idx ON questions (stimulus_id);

CREATE TABLE exam_sessions (
    id                     bigserial PRIMARY KEY,
    token                  uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    user_id                bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    tryout_id              bigint NOT NULL REFERENCES tryouts (id) ON DELETE NO ACTION,
    status                 varchar(16) NOT NULL CHECK (status IN ('in_progress','section_break','completed')),
    current_section        smallint NOT NULL DEFAULT 1 CHECK (current_section BETWEEN 1 AND 3),
    current_question_index integer  NOT NULL DEFAULT 0,
    section_started_at     timestamptz,
    section_deadline_at    timestamptz,
    started_at             timestamptz NOT NULL,
    completed_at           timestamptz,
    finish_reason          varchar(16) CHECK (finish_reason IN ('submitted','time_up','anti_cheat')),
    listening_score        smallint,
    structure_score        smallint,
    reading_score          smallint,
    total_score            smallint,
    cefr_level             varchar(2),
    score_report           jsonb,                 -- snapshot §5.4 Result (tanpa tryout/session)
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    CHECK (status <> 'completed' OR completed_at IS NOT NULL)
);
CREATE UNIQUE INDEX exam_sessions_one_active_idx ON exam_sessions (user_id, tryout_id) WHERE status <> 'completed';
CREATE INDEX exam_sessions_user_completed_idx ON exam_sessions (user_id, completed_at DESC) WHERE status = 'completed';
CREATE INDEX exam_sessions_tryout_status_idx  ON exam_sessions (tryout_id, status);

CREATE TABLE exam_answers (
    id                 bigserial PRIMARY KEY,
    session_id         bigint NOT NULL REFERENCES exam_sessions (id) ON DELETE CASCADE,
    question_id        bigint NOT NULL REFERENCES questions (id) ON DELETE NO ACTION,
    selected           char(1) CHECK (selected IN ('A','B','C','D')),
    is_flagged         boolean NOT NULL DEFAULT false,
    time_spent_seconds integer NOT NULL DEFAULT 0 CHECK (time_spent_seconds >= 0),
    is_correct         boolean,                   -- diisi saat finish
    answered_at        timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (session_id, question_id)
);
CREATE INDEX exam_answers_question_id_idx ON exam_answers (question_id);

CREATE TABLE exam_events (
    id          bigserial PRIMARY KEY,
    session_id  bigint NOT NULL REFERENCES exam_sessions (id) ON DELETE CASCADE,
    type        varchar(32) NOT NULL CHECK (type IN ('visibility_hidden','window_blur','fullscreen_exit',
                    'copy_attempt','paste_attempt','context_menu','audio_play','audio_ended')),
    section     smallint NOT NULL,                -- current_section saat event
    stimulus_id bigint REFERENCES stimuli (id) ON DELETE SET NULL,
    is_strike   boolean NOT NULL DEFAULT false,
    meta        jsonb,                            -- ≤ 1 KiB
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX exam_events_session_id_type_idx ON exam_events (session_id, type);
CREATE UNIQUE INDEX exam_events_audio_once_idx ON exam_events (session_id, stimulus_id) WHERE type = 'audio_play';

CREATE TABLE score_conversions (
    section_kind  varchar(16) NOT NULL CHECK (section_kind IN ('listening','structure','reading')),
    correct_count smallint NOT NULL CHECK (correct_count >= 0),
    scaled_score  smallint NOT NULL CHECK (scaled_score BETWEEN 31 AND 68),
    is_estimate   boolean  NOT NULL DEFAULT true,
    updated_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (section_kind, correct_count)
);

CREATE TABLE cefr_cut_scores (
    level         varchar(2) PRIMARY KEY CHECK (level IN ('A2','B1','B2','C1')),
    total_min     smallint NOT NULL,
    listening_min smallint NOT NULL,
    structure_min smallint NOT NULL,
    reading_min   smallint NOT NULL,
    source        text NOT NULL
);
```

Batas skala per section (Reading maks 67) dan jumlah baris (0..n) divalidasi aplikasi berdasarkan blueprint.

### 4.5 ERD

```mermaid
erDiagram
    users ||--o{ refresh_tokens : "has"
    users ||--o| password_reset_tokens : "has"
    users ||--o{ lesson_progress : "tracks"
    users ||--o{ activity_days : "logs"
    users ||--o{ access_grants : "holds"
    users ||--o{ exam_sessions : "takes (CASCADE)"
    lessons ||--o{ lesson_quiz_questions : "has (CASCADE)"
    lessons ||--o{ lesson_progress : "in (CASCADE)"
    tryouts ||--|{ tryout_sections : "has 3 (CASCADE)"
    tryout_sections ||--o{ stimuli : "has (CASCADE)"
    tryout_sections ||--o{ questions : "has (CASCADE)"
    stimuli |o--o{ questions : "groups (NO ACTION)"
    tryouts ||--o{ exam_sessions : "instantiates (NO ACTION)"
    exam_sessions ||--o{ exam_answers : "saves (CASCADE)"
    questions ||--o{ exam_answers : "answered in (NO ACTION)"
    exam_sessions ||--o{ exam_events : "logs (CASCADE)"
    stimuli |o--o{ exam_events : "about (SET NULL)"
    score_conversions }o--|| tryout_sections : "kind (logical)"
    cefr_cut_scores }o--o{ exam_sessions : "maps (logical)"
```

---

## 5. Kontrak API

### 5.1 Konvensi

**Envelope JSend** (`internal/jsend`):

```jsonc
// success: 200/201
{ "status": "success", "data": { ... } }      // DELETE → "data": null
// fail: 400/401/403/404/405/409/413/415/422/429
{ "status": "fail", "data": { "email": "The email field is required." } }            // 422 validasi
{ "status": "fail", "data": { "message": "Please log in first.", "redirect": "/login" } } // non-validasi
// error: 500/503 (tanpa stack trace; detail hanya di log)
{ "status": "error", "message": "Internal server error.", "code": "internal_error" }
```

| HTTP | Kapan | Bentuk |
|---|---|---|
| 200 | GET, update, delete (`data: null`), finish/next-section idempoten, start (resume) | success |
| 201 | register, create, start (sesi baru) | success |
| 302 | link verifikasi email | non-JSend (A-28) |
| 400 | JSON rusak / tipe body salah | fail `{message}` |
| 401 | belum login, token invalid/expired | fail `{message: "Please log in first.", redirect: "/login"}` |
| 403 | role salah, lesson terkunci, Origin tidak cocok | fail `{message, redirect?}` |
| 404 | tidak ada / bukan milik user / route tidak ada | fail `{message}` |
| 405 | method salah | fail `{message: "Method not allowed."}` |
| 409 | konflik state (deadline, section terkunci, sesi belum selesai, paket sudah dipakai) | fail `{message, redirect?}` |
| 413 | body JSON > 1 MiB | fail `{message}` |
| 415 | Content-Type bukan JSON/multipart pada request ber-body | fail `{message}` |
| 422 | validasi (termasuk file upload) | fail `{field: message}` |
| 429 | rate limit (+ header `Retry-After`) | fail `{message}` |
| 500 | panic / error tak terduga | error `code: internal_error` |
| 503 | DB tidak terjangkau (`/api/health`) | error `code: database_unavailable` |

**Validasi:** key memakai nama field JSON snake_case. Field nested memakai titik: `answers.0.question_id`, `options.A`.
Pesannya berbahasa Inggris gaya Laravel, misalnya `The email field is required.`, `The password must be at least 8 characters.`,
`The email has already been taken.`, `The selected part is invalid.`. Nama field di pesan = nama JSON dengan `_` diganti spasi.

**Pagination:** `data: { items: [...], meta: { page, per_page, total } }`.

**Waktu:** RFC3339 UTC (`2026-12-02T08:00:00Z`). Input admin lihat A-33.

**Auth:** cookie `l2_access` / `l2_refresh` (A-23) atau header `Authorization: Bearer <access>` untuk klien non-browser.
Login, register, dan refresh juga mengembalikan `access_token` dan `expires_at` di body. Refresh token **tidak pernah** muncul di body.

**CSRF (`SameOrigin`):** untuk method selain GET/HEAD/OPTIONS, kecuali request yang memakai Bearer dan tidak membawa cookie auth:
1. Header `Origin` wajib ada dan sama dengan origin `APP_URL`. Selain itu → 403 `{message: "Cross-site request blocked."}`.
2. Bila request ber-body (`Content-Length > 0` atau chunked), media type wajib `application/json` atau `multipart/form-data`. Selain itu → 415.
Request tanpa body (logout, hapus avatar) lolos aturan 2.

**Rate limit** (in-memory, fixed window, kunci = IP dari `c.ClientIP()` dan/atau email/user):

| Endpoint | Batas | Fase |
|---|---|---|
| `POST /api/auth/login` | 5/menit per (IP, email) dan 30/menit per IP | F2 |
| `POST /api/auth/forgot-password` | 3/15 menit per (IP, email) dan 10/15 menit per IP | F2 |
| `POST /api/auth/register` | 10/jam per IP | F9 |
| `POST /api/auth/reset-password` | 10/15 menit per IP | F9 |
| `POST /api/auth/email/verification-notification`, `confirm-password` | 6/menit per user | F9 |
| `POST /api/exams/{token}/events` | 60/menit per sesi (plus total ≤ 500 per sesi) | F9 |

### 5.2 Daftar endpoint

Auth: `pub` = publik, `opt` = token opsional, `user` = `RequireAuth`, `admin` = `RequireAuth` + `RequireRole("admin")`.

| Method | Path | Auth | Handler | Halaman frontend |
|---|---|---|---|---|
| GET | `/api/health` | pub | `Health` | — |
| POST | `/api/auth/register` | pub | `Register` | `/register` |
| POST | `/api/auth/login` | pub | `Login` | `/login` |
| POST | `/api/auth/logout` | pub (cookie) | `Logout` | menu user, `/verify-email` |
| POST | `/api/auth/refresh` | pub (refresh cookie) | `Refresh` | `src/proxy.ts`, `request.ts` (F8) |
| GET | `/api/auth/me` | opt | `Me` | `lib/auth.ts` (semua halaman) |
| POST | `/api/auth/forgot-password` | pub | `ForgotPassword` | `/forgot-password` |
| POST | `/api/auth/reset-password` | pub | `ResetPassword` | `/reset-password/[token]` |
| POST | `/api/auth/confirm-password` | user | `ConfirmPassword` | `/confirm-password` |
| POST | `/api/auth/email/verification-notification` | user | `SendVerificationEmail` | `/verify-email`, `/profile` |
| GET | `/api/auth/email/verify` | pub (bertanda tangan) | `VerifyEmail` | link di email |
| GET | `/api/profile` | user | `ShowProfile` | `/profile` |
| PATCH | `/api/profile` | user | `UpdateProfile` | `/profile` |
| DELETE | `/api/profile` | user | `DestroyProfile` | `/profile` |
| POST | `/api/profile/avatar` | user | `UploadAvatar` | `/profile` |
| DELETE | `/api/profile/avatar` | user | `DeleteAvatar` | `/profile` |
| GET | `/api/settings/security` | user | `ShowSecurity` | `/settings/security` |
| PUT | `/api/settings/password` | user | `UpdatePassword` | `/settings/security`, `/profile` |
| GET | `/api/files/*path` | pub | `ServeFile` | `<img>` avatar |
| GET | `/api/dashboard` | user | `Dashboard` | `/dashboard` |
| GET | `/api/learn` | user | `LearnIndex` | `/learn` |
| GET | `/api/learn/:lesson` | user | `LearnShow` | `/learn/[id]` |
| POST | `/api/learn/:lesson/quiz` | user | `LearnQuiz` | `/learn/[id]` |
| GET | `/api/tryouts` | user | `TryoutIndex` | `/tryout` |
| GET | `/api/tryouts/history` | user | `TryoutHistory` | `/tryout/history` |
| GET | `/api/tryouts/:code` | user | `TryoutShow` | `/tryout/[code]` |
| POST | `/api/tryouts/:code/start` | user | `TryoutStart` | `/tryout/[code]` |
| GET | `/api/exams/:token` | user | `ExamShow` | `/tryout/exam/[token]` |
| POST | `/api/exams/:token/answer` | user | `ExamAnswer` | `/tryout/exam/[token]` |
| POST | `/api/exams/:token/next-section` | user | `ExamNextSection` | `/tryout/exam/[token]` |
| POST | `/api/exams/:token/finish` | user | `ExamFinish` | `/tryout/exam/[token]` |
| POST | `/api/exams/:token/events` | user | `ExamEvent` | `/tryout/exam/[token]` |
| GET | `/api/exams/:token/stimuli/:stimulus/audio` | user | `ExamAudio` | exam, evaluation |
| GET | `/api/results/:token` | user | `Result` | `/tryout/result/[token]` |
| GET | `/api/evaluations/:token` | user | `Evaluation` | `/tryout/evaluation/[token]` |
| GET | `/api/admin/defaults` | admin | `AdminDefaults` | `/admin/tryouts/create` |
| GET | `/api/admin/tryouts` | admin | `AdminTryoutIndex` | `/admin/tryouts` |
| POST | `/api/admin/tryouts` | admin | `AdminTryoutStore` | `/admin/tryouts/create` |
| GET | `/api/admin/tryouts/:tryout` | admin | `AdminTryoutShow` | `/admin/tryouts/[t]/edit` |
| PUT | `/api/admin/tryouts/:tryout` | admin | `AdminTryoutUpdate` | `/admin/tryouts/[t]/edit` |
| DELETE | `/api/admin/tryouts/:tryout` | admin | `AdminTryoutDestroy` | `/admin/tryouts` |
| GET | `/api/admin/tryouts/:tryout/sections` | admin | `AdminSectionIndex` | `/admin/tryouts/[t]/subtests` |
| PUT | `/api/admin/tryouts/:tryout/sections/:section` | admin | `AdminSectionUpdate` | `/admin/tryouts/[t]/subtests` |
| GET | `/api/admin/tryouts/:tryout/sections/:section/stimuli` | admin | `AdminStimulusIndex` | (halaman baru) |
| POST | `/api/admin/tryouts/:tryout/sections/:section/stimuli` | admin | `AdminStimulusStore` | (halaman baru) |
| PUT | `/api/admin/tryouts/:tryout/sections/:section/stimuli/:stimulus` | admin | `AdminStimulusUpdate` | (halaman baru) |
| DELETE | `/api/admin/tryouts/:tryout/sections/:section/stimuli/:stimulus` | admin | `AdminStimulusDestroy` | (halaman baru) |
| POST | `/api/admin/tryouts/:tryout/sections/:section/stimuli/:stimulus/audio` | admin | `AdminStimulusAudioUpload` | (halaman baru) |
| GET | `/api/admin/tryouts/:tryout/sections/:section/stimuli/:stimulus/audio` | admin | `AdminStimulusAudio` | (halaman baru) |
| GET | `/api/admin/tryouts/:tryout/sections/:section/questions` | admin | `AdminQuestionIndex` | `/admin/…/questions` |
| POST | `/api/admin/tryouts/:tryout/sections/:section/questions` | admin | `AdminQuestionStore` | `/admin/…/questions` |
| PUT | `/api/admin/tryouts/:tryout/sections/:section/questions/:question` | admin | `AdminQuestionUpdate` | `/admin/…/questions` |
| DELETE | `/api/admin/tryouts/:tryout/sections/:section/questions/:question` | admin | `AdminQuestionDestroy` | `/admin/…/questions` |
| GET | `/api/admin/score-conversions` | admin | `AdminScoreConversionIndex` | (halaman baru) |
| PUT | `/api/admin/score-conversions/:kind` | admin | `AdminScoreConversionUpdate` | (halaman baru) |
| GET | `/api/admin/tryouts/:tryout/participants` | admin | `AdminParticipants` | (halaman baru) |
| GET | `/api/admin/tryouts/:tryout/item-stats` | admin | `AdminItemStats` | (halaman baru) |

Nama parameter Gin harus konsisten di segmen yang sama (`:tryout`, `:section`, `:stimulus`, `:question`, `:token`, `:code`, `:lesson`, `:kind`).
`/api/tryouts/history` dan `/api/tryouts/:code` hidup berdampingan; tambahkan test router yang memastikan `history` tidak tertangkap sebagai `:code`.
Untuk nested admin: section wajib milik tryout, stimulus/soal wajib milik section; kalau tidak, 404.

### 5.3 State machine ujian

```mermaid
stateDiagram-v2
    [*] --> in_progress: POST /tryouts/{code}/start (section 1 mulai, deadline = now + durasi)
    in_progress --> section_break: POST next-section (bukan section terakhir)\natau lazy: now > deadline + 5s
    section_break --> in_progress: POST next-section\n(section berikutnya mulai, timer baru)
    in_progress --> completed: POST finish (submitted)\nlazy di section terakhir (time_up)\nstrike ke-2 (anti_cheat)
    section_break --> completed: POST finish (submitted)
    completed --> [*]
```

Aturan (semua mutasi berjalan dalam transaksi dengan `SELECT … FOR UPDATE` pada baris sesi; waktu diambil dari `Service.Now`):

| # | Aturan |
|---|---|
| R1 | Sesi dicari dengan `token` **dan** `user_id`. Tidak cocok → 404 `{message: "Exam session not found."}`, termasuk untuk admin. |
| R2 | Lazy expiry di awal setiap request exam (show/answer/next/finish/events/audio): bila `in_progress` dan `now > section_deadline_at + 5s`, section dikunci. Bukan section terakhir → `section_break`; section terakhir → finish dengan `time_up` dan `completed_at = section_deadline_at`. Transisi di-commit walaupun request akhirnya dibalas 409. |
| R3 | `answer` hanya diterima jika status `in_progress`, `now ≤ deadline + 5s`, dan soal berada di section aktif. Soal tidak ada di paket → 422 `{question_id}`. Soal ada di section lain → 409 `"This question is not in the active section."`. Status `section_break` → 409 `"The section has ended. Start the next section to continue."` dengan redirect ke halaman exam. Status `completed` → 409 `"This test is already finished."` dengan redirect ke result. |
| R4 | Autosave = upsert full-state `ON CONFLICT (session_id, question_id)`. Semua field ditimpa dari body (`answer: null` menghapus jawaban). `time_spent_seconds` dibatasi `min(nilai, detik sejak section_started_at)`. `answered_at = now` bila `answer` tidak null. `current_question_index` disimpan dari `current_index`. Payload yang sama dua kali menghasilkan state yang sama. |
| R5 | `next-section` dengan body `{section_id}` (id section yang **ditinggalkan**): `in_progress` + `section_id` = section aktif + bukan terakhir → terapkan `answers?` (bila masih dalam deadline + grace) → kunci → `section_break`. `section_break` + `section_id` = section terkunci saat ini → mulai section `current_section + 1` (`section_started_at = now`, `deadline = now + durasi`). `section_id` lain (klik ganda) → 200 dengan state sekarang tanpa perubahan. Section aktif adalah yang terakhir → 409 `"This is the last section. Finish the test instead."`. |
| R6 | `finish` dari `in_progress`/`section_break`: terapkan `answers?` (aturan R3, item yang tidak valid diabaikan), lalu skor dihitung dalam **transaksi yang sama** (F7) → `completed` (`submitted`). Sudah `completed` → 200 dengan respons yang sama (idempoten). |
| R7 | Section yang sudah lewat tidak bisa dibuka kembali; tidak ada API untuk mundur. |
| R8 | `events`: `visibility_hidden` saat `in_progress` → `is_strike=true`. Jumlah strike ≥ 2 → finish (`anti_cheat`) dan respons `{finished: true, redirect}`. `audio_play` wajib `stimulus_id` dari section listening aktif; pemutaran kedua → 409 `"This audio has already been played."` (unique index). Status `completed` → 409. Lebih dari 500 event per sesi → 429. |
| R9 | Audio: `GET …/stimuli/:stimulus/audio` dilayani bila (status `in_progress` dan stimulus ada di section aktif) atau status `completed`. Selain itu 409. Response memakai `http.ServeContent` (dukung Range) dengan `Cache-Control: private, no-store`. |
| R10 | `start`: paket tidak aktif → 404. Jendela belum buka → 409 `"This test opens on <tanggal>."`. Sudah tutup → 409 `"This test has closed."` kecuali ada sesi aktif (resume). Sesi aktif ada → 200 `{token, redirect}`. Belum ada → buat sesi (section 1 langsung mulai) → 201. Race diatasi dengan partial unique index: tangkap `gorm.ErrDuplicatedKey`, lalu baca ulang. |

### 5.4 Payload (TypeScript)

Tipe yang sudah ada di `frontend/src/types` dipakai apa adanya: `User`, `DashboardData`, `LearnData`, `Lesson`, `QuizResult`, `ProfileData`.
Semua contoh di bawah adalah isi `data`.

```ts
type CefrLevel = 'A1' | 'A2' | 'B1' | 'B2' | 'C1';
type SectionKind = 'listening' | 'structure' | 'reading';
type Part = 'A' | 'B' | 'C' | 'structure' | 'written_expression';
type QuestionType = 'main_idea' | 'detail' | 'vocabulary' | 'reference' | 'inference';
type Label = 'A' | 'B' | 'C' | 'D';
type SessionStatus = 'in_progress' | 'section_break' | 'completed';

// ── Auth ───────────────────────────────────────────────────────────────
// POST register {name, email, password, password_confirmation} → 201
// POST login {email, password, remember?: boolean} → 200
interface AuthSuccess { user: User; access_token: string; expires_at: string; redirect: '/dashboard' }
// gagal login → 422 { email: 'These credentials do not match our records.' }
// POST logout → 200 { redirect: '/' }   (cookie dihapus, family refresh dicabut)
// POST refresh (body {} opsional) → 200 { access_token, expires_at } | 401 { message: 'Your session has expired. Please log in again.', redirect: '/login' }
// GET me → 200 { user: User | null; password_rules: 'minlength: 8; maxlength: 72;' }
// POST forgot-password {email} → 200 { message: 'If that email address is registered, a reset link is on its way.' }
// POST reset-password {token, email, password, password_confirmation} → 200 { message: 'Your password has been reset.', redirect: '/login' }
//      token salah/kedaluwarsa → 422 { email: 'This password reset link is invalid or has expired.' }
// POST confirm-password {password} → 200 { redirect: '/dashboard' } | 422 { password: 'The password is incorrect.' }
// POST email/verification-notification → 200 { message: 'A new verification link has been sent to your email address.' }
//      sudah terverifikasi → 200 { message: 'Your email address is already verified.', redirect: '/dashboard' }
// GET email/verify?id&expires&signature → 302 {APP_URL}/dashboard?verified=1  |  302 {APP_URL}/verify-email (invalid)
// Link reset: {APP_URL}/reset-password/{token}?email={email}

// ── Profile & settings ─────────────────────────────────────────────────
// GET profile → ProfileData
// PATCH profile {name, username?, email, phone_number?, bio?} → 200 { message: 'Profile updated.' }
//      "" untuk field opsional = null; email berubah → email_verified_at = null + kirim link verifikasi
// DELETE profile {password} → 200 { redirect: '/' }   (cookie dihapus, file avatar dihapus)
// POST profile/avatar multipart {avatar: png|jpeg|webp ≤ 2 MiB} → 200 { message: 'Photo updated.', avatar: '/api/files/avatars/…' }
// DELETE profile/avatar → 200 { message: 'Photo removed.' }
// GET settings/security → { passwordRules: string }                      (A-31)
// PUT settings/password {current_password, password, password_confirmation} → 200 { message: 'Password updated.' }
//      cabut semua refresh token user, lalu terbitkan pasangan baru untuk browser ini

// ── Dashboard & learn ──────────────────────────────────────────────────
// GET dashboard → DashboardData (admin ≠ null hanya untuk role admin)
// GET learn?level=B1 → LearnData   (level invalid/kosong → level kerja user)
// GET learn/:lesson → Lesson  | 403 { message: 'Finish the lessons before this one to unlock it.', redirect: '/learn?level=B1' }
// POST learn/:lesson/quiz { answers: Record<string, number> } → QuizResult
//      setiap soal kuis wajib dijawab, kalau tidak 422 { answers: 'Answer every question.' }

// ── Paket tes (siswa) ──────────────────────────────────────────────────
interface ExistingSession { token: string; status: SessionStatus; current_section: number; total_score: number | null; cefr_level: CefrLevel | null }
interface TryoutListItem {
  id: number; code: string; title: string; description: string | null;
  start_at: string | null; end_at: string | null; is_upcoming: boolean; is_closed: boolean;
  questions_count: number; sections_count: number; duration_minutes: number;
  sessions_count: number;                       // jumlah sesi completed semua user
  existing_session: ExistingSession | null;     // sesi aktif, atau sesi completed terakhir
}
// GET tryouts → { tryouts: TryoutListItem[] }   (hanya is_active)
interface PartSummary { key: Part | QuestionType; label: string; question_count: number }
interface SectionBlueprint { id: number; kind: SectionKind; title: string; position: number; duration_minutes: number; question_count: number; parts: PartSummary[] }
// GET tryouts/:code → { tryout: Omit<TryoutListItem,'existing_session'>; sections: SectionBlueprint[]; existing_session: ExistingSession | null }
// POST tryouts/:code/start (tanpa body) → 201|200 { token: string; redirect: `/tryout/exam/${token}` }
interface HistoryItem {
  id: number; token: string; tryout: { id: number; code: string; title: string };
  total_score: number; cefr_level: CefrLevel;
  sections: { kind: SectionKind; title: string; scaled_score: number; correct: number; total: number }[];
  correct_count: number; wrong_count: number; unanswered_count: number; total_questions: number;
  accuracy: number;                             // 0–100, 1 desimal
  finish_reason: 'submitted' | 'time_up' | 'anti_cheat'; completed_at: string;
}
// GET tryouts/history?page&per_page → { items: HistoryItem[]; meta }

// ── Ujian ──────────────────────────────────────────────────────────────
interface ExamState {
  tryout: { id: number; code: string; title: string; description: string | null };
  session: { token: string; status: 'in_progress' | 'section_break'; current_section: number; total_sections: 3;
             current_question_index: number; strikes: number; max_strikes: 2 };
  active_section: { id: number; kind: SectionKind; title: string; position: number; duration_minutes: number;
                    allocated_seconds: number; remaining_seconds: number; deadline_at: string } | null; // null saat section_break
  next_section: { id: number; kind: SectionKind; title: string; position: number; duration_minutes: number; question_count: number } | null;
  break_seconds: 10;
  sections: { id: number; kind: SectionKind; title: string; position: number; status: 'locked' | 'active' | 'upcoming' }[];
  stimuli: { id: number; kind: 'audio' | 'passage'; title: string | null; passage: string | null;
             audio_url: string | null;          // `/api/exams/${token}/stimuli/${id}/audio`
             audio_duration_seconds: number | null; played: boolean }[];                  // kosong saat section_break
  questions: { id: number; number: number; part: Part | null; question_type: QuestionType | null;
               stimulus_id: number | null; prompt: string; options: { label: Label; text: string }[];
               saved_answer: Label | null; is_flagged: boolean; time_spent_seconds: number }[];  // kosong saat section_break
}
// GET exams/:token → ExamState   | completed → 409 { message, redirect: `/tryout/result/${token}` }
// Tidak pernah dikirim selama ujian: answer_key, explanation, transcript, is_correct.
// POST exams/:token/answer { question_id, answer: Label | null, is_flagged, time_spent_seconds, current_index } → 200 { saved: true; remaining_seconds: number }
type BatchAnswer = { question_id: number; answer: Label | null; is_flagged: boolean; time_spent_seconds: number };
// POST exams/:token/next-section { section_id: number; answers?: BatchAnswer[] (≤ 60) } → 200 { status: SessionStatus; current_section: number; remaining_seconds: number | null }
//      tanpa field redirect → klien cukup router.refresh()
// POST exams/:token/finish { answers?: BatchAnswer[] } → 200 { total_score: number; redirect: `/tryout/result/${token}` }
// POST exams/:token/events { type, stimulus_id?, meta? } → 200 { strikes: number; max_strikes: 2; finished: boolean; redirect?: string }

// ── Hasil & pembahasan (pemilik saja, sesi completed; selain itu 409 { message: 'Finish the test to see your result.', redirect: `/tryout/exam/${token}` }) ──
interface Result {
  tryout: { id: number; code: string; title: string; description: string | null };
  session: { token: string; status: 'completed'; finish_reason: 'submitted' | 'time_up' | 'anti_cheat';
             started_at: string; completed_at: string; total_time_seconds: number };
  score: { total: number; min: 310; max: 677; cefr: CefrLevel; is_estimate: boolean };
  sections: { id: number; kind: SectionKind; title: string; correct: number; wrong: number; unanswered: number;
              total_questions: number; scaled_score: number; min: 31; max: 68 | 67; cefr: CefrLevel; time_spent_seconds: number }[];
  breakdown: { section: SectionKind; group: 'part' | 'question_type'; key: Part | QuestionType; label: string;
               correct: number; total: number; accuracy: number }[];
  disclaimer: string;
}
// GET results/:token → Result
interface Evaluation {
  tryout: { id: number; code: string; title: string };
  session: { token: string; total_score: number; correct_count: number; wrong_count: number; unanswered_count: number; total_questions: number };
  sections: { id: number; kind: SectionKind; title: string }[];
  stimuli: { id: number; section_id: number; kind: 'audio' | 'passage'; title: string | null; passage: string | null;
             audio_url: string | null; transcript: string | null }[];
  items: { question_id: number; section_id: number; number: number; part: Part | null; question_type: QuestionType | null;
           stimulus_id: number | null; prompt: string;
           options: { label: Label; text: string; is_correct: boolean; pick_count: number; pick_percentage: number }[];
           your_answer: Label | null; correct_answer: Label; is_answered: boolean; is_correct: boolean; is_flagged: boolean;
           explanation: string | null; time_spent_seconds: number; p_value: number | null }[];
}
// GET evaluations/:token → Evaluation   (kohort = semua sesi completed paket ini)

// ── Admin ──────────────────────────────────────────────────────────────
// GET admin/defaults → { default_sections: Omit<SectionBlueprint,'id'>[] }
interface AdminTryoutItem { id: number; code: string; title: string; description: string | null; start_at: string | null; end_at: string | null;
  is_active: boolean; questions_count: number; target_questions_count: 140; duration_minutes: number; sections_count: number;
  sessions_count: number; created_at: string }
// GET admin/tryouts?page&per_page → { items: AdminTryoutItem[]; meta }
// POST admin/tryouts { code, title, description?, start_at?, end_at?, is_active } → 201 { tryout, message: 'Test created.', redirect: '/admin/tryouts' }
//      code di-uppercase, regex ^[A-Z0-9-]{4,16}$, unik. Tiga section dibuat dari blueprint.
// GET admin/tryouts/:tryout → { tryout: { id, code, title, description, start_at, end_at, is_active } }
// PUT admin/tryouts/:tryout (body sama) → 200 { message: 'Test updated.', redirect: '/admin/tryouts' }
//      is_active=true + paket tidak lengkap → 422 { is_active: 'Part A needs 30 questions (has 12).' } (pesan pertama yang gagal)
// DELETE admin/tryouts/:tryout → 200 null | 409 { message: 'This test already has attempts. Deactivate it instead.' }
interface AdminSection extends SectionBlueprint { actual_questions_count: number; parts: (PartSummary & { actual: number })[] }
// GET admin/tryouts/:tryout/sections → { tryout: { id, code, title, is_active, has_sessions }; sections: AdminSection[] }
// PUT admin/tryouts/:tryout/sections/:section { title?, duration_minutes (1–180, boleh desimal) } → 200 { message: 'Section updated.' }
interface AdminStimulus { id: number; kind: 'audio' | 'passage'; position: number; title: string | null; passage: string | null;
  transcript: string | null; audio_url: string | null; audio_duration_seconds: number | null; questions_count: number }
// GET …/stimuli → { tryout, section, stimuli: AdminStimulus[] }
// POST …/stimuli { kind, title?, passage?, transcript?, audio_duration_seconds?, position? } → 201 { stimulus: AdminStimulus }
//      listening → kind wajib 'audio'; reading → 'passage' + passage wajib; structure → 422 { kind: 'Structure questions do not use stimuli.' }
// PUT …/stimuli/:stimulus (body sama) → 200 { stimulus }
// DELETE …/stimuli/:stimulus → 200 null | 409 (masih punya soal, atau paket sudah ada sesi)
// POST …/stimuli/:stimulus/audio multipart { audio: mp3|wav|ogg ≤ 20 MiB, duration_seconds?: 1–1800 } → 200 { stimulus }
// GET  …/stimuli/:stimulus/audio → file audio (non-JSend)
interface AdminQuestion { id: number; number: number; position: number; part: Part | null; question_type: QuestionType | null;
  stimulus_id: number | null; prompt: string; options: Record<Label, string>; answer_key: Label; explanation: string | null }
// GET …/questions → { tryout, section: SectionBlueprint, stimuli: { id, kind, title, position }[], questions: AdminQuestion[] }
// POST …/questions { stimulus_id?, part?, question_type?, position?, prompt, options?: Record<Label,string>, answer_key, explanation? } → 201 { question }
//      listening: part ∈ A|B|C, stimulus_id = stimulus audio di section ini, question_type null
//      structure: part ∈ structure|written_expression, stimulus_id null; written_expression: markup A-10 wajib, options diabaikan dan diturunkan dari markup
//      reading: part null, question_type wajib, stimulus_id = passage di section ini
//      options wajib untuk selain written_expression; setiap opsi 1–1000 karakter; prompt ≤ 5000; explanation ≤ 5000
//      position default = max + 1
// PUT …/questions/:question (body sama) → 200 { question } | 409 (A-13)
// DELETE …/questions/:question → 200 null | 409 (A-13)
// GET admin/score-conversions → { sections: { kind, title, min_scaled, max_scaled, question_count, is_estimate, rows: { correct_count, scaled_score }[] }[];
//                                  cefr: { level, total_min, listening_min, structure_min, reading_min, source }[] }
// PUT admin/score-conversions/:kind { is_estimate: boolean; rows: { correct_count, scaled_score }[] } → 200 { message: 'Conversion table saved.' }
//      rows wajib tepat 0..n masing-masing sekali, scaled dalam [min, max] section, tidak menurun seiring correct_count
// GET admin/tryouts/:tryout/participants?page&per_page → { items: { session_id, token, user: { id, name, email }, status, started_at,
//      completed_at, finish_reason, total_score, cefr_level, listening_score, structure_score, reading_score, strikes }[]; meta;
//      summary: { attempts, completed, average_total: number | null, average_by_section: Record<SectionKind, number | null>, cefr_distribution: Record<CefrLevel, number> } }
// GET admin/tryouts/:tryout/item-stats → { completed_sessions: number; items: { question_id, section_kind, number, part, question_type,
//      answer_key, p_value: number | null, picks: { A, B, C, D, blank: number } }[] }
```

Definisi statistik: `N` = jumlah sesi `completed` dari paket. `picks.X` = jumlah `exam_answers.selected = X` dari sesi tersebut.
`blank = N − (A+B+C+D)`. `p_value = benar / N` (soal kosong dihitung salah), `null` bila `N = 0`.
`pick_percentage = round(pick_count / N × 100)`.

---

## 6. Fase eksekusi

### F0: Fondasi

**Tujuan:** konfigurasi lengkap, envelope JSend dipakai di mana-mana, 404/405/panic dibalas JSend, error validator diterjemahkan.

**File:** `internal/config/config.go`, `backend/.env.example`, `backend/.gitignore` (`/storage/`), `internal/jsend/jsend.go` + `jsend_test.go`,
`internal/handlers/bind.go` + `bind_test.go`, `internal/handlers/handler.go`, `internal/middleware/bodylimit.go`, `internal/router/router.go`
+ `router_test.go`, `cmd/api/main.go`.

**Langkah:**
1. `config.Load() (Config, error)`: tambah field di §3.1, `Location *time.Location` (dari `APP_TIMEZONE`), `AllowedOrigin` (scheme+host dari `APP_URL`),
   `TrustedProxies []string`. Cek production seperti §3.1. Dev dengan `JWT_SECRET` kosong: isi 32 byte acak dan `slog.Warn`.
2. `jsend`: `Success(c, status, data)`, `Fail(c, status, data)`, `FailMessage(c, status, msg string)`,
   `FailRedirect(c, status, msg, redirect string)`, `Error(c, status, msg, code string)`. Semua memanggil `c.AbortWithStatusJSON`.
3. `bind.go`: `bindJSON(c, dst) bool` dan `bindOptionalJSON` (body kosong = OK). Daftarkan `RegisterTagNameFunc` (nama tag `json`) pada
   `binding.Validator.Engine().(*validator.Validate)` sekali (`sync.Once`). Terjemahkan `validator.ValidationErrors` (tag: required, email, min, max,
   len, oneof, gte, lte, eqfield, url, numeric, datetime, dan default), `*json.UnmarshalTypeError` (`The X field must be a number.`/`…a string.`)
   ke 422. `*json.SyntaxError` dan `io.ErrUnexpectedEOF` → 400 `"The request body is not valid JSON."`. `*http.MaxBytesError` → 413.
   Pakai ulang tipe `flex*` di `flex.go` untuk field yang datang dari `FormData` (komponen `Form` mengirim semua nilai sebagai string).
4. `BodyLimit(1<<20)`: bungkus `c.Request.Body` dengan `http.MaxBytesReader` kecuali Content-Type multipart (handler upload memasang batasnya sendiri).
5. Router: `r.HandleMethodNotAllowed = true`; `NoRoute` → 404 `"Not found."`; `NoMethod` → 405; `gin.CustomRecovery` → `slog.Error` (dengan stack)
   lalu `jsend.Error(500, "Internal server error.", "internal_error")`; `SetTrustedProxies(cfg.TrustedProxies)`.
6. `Health` → `success {database: "ok"}` atau `error 503 "Database unavailable." code database_unavailable`.
7. `main.go`: `time.Local = time.UTC` (pgx mengembalikan `timestamptz` di zona lokal; ini membuat JSON selalu `Z`), `import _ "time/tzdata"`,
   tangani error `config.Load`. `AutoMigrate` tetap ada sampai F1.

**Kriteria selesai:** semua response (termasuk 404/405/panic) berbentuk JSend; test unit envelope dan terjemahan validasi hijau.

**Verifikasi:**
```bash
go build ./... && go vet ./... && go test ./...
go run ./cmd/api &   # lalu:
curl -s $API/api/health            # {"status":"success","data":{"database":"ok"}}
curl -s $API/api/nope              # 404 {"status":"fail","data":{"message":"Not found."}}
curl -s -X DELETE $API/api/health  # 405 fail
```

### F1: Tool migration, migrasi `users`, seeder admin

**Tujuan:** `AutoMigrate` diganti migration SQL berversi; seeder idempoten untuk akun development.

**Pilihan tool: `pressly/goose/v3`.** Alasan: satu file `.sql` per versi berisi `Up`+`Down`; mendukung `embed.FS` lewat `goose.NewProvider`
(tanpa state global); bekerja di atas `*sql.DB` yang sudah dibuka GORM/pgx, jadi tidak perlu driver kedua; `Status` dan `HasPending` sudah ada.
`golang-migrate` (disebut di skill `golang-database`) butuh dua file per versi dan driver database sendiri. Goose tetap memenuhi aturan skill:
migration dijalankan oleh tool eksternal, bukan runner buatan sendiri.

**File:** `internal/database/migrate.go`, `internal/database/migrations/00001_users.sql` (§4.1), `internal/database/database.go` (hapus `Migrate`),
`cmd/migrate/main.go`, `cmd/seed/main.go`, `internal/seed/seed.go`, `internal/seed/users.go`, `internal/auth/password.go` + test,
`internal/testutil/db.go` (`//go:build integration`), `internal/database/migrate_integration_test.go`, `internal/seed/seed_integration_test.go`,
`cmd/api/main.go`, `docs/api/README.md` (baru, hanya bagian "Development accounts").

**Langkah:**
1. `go get github.com/pressly/goose/v3@latest`. Import hanya package library, jangan `cmd/goose`. Pastikan direktif `go` di go.mod tidak naik melewati 1.26.
2. `migrate.go`: `//go:embed migrations/*.sql`; `NewMigrator(sqlDB) (*goose.Provider, error)` memakai `fs.Sub(..., "migrations")`.
3. `cmd/migrate`: argumen `up` | `down` (satu langkah) | `status`; argumen lain → pesan pemakaian dan exit 2.
4. `cmd/api`: hapus `database.Migrate`. Bila `provider.HasPending` true, `log.Fatal("pending migrations: run go run ./cmd/migrate up")`.
5. `auth.HashPassword`/`CheckPassword` dengan bcrypt cost 12 (variabel `auth.BcryptCost` agar test bisa memakai `bcrypt.MinCost`). Password > 72 byte ditolak validasi.
6. `seed.Run(ctx, db, opts)`: satu transaksi, setiap langkah idempoten. F1 berisi akun (lihat tabel di bawah) dengan `ON CONFLICT (email) DO NOTHING`
   dan `email_verified_at = now`. Di production langkah akun dilewati dengan log (A-30).
7. `testutil`: buka `TEST_DATABASE_URL`; bila DB belum ada, buat lewat koneksi ke database `postgres`. Jalankan migration up sekali per proses.
   `Reset(t)` men-`TRUNCATE … RESTART IDENTITY CASCADE` semua tabel kecuali `goose_db_version`.

Akun development (tulis di `docs/api/README.md`, **khusus development**):

| Email | Password | Role |
|---|---|---|
| `admin@l2-academy.test` | `password123` | admin |
| `siswa1@l2-academy.test` | `password123` | user (punya progres, akses, dan 1 sesi selesai sejak F7) |
| `siswa2@l2-academy.test` | `password123` | user (kosong) |

**Kriteria selesai:** DB lama (dibuat AutoMigrate) → `migrate up` tidak mengubah `users`. DB baru → `users` identik. `up/down/up` bersih.
Seeder dua kali tetap menghasilkan 3 user.

**Verifikasi:**
```bash
PGPASSWORD=l2secret pg_dump -h localhost -U l2 -s -t users l2_academy > /tmp/users-before.sql
go run ./cmd/migrate up && go run ./cmd/migrate status
PGPASSWORD=l2secret pg_dump -h localhost -U l2 -s -t users l2_academy > /tmp/users-after.sql
diff /tmp/users-before.sql /tmp/users-after.sql && echo "users unchanged"
go run ./cmd/seed && go run ./cmd/seed
PGPASSWORD=l2secret psql -h localhost -U l2 -d l2_academy -Atc "select email, role from users order by id"
go test -tags=integration -p 1 ./...
```

### F2: Auth JWT, middleware, dan test

**Tujuan:** semua endpoint auth di §5.2/§5.4, middleware `Authenticate`/`RequireAuth`/`RequireRole`/`SameOrigin`, rate limit login dan forgot.

**File:** `internal/database/migrations/00002_auth.sql` (§4.2), `internal/models/auth.go` (`RefreshToken`, `PasswordResetToken`, plus konstanta
`RoleAdmin`/`RoleUser` di `user.go`), `internal/auth/jwt.go`, `refresh.go`, `signed.go` + test, `internal/mail/mail.go`,
`internal/middleware/auth.go`, `origin.go`, `ratelimit.go` + test, `internal/handlers/auth.go`, `internal/router/router.go`, `cmd/api/main.go`,
`internal/handlers/auth_integration_test.go`.

**Langkah:**
1. `auth.Tokens{secret, now}`: `IssueAccess(user) (raw, expiresAt, err)` dengan claim `sub` (id string), `role`, `iat`, `exp` (+15m), `jti` (`crypto/rand.Text()`).
   `ParseAccess(raw)` memakai `jwt.WithValidMethods([]string{"HS256"})`, `jwt.WithExpirationRequired()`, `jwt.WithIssuedAt()`, leeway 5 detik.
2. `refresh.go` (fungsi dengan argumen `*gorm.DB`): `Issue(ctx, db, userID, remember, familyID *string)`, `Rotate(ctx, db, raw)` menurut A-24
   (cari via sha256 dengan `FOR UPDATE`: tidak ada/dicabut/kedaluwarsa → `ErrInvalidRefresh`; sudah dirotasi ≤ 30 detik → hanya access token;
   > 30 detik → cabut family + `ErrInvalidRefresh`; selain itu set `rotated_at` lalu buat token baru di family yang sama), `RevokeFamily`, `RevokeAllForUser`.
   Saat login, hapus token user yang sudah kedaluwarsa.
3. `signed.go`: `SignVerification(userID, email, expires)` dan `CheckVerification(...)` dengan HMAC-SHA256. Kuncinya `HMAC(JWT_SECRET, "email-verification")`,
   bandingkan dengan `hmac.Equal`. Token reset: `rand.Text()` disimpan sebagai sha256 dan dibandingkan dengan `subtle.ConstantTimeCompare`; berlaku 60 menit.
4. Cookie helper di `handlers/auth.go`: `setAuthCookies(c, access, refresh, remember)` dan `clearAuthCookies(c)` memakai `http.SetCookie`
   (`HttpOnly`, `SameSite=Lax`, `Secure=cfg.CookieSecure`, `Path=/`). `l2_refresh` tanpa Max-Age bila `remember=false`.
5. `mail.Sender{Send(ctx, to, subject, body string) error}`. `logSender` menulis ke `slog` (dev). `smtpSender` memakai `net/smtp` + STARTTLS
   bila `SMTP_HOST` terisi. Kegagalan kirim email di-log tetapi tidak menggagalkan register/forgot.
6. Middleware: `Authenticate(db, tokens)` membaca Bearer lalu cookie `l2_access`, parse, muat user dari DB, dan `c.Set` bila valid (tidak pernah abort).
   `CurrentUser(c) *models.User`. `RequireAuth()` → 401 (§5.1). `RequireRole("admin")` memeriksa **role di DB** → 403
   `{message: "You do not have access to this page.", redirect: "/dashboard"}`. `SameOrigin(cfg)` menurut §5.1.
   `Limits` fixed-window in-memory: `Allow(key string, limit int, window time.Duration) (ok bool, retryAfter time.Duration)`,
   map + mutex, sapu entri kedaluwarsa setiap 1000 panggilan. Komentar: `// shortcut: in-memory, one instance only; move to Redis when the API runs on more than one instance.`
7. Handler sesuai §5.4. Email di-trim dan di-lowercase. Register: validasi `name` required max 255, `email` required email max 255 unik,
   `password` required min 8 max 72, `password_confirmation` eqfield. Login memperbarui `last_active_at`.
   Forgot selalu 200 (tanpa enumerasi). Reset dan ganti password memanggil `RevokeAllForUser`.
8. Router: `api.Use(middleware.SameOrigin(cfg), middleware.Authenticate(db, tokens))`; grup `auth := api.Group("", RequireAuth())`.

**Kriteria selesai:** semua alur di §5.4 bagian Auth berjalan; refresh berotasi; reuse > 30 detik mencabut family; 401/403 berbentuk JSend; limit login aktif.

**Verifikasi:**
```bash
go run ./cmd/migrate up && go test ./... && go test -tags=integration -p 1 ./...
login admin | jq                                                    # success + Set-Cookie di /tmp/l2-admin.txt
curl -s -b /tmp/l2-admin.txt $API/api/auth/me | jq .data.user.role  # "admin"
curl -s -b /tmp/l2-admin.txt -c /tmp/l2-admin.txt -H "$O" -H "$J" -d '{}' $API/api/auth/refresh | jq .status
curl -s -H "$J" -d '{}' $API/api/auth/refresh | jq                  # 403 Cross-site request blocked (tanpa Origin)
for i in 1 2 3 4 5 6; do curl -s -o /dev/null -w '%{http_code} ' -H "$O" -H "$J" -d '{"email":"x@y.z","password":"wrongpass"}' $API/api/auth/login; done  # 422×5 lalu 429
```

### F3: Profile, settings, dashboard, learn

**Tujuan:** semua endpoint profil, settings, dashboard, dan learn sesuai tipe frontend; storage lokal; seed data learn/dashboard dari `demo.ts`/`demo-learn.ts`.

**File:** `00003_learn.sql` (§4.3), `internal/models/learn.go`, `internal/storage/storage.go` + test, `internal/handlers/profile.go`, `settings.go`,
`dashboard.go`, `learn.go`, `files.go`, `internal/seed/learn.go`, test integration per handler.

**Langkah:**
1. `storage.Storage{ Put(key string, r io.Reader) error; Open(key string) (File, error); Delete(key string) error }` dengan
   `File` = `io.ReadSeekCloser` + `Stat()`. `Local` memakai `os.OpenRoot(UPLOAD_DIR)` (aman dari path traversal), menulis ke file sementara lalu rename.
   Key wajib cocok `^[a-z0-9][a-z0-9/_.-]*$` dan tidak mengandung `..`.
2. Upload avatar: `http.MaxBytesReader` 2 MiB + 64 KiB; `c.FormFile("avatar")`; sniff 512 byte pertama dengan `http.DetectContentType` → hanya `image/png|jpeg|webp`.
   Gagal → 422 `{avatar: "The avatar must be a PNG, JPEG or WebP image."}` / `"…may not be greater than 2 MB."`. Key `avatars/{userID}-{rand.Text()}.{ext}`.
   `users.avatar = "/api/files/" + key`. File lama dihapus **setelah** commit.
3. `ServeFile`: hanya `^avatars/[A-Za-z0-9-]+\.(png|jpg|webp)$`; `http.ServeContent` + `X-Content-Type-Options: nosniff`; selain itu 404.
4. Learn menurut A-17/A-18: `LearnIndex` membangun `levels[]` (done/total/locked) dan `lessons[]` (status `done|current|open|locked`).
   `LearnShow` mengisi `lesson_progress.last_viewed_at` (upsert) dan mengembalikan `Lesson` (`quiz` tanpa kunci; `next_id` = lesson berikutnya di level yang sama, atau null).
   `LearnQuiz` menilai, upsert progres (`quiz_attempts+1`, `best_score = max`, `completed_at` saat lulus pertama kali), `activity_days +1`, lalu mengembalikan `QuizResult`.
5. Dashboard menurut A-19…A-22. Helper `currentStreak`/`longestStreak` murni (unit test). `activity` 140 elemen. `featured_posts`: 3 post `is_featured` terbaru.
   `level` dari helper `userLevel(ctx, db, userID)` yang **di F3 mengembalikan `nil`**. `admin.mock_tests` = 0 di F3. Keduanya dipasang di F7
   (komentar `// F7: …` di helper).
6. Profile/settings sesuai §5.4. `DestroyProfile` memverifikasi password, menghapus user (cascade), menghapus avatar, dan mengosongkan cookie.
7. Seed (idempoten): 25 lesson dengan id dan judul persis dari `demo-learn.ts` (rumus `(indeks level+1)*100 + i + 1`), `minutes = 8 + (i*5) % 9`.
   `intro`, `sections`, dan 3 soal kuis memakai konten generik demo (kunci 1, 2, 0). Lesson di-upsert `ON CONFLICT (id) DO UPDATE`, lalu
   `setval('lessons_id_seq', max(id))`. Dua post dari `demo.ts` (`is_featured=true`). Untuk siswa1: `access_grants` subscription "Pro D"
   berakhir now + 3 bulan (hanya bila belum ada), progres selesai untuk semua lesson A1 dan A2 serta 3 lesson pertama B1, `last_viewed_at`
   terbaru di lesson 304, dan `activity_days` 140 hari dengan pola `day % 9 == 0 ? 0 : (day*7) % 4`.

**Kriteria selesai:** respons cocok dengan `DashboardData`, `LearnData`, `Lesson`, `QuizResult`, `ProfileData`; lesson terkunci → 403 dengan redirect; avatar bisa diunggah, dilayani, dan dihapus.

**Verifikasi:**
```bash
go run ./cmd/migrate up && go run ./cmd/seed && go test ./... && go test -tags=integration -p 1 ./...
login siswa1 >/dev/null
curl -s -b /tmp/l2-siswa1.txt $API/api/dashboard | jq '.data | {level, progress, streak: .streak.current, n: (.streak.activity|length)}'
curl -s -b /tmp/l2-siswa1.txt "$API/api/learn?level=B1" | jq '.data.lessons[] | {id, status}'
BODY=$(curl -s -b /tmp/l2-siswa1.txt $API/api/learn/304 | jq -c '{answers: ([.data.quiz[] | {key: (.id|tostring), value: 0}] | from_entries)}')
curl -s -b /tmp/l2-siswa1.txt -H "$O" -H "$J" -d "$BODY" $API/api/learn/304/quiz | jq   # QuizResult
curl -s -b /tmp/l2-siswa1.txt $API/api/learn/501 | jq .data                              # 403 + redirect (C1 terkunci)
curl -s -b /tmp/l2-siswa1.txt -H "$O" -F avatar=@../frontend/public/apple-touch-icon.png $API/api/profile/avatar | jq
```
(Catatan: setelah F3, `level` masih `null` sampai F7.)

### F4: Skema TOEFL dan seeder paket

**Tujuan:** tabel TOEFL, blueprint sebagai data, aturan murni (markup, konversi perkiraan), data referensi, dan satu paket lengkap berisi 140 soal original.

**File:** `00004_toefl.sql` (§4.4), `internal/models/toefl.go`, `internal/toefl/blueprint.go`, `markup.go`, `estimate.go` + test,
`internal/seed/toefl.go`, `internal/seed/wav.go`, `internal/seed/data/itp-01/listening.json`, `structure.json`, `reading.json`,
`internal/seed/toefl_test.go` (validasi pack, tanpa DB).

**Langkah:**
1. `toefl.Level1` (variabel blueprint, sumber dikutip di komentar): tiap section memuat `Kind`, `Title`, `Position`, `DurationSeconds`
   (2100/1500/3300), `QuestionCount` (50/40/50), `MinScaled`/`MaxScaled` (31–68, 31–68, 31–67), dan `Parts` (key, label, count).
   Label: `Part A: Short conversations`, `Part B: Longer conversations`, `Part C: Talks`, `Structure`, `Written Expression`.
   Untuk Reading: `Main idea`, `Detail`, `Vocabulary`, `Reference`, `Inference` (QuestionCount per tipe tidak ditetapkan).
   Konstanta `TotalMin=310`, `TotalMax=677`. Unit test: jumlah soal 140, durasi 115 menit.
2. `toefl.ParseUnderlines(prompt) ([4]string, error)`: regex `\[([A-D])\](.+?)\[/([A-D])\]`; wajib tepat 4 segmen berurutan A, B, C, D dengan tag buka = tag tutup;
   tidak boleh ada `[`/`]` yatim yang membentuk tag. `StripUnderlines` untuk preview. Test table-driven: valid, kurang, urutan salah, nested, tag tak tertutup.
3. `toefl.EstimateTable(kind) []int`: `scaled[raw] = min + round(raw*(max-min)/n)` dengan `math.Round`. Test: raw 0 → 31, raw n → max,
   monoton, contoh L25 → 50, S20 → 50, R25 → 49.
4. Seeder (lanjutan `seed.Run`, idempoten): `score_conversions` dari `EstimateTable` (`ON CONFLICT DO NOTHING` agar suntingan admin tidak tertimpa).
   `cefr_cut_scores` dari Lampiran A (`ON CONFLICT DO NOTHING`). WAV hening `audio/placeholder.wav` (8 kHz, mono, 8-bit, 3 detik, header RIFF
   ditulis manual) ditulis bila belum ada. Paket `ITP-SIM-01` dari JSON: bila `code` sudah ada, lewati seluruh paket. Bila belum: buat tryout
   (`is_active=true`, jendela null), 3 section dari blueprint, stimulus dan soal berurutan sesuai file (`position` = urutan). Opsi Written Expression
   diturunkan dari markup.
5. Format JSON (satu file per section):
   ```jsonc
   { "kind": "listening",
     "stimuli": [ { "kind": "audio", "title": "Conversation 1", "transcript": "W: …\nM: …\nNARRATOR: What does the man mean?",
                    "questions": [ { "part": "A", "prompt": "What does the man mean?",
                                     "options": { "A": "…", "B": "…", "C": "…", "D": "…" },
                                     "answer_key": "C", "explanation": "…" } ] } ] }
   // structure.json: { "kind": "structure", "questions": [ { "part": "structure"|"written_expression", "prompt": "…", "options"?: {…}, "answer_key", "explanation" } ] }
   // reading.json:   { "kind": "reading", "stimuli": [ { "kind": "passage", "title", "passage", "questions": [ { "question_type", … } ] } ] }
   ```
6. Tulis konten sesuai **Lampiran B**. `toefl_test.go` memvalidasi pack: 140 soal; jumlah per part tepat (30/8/12/15/25 dan 5 passage × 10);
   setiap soal Part A punya stimulus sendiri; Part B 2×4; Part C 3×4; semua markup WE valid; semua `explanation` dan `transcript` terisi;
   distribusi kunci tiap huruf 30–40 dari 140; tidak ada kunci yang sama lebih dari 3 kali berturut-turut; tidak ada opsi duplikat dalam satu soal.

**Kriteria selesai:** `go run ./cmd/seed` menghasilkan paket `ITP-SIM-01` dengan 140 soal dan dua kali jalan tidak menggandakan apa pun; test pack hijau.

**Verifikasi:**
```bash
go run ./cmd/migrate up && go run ./cmd/seed && go run ./cmd/seed && go test ./...
PGPASSWORD=l2secret psql -h localhost -U l2 -d l2_academy -Atc "
 select s.kind, coalesce(q.part, q.question_type), count(*) from questions q join tryout_sections s on s.id=q.section_id group by 1,2 order by 1,2;
 select section_kind, count(*), min(scaled_score), max(scaled_score) from score_conversions group by 1;
 select * from cefr_cut_scores order by total_min desc;"
ls -l storage/uploads/audio/placeholder.wav
```

### F5: CRUD admin

**Tujuan:** endpoint admin untuk paket, section, stimulus (termasuk audio), soal, dan tabel konversi, dengan aturan A-12/A-13.

**File:** `internal/handlers/admin_tryouts.go`, `admin_sections.go`, `admin_stimuli.go`, `admin_questions.go`, `admin_scores.go`,
`internal/router/router.go`, `internal/handlers/admin_integration_test.go`.

**Langkah:**
1. Grup `admin := api.Group("/admin", RequireAuth(), RequireRole("admin"))`. Helper `loadTryout`, `loadSection(tryoutID)`, `loadStimulus(sectionID)`,
   dan `loadQuestion(sectionID)`; bila tidak cocok, 404.
2. Tryout: store membuat paket dan 3 section dalam satu transaksi. Parsing waktu sesuai A-33. Aktivasi memvalidasi kelengkapan (A-12) dengan query
   hitung per part/type. Destroy: bila ada sesi → 409; bila tidak, hapus dan hapus file audio stimulusnya setelah commit.
   `has_sessions` = `EXISTS(select 1 from exam_sessions where tryout_id=…)`.
3. Section update: `duration_seconds = round(duration_minutes*60)` dalam rentang 60–10800; `kind` dan `position` tidak bisa diubah.
4. Stimulus: validasi `kind` vs section (§5.4). Upload audio: `MaxBytesReader` 20 MiB + 64 KiB; sniff → `audio/mpeg` (mp3), `audio/wave` (wav),
   atau `application/ogg` (ogg). Key `audio/{stimulusID}-{rand.Text()}.{ext}`. File lama dihapus setelah commit. `duration_seconds` opsional.
   `GET …/audio` (admin) melayani file lewat `ServeContent`.
5. Question: validasi per section (§5.4). Written Expression memakai `toefl.ParseUnderlines`. Aturan A-13: bila paket punya sesi, perubahan
   `answer_key`/`part`/`question_type`/`stimulus_id` atau delete → 409 `"This test already has attempts. Only the wording and explanation can change."`.
   `number` = urutan `(position, id)` dalam section.
6. Score conversion: validasi rows (§5.4); ganti seluruh baris section dalam satu transaksi (`DELETE` lalu `INSERT`), set `is_estimate` dari body.
7. `AdminDefaults` dari blueprint.

**Kriteria selesai:** user biasa → 403 di semua `/api/admin/*`; tanpa login → 401; CRUD berjalan; aturan 409 dan 422 teruji.

**Verifikasi:**
```bash
go test ./... && go test -tags=integration -p 1 ./...
login admin >/dev/null; login siswa2 >/dev/null
curl -s -b /tmp/l2-siswa2.txt $API/api/admin/tryouts | jq .status             # "fail" (403)
TID=$(curl -s -b /tmp/l2-admin.txt -H "$O" -H "$J" -d '{"code":"itp-test-02","title":"Draft","is_active":false}' $API/api/admin/tryouts | jq .data.tryout.id)
curl -s -b /tmp/l2-admin.txt -X PUT -H "$O" -H "$J" -d '{"code":"ITP-TEST-02","title":"Draft","is_active":true}' $API/api/admin/tryouts/$TID | jq   # 422 is_active
LS=$(curl -s -b /tmp/l2-admin.txt $API/api/admin/tryouts/$TID/sections | jq '.data.sections[] | select(.kind=="listening") | .id')
ST=$(curl -s -b /tmp/l2-admin.txt -H "$O" -H "$J" -d '{"kind":"audio","title":"Test audio"}' $API/api/admin/tryouts/$TID/sections/$LS/stimuli | jq .data.stimulus.id)
curl -s -b /tmp/l2-admin.txt -H "$O" -F audio=@storage/uploads/audio/placeholder.wav -F duration_seconds=3 \
  $API/api/admin/tryouts/$TID/sections/$LS/stimuli/$ST/audio | jq .data.stimulus.audio_url
curl -s -b /tmp/l2-admin.txt -H "$O" -F audio=@../frontend/public/apple-touch-icon.png $API/api/admin/tryouts/$TID/sections/$LS/stimuli/$ST/audio | jq   # 422 audio
curl -s -b /tmp/l2-admin.txt -X DELETE -H "$O" $API/api/admin/tryouts/$TID | jq   # 200, data null
```

### F6: Alur ujian siswa

**Tujuan:** katalog, detail, start/resume, dan state machine ujian (§5.3) termasuk events dan audio.

**File:** `internal/exam/service.go`, `state.go`, `scoring.go` (stub, lihat langkah 5), `internal/handlers/tryouts.go`, `exams.go`,
`internal/router/router.go`, `cmd/api/main.go`, `internal/exam/service_integration_test.go`.

**Langkah:**
1. `exam.Service{DB *gorm.DB; Now func() time.Time}`. Konstanta `Grace = 5*time.Second`, `BreakSeconds = 10`, `MaxStrikes = 2`, `MaxEvents = 500`.
   Error domain: `ErrNotFound`, `*ConflictError{Message, Redirect}`, `*FieldError{Field, Message}`. Handler memetakannya ke 404/409/422
   (satu helper `writeExamError`).
2. `withSession(ctx, userID, token, fn)`: transaksi, `SELECT … FOR UPDATE` (GORM `clause.Locking{Strength: "UPDATE"}`) dengan
   `token AND user_id`, lalu `expire()` (R2), lalu `fn`.
3. Method: `Start`, `State`, `SaveAnswer`, `NextSection`, `Finish`, `RecordEvent`, `AudioStimulus`, sesuai R1–R10. `State` membangun `ExamState`:
   soal urut `(position, id)`, `number` per section, `stimuli` hanya yang dirujuk soal section aktif, `played` = ada event `audio_play`.
   **Jangan pernah** memuat kolom `answer_key`/`explanation`/`transcript` ke DTO ujian (pilih kolom eksplisit di query).
4. Handler katalog/detail/start memakai bentuk §5.4. `activity_days +1` saat start (sesi baru) dan saat finish.
5. `finalize(tx, sess, reason, at)` mengisi `is_correct` di `exam_answers` (`UPDATE … FROM questions`), mengisi status/`completed_at`/`finish_reason`,
   lalu memanggil `s.score(tx, sess)`. **Di F6 `score` hanya `return nil`**; F7 mengisinya. Respons `finish` di F6 mengirim `total_score: null`.

**Kriteria selesai:** seluruh kasus state machine di §7.2 lulus; respons ujian tidak pernah memuat kunci, pembahasan, atau transcript.

**Verifikasi:**
```bash
go test ./... && go test -tags=integration -p 1 ./...
login siswa2 >/dev/null
TOKEN=$(curl -s -b /tmp/l2-siswa2.txt -X POST -H "$O" $API/api/tryouts/ITP-SIM-01/start | jq -r .data.token)
curl -s -b /tmp/l2-siswa2.txt $API/api/exams/$TOKEN | jq '.data | {status: .session.status, rem: .active_section.remaining_seconds, n: (.questions|length)}'
curl -s -b /tmp/l2-siswa2.txt $API/api/exams/$TOKEN | grep -cE '"(answer_key|explanation|transcript|is_correct)":'   # 0
Q=$(curl -s -b /tmp/l2-siswa2.txt $API/api/exams/$TOKEN | jq '.data.questions[0].id')
curl -s -b /tmp/l2-siswa2.txt -H "$O" -H "$J" -d "{\"question_id\":$Q,\"answer\":\"B\",\"is_flagged\":false,\"time_spent_seconds\":12,\"current_index\":0}" $API/api/exams/$TOKEN/answer | jq
S=$(curl -s -b /tmp/l2-siswa2.txt $API/api/exams/$TOKEN | jq '.data.active_section.id')
curl -s -b /tmp/l2-siswa2.txt -H "$O" -H "$J" -d "{\"section_id\":$S}" $API/api/exams/$TOKEN/next-section | jq   # section_break
curl -s -b /tmp/l2-siswa2.txt -H "$O" -H "$J" -d "{\"section_id\":$S}" $API/api/exams/$TOKEN/next-section | jq   # in_progress, section 2
login siswa1 >/dev/null; curl -s -b /tmp/l2-siswa1.txt $API/api/exams/$TOKEN | jq   # 404
```

### F7: Skoring, result, evaluation, history

**Tujuan:** skor dihitung dalam transaksi finish; endpoint result, evaluation, history; statistik admin; dashboard `level` dan `mock_tests` terpasang; sesi demo siswa1.

**File:** `internal/toefl/score.go` + `score_test.go`, `internal/exam/scoring.go`, `stats.go`, `internal/handlers/results.go`, `tryouts.go` (history),
`admin_stats.go`, `dashboard.go` (`userLevel`, `mock_tests`), `learn.go` (placement), `internal/seed/demo_session.go`, test integration.

**Langkah:**
1. `toefl` (murni): `Total(l, s, r int) int` = `int(math.Round(float64(l+s+r) * 10 / 3))`;
   `CEFR(cuts []CutScore, total int) string` dan `SectionCEFR(cuts, kind, scaled) string` (level tertinggi yang terpenuhi, kalau tidak `"A1"`);
   `Convert(table map[int]Row, correct int) (scaled int, estimate bool, err error)`, yang error bila baris tidak ada.
2. `exam.score(tx, sess)`: satu query agregat per (section, part, question_type) → correct/answered/total/time; muat 3 baris konversi + cut score;
   bangun `Result` (tanpa `tryout`/`session`); simpan `*_score`, `total_score`, `cefr_level`, dan `score_report`. Error konversi → rollback → 500 dan
   log `"score conversion table incomplete"`. `disclaimer`: `"Unofficial TOEFL ITP-style practice score. Not an ETS score."` ditambah
   `" Score conversion is an estimate."` bila `is_estimate`.
3. `Result`: dari `score_report` + data sesi/paket. `Evaluation`: query soal + jawaban sesi + agregat kohort (§5.4 definisi statistik); stimulus
   menyertakan `transcript`. Keduanya: pemilik saja (404), sesi belum selesai → 409 dengan redirect.
4. `TryoutHistory` (paginated) dari sesi completed user, terbaru dulu.
5. `AdminParticipants` (paginated + `summary`) dan `AdminItemStats` (`exam/stats.go`, dipakai juga oleh `Evaluation`).
6. Pasang `userLevel` = `cefr_level` sesi completed terakhir, dan `admin.mock_tests` = `count(tryouts)`.
7. Seed sesi demo siswa1 (idempoten: hanya bila siswa1 belum punya sesi completed; dilewati di production) dengan memanggil `exam.Service` dan
   `Now` yang dimundurkan 2 hari. Benar 30 L, 25 S, 30 R (soal lain kosong) → 53/54/53 → total 533 → B1, cocok dengan `placement` demo.

**Kriteria selesai:** finish menyimpan skor yang benar; result/evaluation/history sesuai §5.4; statistik cocok dengan hitungan manual di test; dashboard siswa1 `level = "B1"`.

**Verifikasi:**
```bash
go test ./... && go test -tags=integration -p 1 ./...
go run ./cmd/seed
login siswa1 >/dev/null
T=$(curl -s -b /tmp/l2-siswa1.txt "$API/api/tryouts/history" | jq -r '.data.items[0].token')
curl -s -b /tmp/l2-siswa1.txt $API/api/results/$T | jq '.data.score, [.data.sections[] | {kind, scaled_score, cefr}]'   # total 533, B1
curl -s -b /tmp/l2-siswa1.txt $API/api/evaluations/$T | jq '.data.items[0] | {your_answer, correct_answer, p_value, options}'
curl -s -b /tmp/l2-siswa1.txt $API/api/dashboard | jq .data.level   # "B1"
login admin >/dev/null
PID=$(curl -s -b /tmp/l2-admin.txt "$API/api/admin/tryouts?per_page=100" | jq '.data.items[] | select(.code=="ITP-SIM-01") | .id')
curl -s -b /tmp/l2-admin.txt $API/api/admin/tryouts/$PID/item-stats | jq '.data.completed_sessions, .data.items[0]'
curl -s -b /tmp/l2-admin.txt $API/api/admin/tryouts/$PID/participants | jq '.data.summary'
```

### F8: `docs/api/` dan adaptasi frontend minimal ke JSend

**Tujuan:** dokumentasi API untuk frontend, ditambah perubahan frontend **paling kecil** agar mode non-demo bisa membaca JSend dan mempertahankan sesi.

**File dokumentasi:** `docs/api/README.md`, `auth.md`, `profile.md`, `dashboard.md`, `learn.md`, `tests.md`, `exam.md`, `results.md`, `admin.md`, `frontend-migration.md`.

**File frontend (daftar tertutup):**
- `frontend/src/lib/api/request.ts`, `frontend/src/lib/api/server.ts`, `frontend/src/lib/auth.ts`, `frontend/src/app/demo-api/[...path]/route.ts`, `frontend/src/lib/api/endpoints.ts`
- `frontend/src/proxy.ts` (baru, A-25)
- rename identifier saja (agar `tsc` lolos setelah rename di `endpoints.ts`): `src/components/pages/tryout/exam.tsx:251` (`api.exams.nextSubtest` → `nextSection`),
  `src/app/(app)/admin/tryouts/[tryout]/subtests/page.tsx:10` (`api.admin.subtests` → `sections`), `src/components/pages/admin/subtests/index.tsx:58` (`api.admin.subtest` → `section`).
  **Logika halaman tryout tidak diubah** (A-34).

**Langkah dokumentasi:**
1. `README.md`: base URL (`/api` lewat rewrite Next; langsung `http://localhost:8080`); alur auth (cookie, refresh, proxy, Bearer); JSend; tabel status + kode error (§5.1);
   pagination; konvensi tanggal; CSRF; rate limit; akun development (dari F1); cara menjalankan (`docker compose up -d postgres`, `go run ./cmd/migrate up`,
   `go run ./cmd/seed`, `go run ./cmd/api`).
2. Satu file per domain. Untuk **setiap endpoint**: method, path, auth/role, body request, contoh respons success/fail/error, tipe TypeScript, daftar kode status.
   Ambil dari §5.4 dan **cocokkan dengan handler yang sebenarnya** (jalankan curl tiap endpoint dan tempel respons nyata yang sudah dipangkas).
3. `exam.md`: diagram state machine (§5.3), tabel R1–R10, alur klien yang dianjurkan: render dari `ExamState`; autosave per klik; sinkronkan timer dengan
   `remaining_seconds`; saat 0 → `next-section` (langkah 1) → tampilkan jeda `break_seconds` → `next-section` (langkah 2) → `router.refresh()`;
   `visibilitychange` → `events`; `audio_play` sebelum memutar; render markup Written Expression.
4. `frontend-migration.md`: (a) perubahan request/server/auth/demo-api/proxy beserta alasannya; (b) perubahan `endpoints.ts`; (c) tabel §2.3 lengkap
   per halaman dan daftar halaman admin baru yang dibutuhkan; (d) teks UI yang harus diganti ("UTBK", "Skor IRT", "Subtes", "PTN").

**Langkah frontend:**
1. `request.ts`: parse envelope. `success` → `data = body.data ?? {}`. `fail` → `data = body.data ?? {}`, dan bila status 422, `errors` = entri string dari `body.data`.
   `error` → `data = {message: body.message}`. Bila status 401 dan URL tidak diawali `/api/auth/`, panggil `POST /api/auth/refresh` (body `{}`) sekali;
   bila sukses, ulangi request asli satu kali. `ApiResult` tetap sama, sehingga `use-visit.ts`, `use-form.ts`, dan `form.tsx` tidak perlu diubah.
2. `server.ts` (cabang non-demo): `const data = body?.data`; bila `data?.redirect` string → `redirect()`; 401 → `/login`; 404 → `notFound()`;
   `!response.ok || body?.status !== 'success'` → throw; `return data as T`. Cabang demo tidak berubah.
3. `auth.ts`: baca `body.data.user` dan `body.data.password_rules`.
4. `demo-api/route.ts`: helper `ok(data, status=200)` → `{status:'success', data}` dan `fail(data, status)` → `{status:'fail', data}`; ganti setiap `NextResponse.json`.
   `demo.ts` tidak diubah (dipakai langsung oleh `server.ts` tanpa HTTP).
5. `endpoints.ts`: rename `exams.nextSubtest` → `nextSection` (`/next-section`), `admin.subtests`/`subtest` → `sections`/`section` (`/sections`),
   ubah path `admin.questions`/`question` ke `/sections/`. Tambah `auth.refresh`, `exams.events`, `exams.audio(token, stimulusId)`,
   `admin.stimuli`, `admin.stimulus`, `admin.stimulusAudio`, `admin.scoreConversions`, `admin.scoreConversion(kind)`, `admin.participants(id)`, `admin.itemStats(id)`.
6. `src/proxy.ts`: baca dulu `node_modules/next/dist/docs/01-app/01-getting-started/16-proxy.md` dan referensi API proxy (sesuai `frontend/AGENTS.md`). Isinya:
   ```ts
   import { NextResponse } from 'next/server';
   import type { NextRequest } from 'next/server';

   const apiUrl = process.env.API_URL ?? 'http://localhost:8080';

   // Server components forward the browser's cookies to the API but cannot store new ones, so refresh before rendering.
   export async function proxy(request: NextRequest) {
       if (process.env.DEMO_MODE === 'true' || request.cookies.has('l2_access') || !request.cookies.has('l2_refresh')) {
           return NextResponse.next();
       }
       const refreshed = await fetch(`${apiUrl}/api/auth/refresh`, {
           method: 'POST',
           headers: { Cookie: request.headers.get('cookie') ?? '', Origin: request.nextUrl.origin, 'Content-Type': 'application/json', Accept: 'application/json' },
           body: '{}',
           cache: 'no-store',
       }).catch(() => null);
       const setCookies = refreshed?.headers.getSetCookie() ?? [];
       if (setCookies.length === 0) {
           return NextResponse.next();
       }
       for (const cookie of setCookies) {
           const [pair] = cookie.split(';');
           const at = pair.indexOf('=');
           request.cookies.set(pair.slice(0, at), pair.slice(at + 1));
       }
       const response = NextResponse.next({ request: { headers: request.headers } });
       setCookies.forEach((cookie) => response.headers.append('set-cookie', cookie));

       return response;
   }

   export const config = { matcher: ['/((?!api|demo-api|_next/static|_next/image|images|fonts|favicon.ico|favicon.svg|apple-touch-icon.png|robots.txt).*)'] };
   ```

**Kriteria selesai:** dokumen lengkap untuk setiap endpoint di §5.2; `tsc` dan lint frontend bersih; login/dashboard/learn/profile berjalan di mode non-demo
lewat `localhost:3000`; mode demo tetap berjalan; setelah `l2_access` dihapus manual, membuka `/dashboard` tidak me-redirect ke `/login`.

**Verifikasi:**
```bash
cd frontend && npx tsc --noEmit && npm run lint
# terminal 1: cd backend && go run ./cmd/api
# terminal 2: cd frontend && DEMO_MODE=false API_URL=http://localhost:8080 npm run dev
curl -s -c /tmp/fe.txt -H 'Origin: http://localhost:3000' -H "$J" -d '{"email":"siswa1@l2-academy.test","password":"password123"}' http://localhost:3000/api/auth/login | jq .status   # Origin diteruskan rewrite
curl -s -b /tmp/fe.txt http://localhost:3000/api/dashboard | jq .data.level
sed -i '' '/l2_access/d' /tmp/fe.txt && curl -s -o /dev/null -w '%{http_code}\n' -b /tmp/fe.txt http://localhost:3000/dashboard   # 200, bukan 307 ke /login
# mode demo: cd frontend && npm run dev → login admin@demo.l2 di browser, dashboard tampil
```

### F9: Hardening

**Tujuan:** sisa rate limit, logging terstruktur, graceful shutdown, header keamanan, dan test end-to-end.

**File:** `internal/middleware/logger.go`, `ratelimit.go`, `internal/router/router.go`, `cmd/api/main.go`, `internal/e2e/e2e_integration_test.go`.

**Langkah:**
1. Logging: `slog.NewJSONHandler` di production, text handler di dev (`slog.SetDefault`). Middleware `RequestLogger` menggantikan `gin.Logger`:
   `request_id` (header `X-Request-ID` atau `rand.Text()`, dikembalikan di response), method, **path tanpa query** (query link verifikasi berisi tanda tangan),
   status, latency, `user_id`. Jangan pernah me-log body, password, token, atau cookie. Recovery memakai `request_id` yang sama.
2. Rate limit sisa dari tabel §5.1 (register, reset, verification-notification, confirm-password, events).
3. `cmd/api`: `http.Server{ReadHeaderTimeout: 10s, ReadTimeout: 60s, WriteTimeout: 120s, IdleTimeout: 120s}` + `signal.NotifyContext(SIGINT, SIGTERM)`
   + `Shutdown` dengan timeout 10 detik (sesuai skill gin).
4. Header untuk semua respons: `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`. Untuk respons API: `Cache-Control: no-store` kecuali file.
5. E2E (`//go:build integration`, server `httptest` dari `router.New` + seed + `exam.Service.Now` yang dikendalikan test):
   (a) register → me → logout → login(remember) → refresh → reuse token lama > 30 detik → 401 dan family dicabut;
   (b) siswa: start → jawab beberapa soal tiap section → biarkan section 1 kedaluwarsa (majukan jam) → show = `section_break` → next-section ×3 → finish → result + evaluation → history;
   (c) anti-cheat: 2 strike → `completed/anti_cheat`;
   (d) admin: buat paket → isi soal dari pack seed via API → aktivasi → statistik setelah 2 sesi selesai (p-value dan picks dicek manual);
   (e) CSRF: POST tanpa Origin → 403; dengan Content-Type `text/plain` → 415.
6. `go test -race` untuk unit test; jalankan `govulncheck ./...` bila tersedia (opsional, jangan ditambahkan sebagai dependency).

**Kriteria selesai:** semua test (unit, integration, e2e) hijau dengan `-race`; log production berformat JSON tanpa data sensitif; server mati bersih saat SIGTERM.

**Verifikasi:**
```bash
go build ./... && go vet ./... && go test -race ./... && go test -race -tags=integration -p 1 ./...
APP_ENV=production go run ./cmd/api   # harus gagal: JWT_SECRET/APP_URL/SMTP_HOST tidak valid
go run ./cmd/api & PID=$!; curl -s -D - $API/api/health -o /dev/null | grep -i x-request-id; kill -TERM $PID; wait $PID; echo "exit $?"
```

---

## 7. Strategi testing

### 7.1 Jenis dan perintah

| Jenis | Lokasi | Perintah | Butuh DB |
|---|---|---|---|
| Unit | `*_test.go` tanpa build tag | `go test ./...` | tidak |
| Integration | `*_integration_test.go` dengan `//go:build integration` | `go test -tags=integration -p 1 ./...` | Postgres docker-compose, DB `l2_academy_test` |
| E2E | `internal/e2e` (tag integration) | sama dengan integration | ya |

`-p 1` dipakai karena semua package integration berbagi satu database test. Setiap test memanggil `testutil.Reset(t)`. Test DB tidak memakai `t.Parallel()`.
Test HTTP memakai `httptest` dengan `router.New(handler)` asli. Jam dikendalikan lewat `exam.Service.Now` dan `auth.Tokens.now`, tidak pernah `time.Sleep`.

### 7.2 Kasus wajib

**Skoring (unit, `internal/toefl`):**
- `Total`: (31,31,31) → 310; (68,68,67) → 677; (50,50,49) → 497; (55,53,55) → 543; (53,54,53) → 533.
- `CEFR` total: 620 → C1, 619 → B2, 543 → B2, 542 → B1, 433 → B1, 432 → A2, 343 → A2, 342 → A1.
- `SectionCEFR`: L 62 → C1, 61 → B2, 38 → A2, 37 → A1; S 64 → C1, 63 → B2, 32 → A2, 31 → A1; R 60 → C1, 59 → B2, 41 → B1, 40 → A2, 33 → A2, 32 → A1.
- `Convert`: baris hilang → error; `EstimateTable`: batas, monoton, contoh di F4.
- `ParseUnderlines`: valid/kurang/urutan salah/nested/tidak tertutup.
- Blueprint: 140 soal, 115 menit.

**JWT dan auth (unit + integration):** token valid; kedaluwarsa (jam dimajukan 16 menit) → 401; signature diubah satu karakter → 401; `alg: none` → 401;
ditandatangani HS384 dengan secret yang sama → 401; secret lain → 401; tanpa `exp` → 401; user role `user` ke `/api/admin/tryouts` → 403 JSend;
role di claim `admin` tetapi role DB `user` → 403 (DB adalah sumber kebenaran); refresh rotasi, reuse ≤ 30 detik → hanya access token, > 30 detik → family dicabut;
logout mencabut family; ganti password mencabut semua token lain; rate limit login → 429 + `Retry-After`.

**JSend (unit):** bentuk `success`/`fail`/`error`; `DELETE` → `data: null`; 404/405/panic lewat router; 422 nested `answers.0.question_id`; JSON rusak → 400; body > 1 MiB → 413.

**State machine ujian (integration, `internal/exam` + handler):**

| # | Kasus | Harapan |
|---|---|---|
| 1 | start dua kali | 201 lalu 200 dengan token sama |
| 2 | start paralel (2 goroutine) | satu sesi; keduanya mengembalikan token sama |
| 3 | show | tidak ada key JSON `answer_key`/`explanation`/`transcript`/`is_correct` di body mentah |
| 4 | answer di deadline + 4 detik | 200 |
| 5 | answer di deadline + 6 detik | 409; status menjadi `section_break` |
| 6 | answer ke soal section 2 saat section 1 aktif | 409 |
| 7 | answer ke `question_id` milik paket lain | 422 `question_id` |
| 8 | answer payload sama dua kali | satu baris, state sama |
| 9 | next-section langkah 1 / 2 / panggilan ketiga dengan `section_id` lama | `section_break` / section 2 dengan deadline = now + 25 menit / 200 tanpa perubahan |
| 10 | next-section paralel (2 goroutine, `section_id` sama) | maju tepat satu langkah per panggilan; tidak ada section terlewat |
| 11 | answer ke section 1 setelah berada di section 2 | 409 |
| 12 | section terakhir kedaluwarsa | show → 409 redirect result; `completed`, `time_up`, `completed_at = deadline` |
| 13 | finish dua kali | 200 dua kali, total sama |
| 14 | token milik user lain pada show/answer/next/finish/events/audio/result/evaluation | 404 |
| 15 | result/evaluation sebelum selesai | 409 + redirect exam |
| 16 | dua `visibility_hidden` | `completed/anti_cheat`, respons `finished: true` |
| 17 | `visibility_hidden` saat `section_break` | dicatat, strike tetap |
| 18 | `audio_play` dua kali | 409 kedua |
| 19 | audio stimulus section non-aktif | 409 |
| 20 | admin ubah durasi saat sesi berjalan | deadline sesi tidak berubah |
| 21 | finish dengan `answers` batch | jawaban valid tersimpan sebelum skoring |

**Admin (integration):** 401/403; aktivasi paket tidak lengkap → 422; hapus paket bersesi → 409; ubah `answer_key` setelah ada sesi → 409, ubah `explanation` → 200;
upload audio bukan audio → 422; konversi tidak monoton atau baris kurang → 422; item-stats cocok dengan data buatan test (mis. 3 sesi: A, A, kosong → picks A=2, blank=1).

**Migration dan seed (integration):** `up → down sampai 0 → up` bersih; seeder dua kali tidak menggandakan data; seeder tidak menimpa tabel konversi yang sudah diedit.

---

## 8. Risiko dan keputusan terbuka

| # | Risiko / keputusan | Dampak | Mitigasi sekarang | Perlu keputusan |
|---|---|---|---|---|
| 1 | Tabel konversi resmi ETS tidak publik dan berbeda per form tes | Skor tidak akurat | Seed perkiraan linear, `is_estimate`, `disclaimer`, admin bisa mengedit, snapshot per sesi | Sumber tabel yang lebih baik (data kalibrasi sendiri setelah ada kohort, atau data berlisensi) |
| 2 | Cut score C1 total 620 vs 627 | Level C1 berbeda di rentang 620–626 | Seed 620 (scoring page + descriptor 2025), kolom `source` | Konfirmasi angka yang dipakai |
| 3 | Storage audio lokal vs S3 | Disk lokal tidak cocok untuk multi-instance/container ephemeral; bandwidth | Interface `storage.Storage`, satu implementasi `Local` | Pilih S3/R2/GCS sebelum deploy multi-instance |
| 4 | Pengiriman email reset/verifikasi | Tanpa SMTP, user tidak bisa reset | Driver log (dev), production wajib `SMTP_HOST` | Provider SMTP, domain pengirim, SPF/DKIM |
| 5 | `src/proxy.ts` (A-25) adalah file frontend baru | Di luar daftar file frontend di brief | Dibatasi satu file ±30 baris | Setuju? Alternatif: backend menerima refresh cookie sebagai auth untuk GET (lebih sederhana, tetapi mengaburkan pemisahan access/refresh) |
| 6 | Rewrite Next mungkin tidak meneruskan header `Origin` | Semua POST browser → 403 | Diverifikasi di F8 | Bila gagal: izinkan `X-Forwarded-Host` dari proxy tepercaya sebagai pengganti |
| 7 | Rate limit in-memory | Tidak berlaku lintas instance | Komentar `shortcut:` | Redis saat scale out |
| 8 | Access token tetap valid ≤ 15 menit setelah logout/ganti password | Jendela kecil penyalahgunaan | Refresh token dicabut; TTL pendek | Terima, atau tambah `token_version` di users |
| 9 | Audio play-once hanya soft (A-07) | Bisa direkam via devtools | Endpoint terbatas section aktif + unique event | Terima untuk simulasi |
| 10 | Halaman tryout frontend tidak cocok dengan API baru (A-34) | `/tryout/*` rusak di mode non-demo sampai migrasi | `frontend-migration.md` lengkap; mode demo tetap jalan | Jadwalkan tugas migrasi frontend |
| 11 | Merek dagang ETS | Risiko hukum | Nama "ITP-style", disclaimer, tidak ada logo/klaim | Review legal sebelum rilis publik |
| 12 | 140 soal ditulis AI | Kunci ambigu atau salah, kualitas pembahasan | Validasi struktural di test F4 | Review manusia sebelum dipakai siswa sungguhan |
| 13 | Sinkronisasi timer klien | Timer klien berbeda dengan server | `remaining_seconds` di setiap respons answer | — |
| 14 | `time.Local = time.UTC` global | Kode lain yang mengandalkan zona lokal | Satu baris di main, zona bisnis lewat `APP_TIMEZONE` | — |

---

## 9. Definition of Done

- [ ] F0–F9 selesai berurutan; setiap kriteria selesai fase terpenuhi dan verifikasinya dijalankan.
- [ ] `go build ./...`, `go vet ./...`, `go test -race ./...`, `go test -race -tags=integration -p 1 ./...` hijau dari `backend/`.
- [ ] `AutoMigrate` tidak ada lagi; `go run ./cmd/migrate up|down|status` dan `go run ./cmd/seed` (idempoten) berjalan; API menolak start bila ada migration tertunda.
- [ ] Setiap endpoint di §5.2 ada, memakai envelope JSend (kecuali 302 verifikasi dan stream file), dan teruji minimal satu jalur sukses dan satu jalur gagal.
- [ ] Semua aturan integritas ujian R1–R10 dan kasus §7.2 lulus.
- [ ] Skoring: konversi dari DB, total `round((L+S+R)×10/3)`, CEFR per section dan total, breakdown per Part dan tipe Reading, snapshot di sesi.
- [ ] Respons ujian tidak pernah memuat kunci, pembahasan, atau transcript.
- [ ] Paket seed `ITP-SIM-01`: 140 soal original lengkap dengan pembahasan, transcript, audio placeholder; test validasi pack hijau.
- [ ] Production gagal start tanpa `JWT_SECRET` ≥ 32 byte, `APP_URL` https, `SMTP_HOST`, dan `COOKIE_SECURE=true`.
- [ ] `docs/api/` lengkap (README + 8 domain + frontend-migration) dan cocok dengan respons nyata.
- [ ] Perubahan frontend hanya file di daftar F8; `tsc` dan lint bersih; mode demo dan non-demo berjalan.
- [ ] Tidak ada dependency baru selain goose; tidak ada commit kecuali diminta.

---

## Lampiran A: Data referensi TOEFL ITP Level 1

Blueprint (`internal/toefl/blueprint.go`):

| Section | Position | Durasi | Soal | Skala | Parts |
|---|---|---|---|---|---|
| listening, "Listening Comprehension" | 1 | 2100 dtk | 50 | 31–68 | A 30, B 8, C 12 |
| structure, "Structure and Written Expression" | 2 | 1500 dtk | 40 | 31–68 | structure 15, written_expression 25 |
| reading, "Reading Comprehension" | 3 | 3300 dtk | 50 | 31–67 | main_idea, detail, vocabulary, reference, inference |

`cefr_cut_scores` (seed):

| level | total_min | listening_min | structure_min | reading_min | source |
|---|---|---|---|---|---|
| C1 | 620 | 62 | 64 | 60 | `ETS TOEFL ITP scoring page; Level 1 score descriptors (2025)` |
| B2 | 543 | 55 | 53 | 55 | sama |
| B1 | 433 | 46 | 43 | 41 | sama |
| A2 | 343 | 38 | 32 | 33 | sama |

Di bawah A2 → `A1` (tipe `CefrLevel` frontend). Nilai lain dari studi 2011 (RM-11-33): total 627/543/460/337, L 64/54/47/38, S 64/53/43/32, R 63/56/48/31. Tidak dipakai (§8 #2).

Konversi perkiraan (`is_estimate = true`): `scaled = min + round(raw × (max − min) / n)`.
Listening: n=50, 31–68. Structure: n=40, 31–68. Reading: n=50, 31–67.

Sumber: ets.org/toefl/itp/test-content.html, ets.org/toefl/itp/scoring.html, *TOEFL ITP Level 1 score descriptors* (PDF ETS © 2025), ETS Research Memorandum RM-11-33.

## Lampiran B: Panduan konten seed (F4)

Aturan umum:
- **100% original.** Jangan menyalin, memparafrasekan dekat, atau "mengadaptasi" soal dari ETS, Longman/Phillips, Barron's, Cambridge, atau bank soal mana pun.
  Topik dan kalimat dikarang sendiri.
- Gaya akademik kampus Amerika generik (perkuliahan, perpustakaan, asrama, sains populer, sejarah sosial, ekonomi, biologi, geologi, linguistik,
  arsitektur). Hindari tokoh atau merek nyata, politik, agama, dan topik sensitif.
- Satu jawaban benar yang tidak ambigu; tiga distraktor masuk akal. Panjang opsi seragam; hindari "all of the above".
- `explanation` 1–3 kalimat bahasa Inggris sederhana: mengapa kunci benar, plus satu distraktor yang paling menjebak.
- Distribusi kunci A/B/C/D masing-masing 30–40 dari 140; maksimal 3 kunci sama berturut-turut.

Listening (`listening.json`):
- **Part A (30 stimulus, masing-masing 1 soal):** transcript dialog 2 giliran `W:`/`M:` (15–40 kata), lalu `NARRATOR:` + pertanyaan.
  Variasikan fungsi: makna tersirat, idiom/ekspresi umum, saran, kesimpulan, masalah, rencana. `prompt` = pertanyaan narator.
- **Part B (2 stimulus × 4 soal):** percakapan 180–260 kata antara dua mahasiswa/staf kampus.
  Soal: topik utama, dua detail, satu inferensi/rencana selanjutnya.
- **Part C (3 stimulus × 4 soal):** talk/kuliah 220–320 kata (pembicara tunggal). Soal: topik, detail, organisasi/tujuan, inferensi.
- Semua stimulus `kind: "audio"`; seeder memakai `audio/placeholder.wav` (A-36). `title` contoh: `"Short conversation 7"`, `"Conversation 2"`, `"Talk 1"`.

Structure (`structure.json`):
- **15 `structure`:** kalimat dengan `_____`; opsi berupa frasa pengisi.
  Sebaran poin tata bahasa: subjek/verba hilang, klausa relatif/reduksi, inversi, paralelisme, appositive, konjungsi subordinatif, perbandingan, bentuk kata.
- **25 `written_expression`:** kalimat dengan tepat empat segmen bermarkup `[A]…[/A]` sampai `[D]…[/D]`; tepat satu segmen salah = `answer_key`.
  `options` tidak ditulis. Sebaran: agreement subjek-verba, bentuk kata, tense, pronomina, artikel, preposisi, paralelisme, bentuk perbandingan,
  bentuk jamak, verbal (gerund/infinitive).
  Contoh format (bukan untuk dipakai): `The [A]migration[/A] of the birds [B]are[/B] [C]closely[/C] linked to [D]seasonal[/D] changes.` → kunci B.

Reading (`reading.json`):
- **5 passage, 300–450 kata, 4–5 paragraf**, masing-masing 10 soal dengan sebaran main_idea 1, detail 3, vocabulary 2, reference 2, inference 2.
- Rujukan lokasi memakai paragraf, bukan nomor baris: `"The word \"sparse\" in paragraph 2 is closest in meaning to"`,
  `"The word \"it\" in paragraph 3 refers to"`.
- Topik berbeda per passage (contoh: pembentukan gua kapur, komunikasi lebah, sejarah jalur kereta, ekonomi koperasi, perubahan bunyi bahasa).
