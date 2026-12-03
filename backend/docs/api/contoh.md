# Contoh permintaan dan respons

Direkam dari API yang berjalan pada basis data percobaan. Id, token, dan waktu akan berbeda; larik panjang dan teks
panjang dipotong dengan `…`. Penjelasan tiap operasi ada di [operasi.md](operasi.md).

### Registrasi (selalu berperan user; field role diabaikan)

```http
POST /api/auth/register
{"name": "Contoh", "email": "contoh-8c7530@l2-academy.test", "password": "password123", "password_confirmation": "password123", "role": "admin"}
```

`201`

```json
{"status": "success", "data": {"user": {"id": 11, "name": "Contoh", "username": null, "email": "contoh-8c7530@l2-academy.test", "email_verified_at": null, "phone_number": null, "phone_number_verified_at": null, "last_active_at": null, "role": "user", "avatar": null, "bio": null, "created_at": "2026-12-03T04:28:49.322097Z", "updated_at": "2026-12-03T04:28:49.322097Z"}, "access_token": "<jwt>", "expires_at": "2026-12-03T04:43:49Z", "redirect": "/dashboard"}}
```

### Login dari perangkat kedua

```http
POST /api/auth/login
{"email": "contoh-8c7530@l2-academy.test", "password": "password123"}
```

`200`

```json
{"status": "success", "data": {"user": {"id": 11, "name": "Contoh", "username": null, "email": "contoh-8c7530@l2-academy.test", "email_verified_at": null, "phone_number": null, "phone_number_verified_at": null, "last_active_at": "2026-12-03T04:28:49.935956Z", "role": "user", "avatar": null, "bio": null, "created_at": "2026-12-03T04:28:49.322097Z", "updated_at": "2026-12-03T04:28:49.937414Z"}, "access_token": "<jwt>", "expires_at": "2026-12-03T04:43:49Z", "redirect": "/dashboard"}}
```

### Perangkat pertama setelah itu

```http
GET /api/dashboard
```

`401`

```json
{"status": "fail", "data": {"message": "Please log in first.", "redirect": "/login"}}
```

### Tanpa hak akses

```http
GET /api/learn/101
```

`403`

```json
{"status": "fail", "data": {"message": "You do not have active access to learning materials.", "redirect": "/dashboard"}}
```

### Admin memberi hak rombel (12 bulan; latihan dan mock test saja)

```http
POST /api/admin/users/{user}/access-grants
{"kind": "private_class", "class_name": "Rombel A"}
```

`201`

```json
{"status": "success", "data": {"grant": {"class_name": "Rombel A", "ends_at": "2027-12-03T04:28:49Z", "features": ["practice", "mock_test"], "id": 4, "kind": "private_class", "plan": null, "starts_at": "2026-12-03T04:28:49Z"}}}
```

### Materi dengan hak rombel saja

```http
GET /api/learn/101
```

`403`

```json
{"status": "fail", "data": {"message": "You do not have active access to learning materials.", "redirect": "/dashboard"}}
```

### Pre-test: belum diikuti

```http
GET /api/pretest
```

`200`

```json
{"status": "success", "data": {"taken": false, "level": null, "test": {"id": 1, "skill": "pretest", "title": "Development placement test", "passage": null, "audio_url": null, "questions": [{"id": 1, "position": 1, "type": "mcq", "prompt": "She ___ to school every day.", "options": ["go", "… 3 lagi"]}, "… 3 lagi"]}}}
```

### Pre-test: kirim jawaban

```http
POST /api/pretest/attempts
{"attempt_id": "b7c7b7e4-eb93-462b-82bb-a7497ebff1b8", "set_id": 1, "answers": [{"question_id": 1, "selected": 3}, "… 3 lagi"]}
```

`201`

```json
{"status": "success", "data": {"score": 0, "total": 4, "level": "A1"}}
```

### Pre-test: tidak bisa diulang

```http
POST /api/pretest/attempts
{"attempt_id": "a62554fa-ac6b-4c2e-bb98-c6837b4538eb", "set_id": 1, "answers": []}
```

`409`

```json
{"status": "fail", "data": {"message": "You have already taken the placement test."}}
```

### Buka materi

```http
GET /api/learn/101
```

`200`

```json
{"status": "success", "data": {"id": 101, "title": "Greetings and introductions", "level": "A1", "skill": "listening", "minutes": 8, "position": 1, "total": 1, "intro": "Find the one point a speaker wants you to remember, and skip the details that on…", "audio": null, "sections": [{"heading": "What the main idea is", "body": ["The main idea is the one point the speaker wants you to leave with. Every exampl…", "In TOEFL ITP Listening, main idea questions often start with \"What is the talk m…"]}, "… 2 lagi"], "video": {"url": "/api/learn/101/video", "duration_seconds": 4, "watched_seconds": 0, "completed": false}, "quiz": {"unlocked": false, "answered": 0, "total": 3}, "done": false, "next_id": 201}}
```

### Kuis sebelum video selesai

```http
GET /api/learn/101/quiz
```

`403`

```json
{"status": "fail", "data": {"message": "Finish watching the video to unlock the quiz.", "redirect": "/learn/101"}}
```

### Lapor progres tonton

```http
POST /api/learn/101/progress
{"from": 0, "to": 4}
```

`200`

```json
{"status": "success", "data": {"url": "/api/learn/101/video", "duration_seconds": 4, "watched_seconds": 4, "completed": true}}
```

### Ambil soal kuis (tanpa kunci)

```http
GET /api/learn/101/quiz
```

`200`

```json
{"status": "success", "data": {"questions": [{"id": 1, "prompt": "What is the main idea of a talk usually tied to?", "options": ["The first example the speaker gives", "… 3 lagi"], "result": null}, "… 2 lagi"]}}
```

### Jawab satu soal

```http
POST /api/learn/101/quiz/{question}
{"selected": 0}
```

`200`

```json
{"status": "success", "data": {"selected": 0, "correct": false, "explanation": "The main idea is the point everything else supports, so the speaker comes back to it.", "answered": 1, "total": 3, "completed": false}}
```

### Materi berikutnya saat baru dua soal terjawab

User contoh ditempatkan di A1 oleh pre-test. User dengan level lebih tinggi bisa membuka materi di bawah levelnya.

```http
GET /api/learn/201
```

`403`

```json
{"status": "fail", "data": {"message": "Finish the material before this one to unlock it.", "redirect": "/learn?level=A2"}}
```

### Materi berikutnya setelah tiga soal

```http
GET /api/learn/201
```

`200`

```json
{"status": "success", "data": {"id": 201, "title": "Directions in a city", "level": "A2", "video": {"url": "/api/learn/201/video", "duration_seconds": 4, "watched_seconds": 0, "completed": false}, "quiz": {"unlocked": false, "answered": 0, "total": 3}}}
```

### Admin: buat draf latihan

```http
POST /api/admin/practice-sets
{"skill": "structure", "title": "Verb forms"}
```

`201`

```json
{"status": "success", "data": {"questions": [], "set": {"active": false, "audio_url": null, "id": 2, "level_rules": [], "passage": null, "published_at": null, "skill": "structure", "title": "Verb forms", "transcript": null}}}
```

### Admin: isi soal

```http
PUT /api/admin/practice-sets/{set}/questions
{"questions": [{"type": "mcq", "prompt": "She ___ daily.", "options": ["go", "goes"], "correct_index": 1, "explanation": "Third person singular."}, {"type": "fill_blank", "prompt": "I have ___ here since May.", "accepted": ["been"], "explanation": "Present perfect."}]}
```

`200`

```json
{"status": "success", "data": {"questions": [{"accepted": [], "correct_index": 1, "explanation": "Third person singular.", "id": 5, "options": ["go", "goes"], "position": 1, "prompt": "She ___ daily.", "type": "mcq"}, {"accepted": ["been"], "correct_index": null, "explanation": "Present perfect.", "id": 6, "options": [], "position": 2, "prompt": "I have ___ here since May.", "type": "fill_blank"}], "set": {"active": false, "audio_url": null, "id": 2, "level_rules": [], "passage": null, "published_at": null, "skill": "structure", "title": "Verb forms", "transcript": null}}}
```

### Admin: publikasikan

```http
PUT /api/admin/practice-sets/{set}
{"skill": "structure", "title": "Verb forms", "active": true}
```

`200`

```json
{"status": "success", "data": {"questions": [{"accepted": [], "correct_index": 1, "explanation": "Third person singular.", "id": 5, "options": ["go", "goes"], "position": 1, "prompt": "She ___ daily.", "type": "mcq"}, {"accepted": ["been"], "correct_index": null, "explanation": "Present perfect.", "id": 6, "options": [], "position": 2, "prompt": "I have ___ here since May.", "type": "fill_blank"}], "set": {"active": true, "audio_url": null, "id": 2, "level_rules": [], "passage": null, "published_at": "2026-12-03T04:28:50Z", "skill": "structure", "title": "Verb forms", "transcript": null}}}
```

### Admin: mengubah isi yang sudah terbit

```http
PUT /api/admin/practice-sets/{set}
{"skill": "structure", "title": "X", "active": true}
```

`409`

```json
{"status": "fail", "data": {"message": "This set has been published, so its content is fixed. Duplicate it to make changes."}}
```

### Kerjakan latihan (tanpa kunci)

```http
GET /api/practice/{set}
```

`200`

```json
{"status": "success", "data": {"set": {"id": 2, "skill": "structure", "title": "Verb forms", "passage": null, "audio_url": null, "questions": [{"id": 5, "position": 1, "type": "mcq", "prompt": "She ___ daily.", "options": ["go", "goes"]}, {"id": 6, "position": 2, "type": "fill_blank", "prompt": "I have ___ here since May.", "options": []}]}}}
```

### Kirim jawaban final

```http
POST /api/practice/{set}/attempts
{"attempt_id": "6886d322-5112-4f9d-a1df-268aac91cfb4", "answers": [{"question_id": 5, "selected": 1}, {"question_id": 6, "text": "Been"}]}
```

`201`

```json
{"status": "success", "data": {"result": {"id": 5, "attempt_id": "6886d322-5112-4f9d-a1df-268aac91cfb4", "set_id": 2, "skill": "structure", "title": "Verb forms", "score": 2, "total": 2, "level": null, "submitted_at": "2026-12-03T04:28:50Z", "passage": null, "transcript": null, "items": [{"id": 5, "position": 1, "type": "mcq", "prompt": "She ___ daily.", "options": ["go", "goes"], "selected": 1, "text": null, "correct": true, "correct_index": 1, "accepted": [], "explanation": "Third person singular."}, {"id": 6, "position": 2, "type": "fill_blank", "prompt": "I have ___ here since May.", "options": [], "selected": null, "text": "Been", "correct": true, "correct_index": null, "accepted": ["been"], "explanation": "Present perfect."}]}}}
```

### Kirim ulang attempt_id yang sama

```http
POST /api/practice/{set}/attempts
{"attempt_id": "6886d322-5112-4f9d-a1df-268aac91cfb4", "answers": [{"question_id": 5, "selected": 1}, {"question_id": 6, "text": "Been"}]}
```

`200`

```json
{"status": "success", "data": {"result": {"id": 5, "attempt_id": "6886d322-5112-4f9d-a1df-268aac91cfb4", "set_id": 2, "skill": "structure", "title": "Verb forms", "score": 2, "total": 2, "level": null, "submitted_at": "2026-12-03T04:28:50Z", "passage": null, "transcript": null, "items": [{"id": 5, "position": 1, "type": "mcq", "prompt": "She ___ daily.", "options": ["go", "goes"], "selected": 1, "text": null, "correct": true, "correct_index": 1, "accepted": [], "explanation": "Third person singular."}, {"id": 6, "position": 2, "type": "fill_blank", "prompt": "I have ___ here since May.", "options": [], "selected": null, "text": "Been", "correct": true, "correct_index": null, "accepted": ["been"], "explanation": "Present perfect."}]}}}
```

### Hasil milik user lain

```http
GET /api/practice-attempts/{id}
```

`404`

```json
{"status": "fail", "data": {"message": "Attempt not found."}}
```

### User biasa memanggil endpoint admin

```http
GET /api/admin/summary
```

`403`

```json
{"status": "fail", "data": {"message": "You do not have access to this page.", "redirect": "/dashboard"}}
```

### PDF latihan

```http
GET /api/practice/{set}/export
```

`200`

```json
application/pdf
```

### Mulai mock test

```http
POST /api/tryouts/ITP-SIM-01/start
```

`201`

```json
{"status": "success", "data": {"redirect": "/tryout/exam/cba20eea-844e-4375-ba1a-dd08620b3bf0", "token": "cba20eea-844e-4375-ba1a-dd08620b3bf0"}}
```

### Status mock test

```http
GET /api/tryout_toefl_itp/{token}
```

`200`

```json
{"status": "success", "data": {"session": {"token": "cba20eea-844e-4375-ba1a-dd08620b3bf0", "status": "in_progress", "current_section": 1, "total_sections": 3, "current_question_index": 0, "strikes": 0, "max_strikes": 2}, "active_section": {"id": 1, "kind": "listening", "title": "Listening Comprehension", "position": 1, "duration_minutes": 35, "allocated_seconds": 2100, "remaining_seconds": 2100, "deadline_at": "2026-12-03T05:03:50Z"}, "next_section": {"id": 2, "kind": "structure", "title": "Structure and Written Expression", "position": 2, "duration_minutes": 25, "question_count": 40}}}
```

### Simpan jawaban bagian aktif

```http
POST /api/tryout_toefl_itp/{token}/answer
{"question_id": 1, "answer": "A"}
```

`200`

```json
{"status": "success", "data": {"remaining_seconds": 2100, "saved": true}}
```

### Ekspor saat masih berjalan

```http
GET /api/tryout_toefl_itp/{token}/export?mode=questions_explanations
```

`409`

```json
{"status": "fail", "data": {"message": "Finish the test to see your result.", "redirect": "/tryout/exam/cba20eea-844e-4375-ba1a-dd08620b3bf0"}}
```

### Jawaban setelah waktu bagian habis

```http
POST /api/tryout_toefl_itp/{token}/answer
{"question_id": 2, "answer": "B"}
```

`409`

```json
{"status": "fail", "data": {"message": "The time for that section is over.", "redirect": "/tryout/exam/cba20eea-844e-4375-ba1a-dd08620b3bf0"}}
```

### Admin: sinyal percobaan

```http
GET /api/admin/tryouts/{tryout}/participants/{token}/events
```

`200`

```json
{"status": "success", "data": {"events": [{"created_at": "2026-12-03T04:28:50Z", "is_strike": false, "meta": {"question_ids": [2]}, "section": 1, "stimulus_id": null, "type": "answer_after_deadline"}]}}
```

### Selesaikan tes

```http
POST /api/tryout_toefl_itp/{token}/finish
```

`200`

```json
{"status": "success", "data": {"total_score": 310, "redirect": "/tryout/result/cba20eea-844e-4375-ba1a-dd08620b3bf0"}}
```

### Hasil: sudah berakhir tetapi tidak memenuhi syarat ekspor

```http
GET /api/results/{token}
```

`200`

```json
{"status": "success", "data": {"session": {"token": "cba20eea-844e-4375-ba1a-dd08620b3bf0", "status": "completed", "finish_reason": "submitted", "started_at": "2026-12-03T04:28:50Z", "completed_at": "2026-12-03T04:28:51Z", "total_time_seconds": 0}, "export_eligible": false, "section_outcomes": [{"section_id": 1, "kind": "listening", "outcome": "time_up", "ended_at": "2026-12-03T04:28:48.738987Z"}, {"section_id": 2, "kind": "structure", "outcome": "submitted", "ended_at": "2026-12-03T04:28:51.097907Z"}]}}
```

### Ekspor percobaan parsial

```http
GET /api/tryout_toefl_itp/{token}/export?mode=all_with_user_answers
```

`409`

```json
{"status": "fail", "data": {"message": "This attempt cannot be exported: every section must be submitted with every ques…"}}
```

### Admin: ubah urutan bagian (berlaku untuk percobaan baru)

```http
PUT /api/admin/tryouts/{tryout}/section-order
{"order": ["listening", "… 2 lagi"]}
```

`200`

```json
{"status": "success", "data": {"order": ["listening", "… 2 lagi"]}}
```

### Admin: duplikasi paket untuk pembaruan isi

```http
POST /api/admin/tryouts/{tryout}/duplicate
{"code": "ITP-54941"}
```

`201`

```json
{"status": "success", "data": {"tryout": {"code": "ITP-54941", "id": 2, "title": "L2 ITP-Style Practice Test 1"}}}
```

### Ekspor percobaan lengkap

```http
GET /api/tryout_toefl_itp/{token}/export?mode=all_with_user_answers
```

`200`

```json
application/pdf
```

### Ringkasan pribadi

```http
GET /api/dashboard
```

`200`

```json
{"status": "success", "data": {"level": "A1", "pretest_taken": true, "progress": {"materials_done": 1, "materials_total": 20, "practices_done": 1, "practices_total": 1, "mock_tests_done": 2}, "streak": {"current": 1, "longest": 1, "activity": [0, "… 139 lagi"], "active_dates": ["2026-12-03"]}, "access": {"kind": "subscription", "plan": "Pro", "ends_at": "2030-01-01T00:00:00Z", "coverage": {"materials": "2030-01-01T00:00:00Z", "mock_test": "2030-01-01T00:00:00Z", "practice": "2030-01-01T00:00:00Z"}, "days_left": 1125, "remaining": {"months": 36, "days": 29}, "materials_remaining": 19, "practices_remaining": 0}, "last_activity": {"kind": "material", "id": 201, "title": "Directions in a city", "skill": "listening", "level": "A2", "opened_at": "2026-12-03T04:28:50Z"}, "featured_posts": [{"id": 1, "slug": "listening-habits", "title": "Five habits that lift your listening score", "excerpt": "Short daily drills beat long weekend sessions.", "category": "Listening", "image": "/images/landing/1.jpg", "alt": "A student working on a laptop"}, {"id": 2, "slug": "toefl-structure", "title": "How the TOEFL ITP structure section works", "excerpt": "What each question type is really testing.", "category": "TOEFL ITP", "image": "/images/landing/5.jpg", "alt": "A laptop on a wooden desk"}], "admin": null}}
```

### Artikel berdasarkan slug

```http
GET /api/posts/listening-habits
```

`200`

```json
{"status": "success", "data": {"post": {"alt": "A student working on a laptop", "body": "Development article body.", "category": "Listening", "excerpt": "Short daily drills beat long weekend sessions.", "id": 1, "image": "/images/landing/1.jpg", "published_at": "2026-12-02T04:26:01Z", "slug": "listening-habits", "title": "Five habits that lift your listening score"}}}
```

### Admin: ringkasan agregat

```http
GET /api/admin/summary
```

`200`

```json
{"status": "success", "data": {"participants": 4, "subscribers": 3, "materials_completed": 12, "practices_completed": 1, "mock_tests_completed": 3, "active_learners": 3, "levels": {"A1": 1, "A2": 0, "B1": 2, "B2": 0, "C1": 0, "untested": 1}}}
```

### Admin: progres per peserta

```http
GET /api/admin/users/{user}/progress
```

`200`

```json
{"status": "success", "data": {"user": {"email": "contoh-8c7530@l2-academy.test", "id": 11, "name": "Contoh"}, "practice_attempts": [{"id": 5, "level": null, "score": 2, "set_id": 2, "skill": "structure", "submitted_at": "2026-12-03T04:28:50Z", "title": "Verb forms", "total": 2}, {"id": 4, "level": "A1", "score": 0, "set_id": 1, "skill": "pretest", "submitted_at": "2026-12-03T04:28:49Z", "title": "Development placement test", "total": 4}], "mock_tests": [{"cefr_level": "A2", "code": "ITP-SIM-01", "completed_at": "2026-12-03T04:28:51Z", "finish_reason": "submitted", "title": "L2 ITP-Style Practice Test 1", "token": "b044e7c0-ea05-4d24-b9a7-28fefc434359", "total_score": 403}, {"cefr_level": "A1", "code": "ITP-SIM-01", "completed_at": "2026-12-03T04:28:51Z", "finish_reason": "submitted", "title": "L2 ITP-Style Practice Test 1", "token": "cba20eea-844e-4375-ba1a-dd08620b3bf0", "total_score": 310}]}}
```

### Logout

```http
POST /api/auth/logout
```

`200`

```json
{"status": "success", "data": {"redirect": "/"}}
```

### Setelah logout

```http
GET /api/dashboard
```

`401`

```json
{"status": "fail", "data": {"message": "Please log in first.", "redirect": "/login"}}
```

### Admin: buat draf materi

```http
POST /api/admin/materials
{"skill": "reading", "level": "C1", "position": 942, "title": "Reading for tone", "intro": "Notice the writer's stance."}
```

`201`

```json
{"status": "success", "data": {"material": {"id": 505, "intro": "Notice the writer's stance.", "level": "C1", "minutes": 1, "position": 942, "published": false, "skill": "reading", "title": "Reading for tone", "video_duration_seconds": null, "video_url": null}}}
```

### Admin: publikasi materi yang belum lengkap

```http
PUT /api/admin/materials/{lesson}
{"skill": "reading", "level": "C1", "position": 942, "title": "Reading for tone", "intro": "Notice the writer's stance.", "published": true}
```

`422`

```json
{"status": "fail", "data": {"published": "Upload the video before publishing."}}
```

### Admin: unggah video (MP4/WebM, maks. 200 MiB)

```http
POST /api/admin/materials/{lesson}/video?duration_seconds=120
Content-Type: multipart/form-data
(field "video": berkas video/mp4)
```

`200`

```json
{"status": "success", "data": {"material": {"id": 505, "intro": "Notice the writer's stance.", "level": "C1", "minutes": 2, "position": 942, "published": false, "skill": "reading", "title": "Reading for tone", "video_duration_seconds": 120, "video_url": "/api/admin/materials/505/video"}}}
```

### Admin: isi tiga soal kuis beserta kunci dan pembahasan

```http
PUT /api/admin/materials/{lesson}/quiz
{"questions": [{"prompt": "Which word signals doubt?", "options": ["perhaps", "clearly"], "correct_index": 0, "explanation": "'Perhaps' hedges the claim."}, "… 2 lagi"]}
```

`200`

```json
{"status": "success", "data": {"questions": [{"correct_index": 0, "explanation": "'Perhaps' hedges the claim.", "id": 226, "options": ["perhaps", "clearly"], "prompt": "Which word signals doubt?"}, "… 2 lagi"]}}
```

### Admin: publikasikan materi

```http
PUT /api/admin/materials/{lesson}
{"skill": "reading", "level": "C1", "position": 942, "title": "Reading for tone", "intro": "Notice the writer's stance.", "published": true}
```

`200`

```json
{"status": "success", "data": {"material": {"id": 505, "intro": "Notice the writer's stance.", "level": "C1", "minutes": 2, "position": 942, "published": true, "skill": "reading", "title": "Reading for tone", "video_duration_seconds": 120, "video_url": "/api/admin/materials/505/video"}}}
```

### Admin: kembalikan ke draf

```http
PUT /api/admin/materials/{lesson}
{"skill": "reading", "level": "C1", "position": 942, "title": "Reading for tone", "intro": "Notice the writer's stance.", "published": false}
```

`200`

```json
{"status": "success", "data": {"material": {"id": 505, "intro": "Notice the writer's stance.", "level": "C1", "minutes": 2, "position": 942, "published": false, "skill": "reading", "title": "Reading for tone", "video_duration_seconds": 120, "video_url": "/api/admin/materials/505/video"}}}
```
