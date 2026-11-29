# Ksatria UTBK: Platform Architecture & AI Implementation Guidelines

## 1. Executive Summary & Platform Identity

**Platform Name:** Ksatria UTBK  
**Domain Focus:** Pure UTBK-SNBT (Seleksi Nasional Berdasarkan Tes) Try Out & Exam Simulation Platform.  
**Target Audience:** Indonesian high school students (SMA/MA/SMK) and gap year students preparing for state university entrance exams (PTN), along with academic administrators managing exam content.  
**Core Objective:** Provide an authentic, high-stakes exam simulation mirroring the official Balai Pengelolaan Pengujian Pendidikan (BP3) / SNPMB standards—incorporating strict subtest time allocations, multi-format question types, cognitive pacing, Item Response Theory (IRT) 200–1000 scaling, deep diagnostic analytics, and a comprehensive administrative suite for managing tryouts, subtests, questions, answer keys, and explanations.

---

## 2. Role-Based Access Control (RBAC) & User Roles

The platform defines two distinct roles within the `users` table:

| Role | Default | Description & Capabilities |
| :--- | :---: | :--- |
| **`user`** (Student / Peserta) | **YES (Default)** | Enrolls in Try Outs, selects subtest execution mode (sequential/random), takes timed exams under anti-cheat protection, views personal IRT score reports, reads answer explanations, and tracks performance history. Cannot access `/admin/*` routes. |
| **`admin`** (Administrator / Tutor) | No | Full administrative governance over the platform. Manages Try Out packages, configures subtests, authors questions with rich stimulus and LaTeX equations, sets answer keys and detailed explanations (*pembahasan*), monitors participant submissions, and accesses the administrative dashboard. |

### 2.1 Middleware & Authorization
- **`EnsureUserIsAdmin` (`role:admin`)**: Protects all `/admin/*` routes. Non-admin users attempting to access these routes receive an HTTP `403 Forbidden` response.
- **Shared Inertia Props**: `auth.user.role` is shared with the React client on every request, allowing UI components (sidebar, navigation, dashboard widgets) to render conditionally based on role.

---

## 3. Standard UTBK-SNBT Subtest Structure & Specifications

The UTBK-SNBT exam consists of **2 primary testing categories** comprising **7 distinct subtests**, with a total of **160 questions** and an overall duration of **195 minutes (3 hours 15 minutes)**.

```mermaid
graph TD
    A[UTBK-SNBT Exam: 160 Questions / 195 Minutes] --> B[I. Tes Potensi Skolastik - TPS<br>90 Questions / 90 Minutes]
    A --> C[II. Tes Literasi<br>70 Questions / 105 Minutes]
    
    B --> B1[1. Penalaran Umum - PU<br>30 Qs / 30 Mins]
    B --> B2[2. Pengetahuan & Pemahaman Umum - PPU<br>20 Qs / 15 Mins]
    B --> B3[3. Pemahaman Bacaan & Menulis - PBM<br>20 Qs / 25 Mins]
    B --> B4[4. Pengetahuan Kuantitatif - PK<br>20 Qs / 20 Mins]
    
    B1 --> B1a[Induktif: 10 Qs / 10 Mins]
    B1 --> B1b[Deduktif: 10 Qs / 10 Mins]
    B1 --> B1c[Kuantitatif: 10 Qs / 10 Mins]
    
    C --> C1[5. Literasi dalam Bahasa Indonesia<br>30 Qs / 45 Mins]
    C --> C2[6. Literasi dalam Bahasa Inggris<br>20 Qs / 30 Mins]
    C --> C3[7. Penalaran Matematika<br>20 Qs / 42.5 Mins]
```

### 3.1 Category I: Tes Potensi Skolastik (TPS)
Measures general cognitive abilities, logical reasoning, abstract problem-solving, and foundational mathematical comprehension.

| Subtest | Key Competencies & Focus Areas | Questions | Time Limit | Avg. Time / Question |
| :--- | :---: | :---: | :---: | :---: |
| **1. Penalaran Umum (PU)** | Logical deduction, pattern recognition, data interpretation, and quantitative reasoning (Inductive, Deductive, Quantitative). | 30 | 30 mins | 60 sec |
| **2. Pengetahuan & Pemahaman Umum (PPU)** | Vocabulary in context, contextual semantics, idiom comprehension, antonym/synonym nuances, paragraph gist. | 20 | 15 mins | 45 sec |
| **3. Pemahaman Bacaan & Menulis (PBM)** | Sentence structure, effective sentences (*kalimat efektif*), punctuation, spelling (EBI/PUEBI), coherence and cohesion. | 20 | 25 mins | 75 sec |
| **4. Pengetahuan Kuantitatif (PK)** | Core arithmetic, algebra, functions, geometry, probability, logic of statements, and mathematical relationships. | 20 | 20 mins | 60 sec |
| **TPS Total** | — | **90** | **90 mins** | — |

### 3.2 Category II: Tes Literasi & Penalaran Matematika
Measures deep reading comprehension, text critical evaluation, syntheses of arguments across disciplines, and applied mathematical modeling.

| Subtest | Key Competencies & Focus Areas | Questions | Time Limit | Avg. Time / Question |
| :--- | :---: | :---: | :---: | :---: |
| **5. Literasi Bahasa Indonesia** | Analytical reading of scientific, social, and literary passages; identifying author tone, bias, inferences, and cross-text synthesis. | 30 | 45 mins | 90 sec |
| **6. Literasi Bahasa Inggris** | Discourse analysis, complex reading passages, tone detection, main ideas, author stance, inference, vocabulary in context. | 20 | 30 mins | 90 sec |
| **7. Penalaran Matematika** | Real-world word problems, modeling scenarios, multi-step problem solving, rate of change, statistics, and optimization. | 20 | 42.5 mins | ~127 sec |
| **Literasi Total** | — | **70** | **105 mins** | — |
| **Grand Total (UTBK)** | — | **160** | **195 mins** | — |

---

## 4. Supported Question & Item Types

The platform supports three official SNPMB question formats:
1. **Multiple Choice (Pilihan Ganda Biasa):** 5 choices (A, B, C, D, E) with a single correct option.
2. **Complex Multiple Choice (Pilihan Ganda Kompleks):** True/False matrix or statement verification (Pernyataan Benar/Salah), assessing multifaceted concepts.
3. **Short Answer / Numeric Field (Isian Singkat):** Direct numeric or short textual entry with strict trimming and format normalization (especially for Pengetahuan Kuantitatif & Penalaran Matematika).

---

## 5. Exam Flow & Session State Machine

```mermaid
stateDiagram-v2
    [*] --> Dashboard: View Try Out List
    Dashboard --> TryoutDetail: Click "Mulai Try Out"
    TryoutDetail --> PreExamConfig: Select Subtest Order (Sequential vs Random)
    PreExamConfig --> SubtestSession: Start Try Out Session
    
    state SubtestSession {
        [*] --> ActiveQuestion: Load Subtest 1
        ActiveQuestion --> AutoSave: Select Answer / Type Text
        AutoSave --> ActiveQuestion: Background Sync
        ActiveQuestion --> QuestionNav: Jump Question within current subtest
        QuestionNav --> ActiveQuestion
        ActiveQuestion --> SubtestTimerCheck: Tick countdown
        SubtestTimerCheck --> SubtestCompleted: Timer reaches 0 OR User clicks Finish Subtest
    }
    
    SubtestCompleted --> InterSubtestPause: Trigger 10-Second Countdown Break
    
    state InterSubtestPause {
        [*] --> BreakCountdown: Display 10s Timer & Next Subtest Preview
        BreakCountdown --> NextSubtestLaunch: Auto-trigger at 0s OR Click Skip
    }
    
    NextSubtestLaunch --> SubtestSession: If more subtests remain
    NextSubtestLaunch --> IRTProcessing: If all 7 subtests completed
    
    IRTProcessing --> ResultPage: Calculate IRT 200-1000 Scores
    ResultPage --> EvaluationPage: Review Detailed Explanations
    ResultPage --> TryoutHistory: View Past Attempts
```

### 5.1 Pre-Exam Configuration (Urutan Subtes)
Before commencing an exam attempt, the student selects their preferred execution mode:
1. **Standard Sequential Order (Urutan Standar BP3):**  
   `PU` $\rightarrow$ `PPU` $\rightarrow$ `PBM` $\rightarrow$ `PK` $\rightarrow$ `Literasi Indonesia` $\rightarrow$ `Literasi Inggris` $\rightarrow$ `Penalaran Matematika`.
2. **Randomized Order (Urutan Diacak):**  
   The sequence of the 7 subtests is shuffled per attempt to test cognitive flexibility, while questions inside each subtest remain structured.

### 5.2 Subtest Isolation & Locking Rules
* **Strict Blockage:** Students can only view and answer questions belonging to the currently active subtest.
* **No Backward Traversing Across Subtests:** Once a subtest's timer expires or the student submits that subtest, it is permanently locked. Students cannot return to previous subtests.
* **Auto-Advancement:** When the subtest countdown hits `00:00`, the active subtest auto-submits immediately.

### 5.3 Inter-Subtest 10-Second Transition Pause
* Upon completing any subtest (except the final 7th subtest), the system halts the test clock and presents a full-screen transition overlay:
  - 10-second visual radial countdown.
  - Brief encouraging message & reminder to take a deep breath.
  - Preview card for the upcoming subtest (Subtest name, question count, allocated duration).
  - Optional "Mulai Sekarang" (Skip countdown) button for students who want to proceed immediately.
  - Automatically transitions to the next subtest when the 10-second timer reaches zero.

---

## 6. Exam UI/UX Layout Specifications (30% / 70% Split)

The student exam interface follows a clean, distraction-free 2-column layout adhering strictly to Ksatria UTBK theme standards (`#2563EB` primary blue, clean white cards, subtle borders, high contrast slate typography).

```
+-------------------------------------------------------------------------------------------------------+
|  TOP HEADER BAR: [Ksatria UTBK Logo] [Exam Title]                 [Global / Subtest Timer] [Selesai]  |
+-----------------------------------------+-------------------------------------------------------------+
|  LEFT PANEL (30% WIDTH)                 |  RIGHT PANEL (70% WIDTH)                                    |
|                                         |                                                             |
|  +-----------------------------------+  |  +-------------------------------------------------------+  |
|  | [User Avatar]  Student Name       |  |  | Subtest: Penalaran Umum | Soal No. 12 / 30 [Ragu-ragu]  |  |
|  | NISN / School: SMAN 1 Jakarta     |  |  +-------------------------------------------------------+  |
|  | Active Subtest: TPS - PU          |  |  | Stimulus / Passage / Math Equation:                   |  |
|  +-----------------------------------+  |  | Berdasarkan teks di atas, simpulan yang paling...     |  |
|                                         |  |                                                       |  |
|  +-----------------------------------+  |  | [A] Pilihan Jawaban A                                 |  |
|  | DAFTAR NOMOR SOAL                 |  |  | [B] Pilihan Jawaban B (Selected - Blue border & bg)  |  |
|  | Terjawab: 14 / 30 | Ragu-ragu: 2  |  |  | [C] Pilihan Jawaban C                                 |  |
|  |                                   |  |  | [D] Pilihan Jawaban D                                 |  |
|  | [ 1 ][ 2 ][ 3 ][ 4 ][ 5 ]         |  |  | [E] Pilihan Jawaban E                                 |  |
|  | [ 6 ][ 7 ][ 8 ][ 9 ][10 ]         |  +-------------------------------------------------------+  |
|  | ...                               |  | BOTTOM CONTROLS:                                         |  |
|  | Color Legend:                     |  | [< Sebelumnya]       [Flag Ragu-ragu]      [Selanjutnya >] |  |
|  | [■] Terjawab  [■] Ragu  [■] Belum |  |                                                          |  |
|  +-----------------------------------+  +----------------------------------------------------------+  |
+-------------------------------------------------------------------------------------------------------+
```

### 6.1 Left Column (30% Width)
1. **Student Profile Card:**
   - User profile photo / avatar thumbnail.
   - Student Full Name & Email / Target University.
   - Active subtest indicator and progress bar (`X of Y answered`).
2. **Question Grid Navigator Card:**
   - 5-column numbered button matrix for the active subtest.
   - Status color-coding:
     - **Answered:** `#2563EB` (Solid Blue) with white text.
     - **Flagged (Ragu-ragu):** `#F59E0B` (Amber) with white text.
     - **Unanswered:** `#FFFFFF` (White) with `#E2E8F0` border and slate text.
     - **Active Question:** Ring outline (`ring-2 ring-blue-500 ring-offset-2`).
   - Legend indicator showing counts of Answered, Flagged, and Unanswered.

### 6.2 Right Column (70% Width)
1. **Question Card Header:**
   - Subtest category badge & question index (`Soal 12 dari 30`).
   - Question format badge (`Pilihan Ganda` / `Isian Singkat`).
   - Subtest Countdown Timer (high visibility countdown clock).
   - "Ragu-ragu" (Flag) checkbox toggle.
2. **Question Body:**
   - Multi-paragraph reading stimulus, tables, images, or LaTeX math equations.
   - High-contrast, legible typography (`text-slate-800`, line height `1.65`).
3. **Interactive Answer Choices:**
   - Large clickable option cards (A through E).
   - Instant visual feedback on selection without page reload (optimistic update + background sync).
   - Short answer inputs with clear placeholders and auto-format handlers.
4. **Bottom Navigation Controls:**
   - `[Sebelumnya]` button (disabled on question 1).
   - `[Ragu-ragu]` toggle button.
   - `[Selanjutnya]` button (or `[Selesaikan Subtes]` on the last question of the subtest).

---

## 7. Item Response Theory (IRT) Scoring Engine

UTBK does not use simple classical test theory (raw correct $\times$ weight). Instead, it implements a 3-stage **Item Response Theory (IRT)** model standardized to a **200 – 1000 scale**.

```mermaid
graph LR
    S1[Stage 1: Raw Binary Scoring<br>Correct = 1, Wrong = 0, Blank = 0] --> S2[Stage 2: Item Parameter Estimation<br>Difficulty P = Correct / Total Attempts]
    S2 --> S3[Stage 3: Ability Estimation & IRT Scaling<br>Standardized Scale: 200 - 1000]
    S3 --> S4[Final Subtest Scores & Combined Total Average]
```

### 7.1 Stage 1: Raw Binary Scoring
Every question response $u_{ij}$ of student $j$ on question $i$ is graded binary:
$$u_{ij} = \begin{cases} 1 & \text{if answer is correct} \\ 0 & \text{if answer is incorrect or unanswered} \end{cases}$$
> **Rule:** There is no penalty (no minus scores) for incorrect or unanswered questions.

### 7.2 Stage 2: Item Difficulty & Characteristic Analysis
The empirical difficulty parameter $b_i$ for each question $i$ is calculated from the proportion of correct responses across all examinees:
$$p_i = \frac{\sum_{k=1}^{N} u_{ik}}{N}$$
Where $p_i$ is the facility index (correct answer proportion), and $N$ is total examinees.
- **Easy items ($p_i \ge 0.70$):** High success rate $\rightarrow$ smaller weight/discrimination coefficient.
- **Medium items ($0.30 \le p_i < 0.70$):** Average weight.
- **Hard items ($p_i < 0.30$):** Low success rate $\rightarrow$ high weight/discrimination coefficient.

The item weight $w_i$ is inversely proportional to $p_i$:
$$w_i = 1 + \ln\left(\frac{1 - p_i + \epsilon}{p_i + \epsilon}\right)$$
*(with $\epsilon = 0.01$ for numerical stability).*

### 7.3 Stage 3: Student Ability Scoring & 200–1000 Scale Normalization
1. **Weighted Ability Score ($S_j$):**
   $$S_j = \sum_{i=1}^{M} u_{ij} \cdot w_i$$
2. **Z-Score Normalization:**
   $$Z_j = \frac{S_j - \mu_S}{\sigma_S}$$
   *(where $\mu_S$ and $\sigma_S$ represent the cohort mean and standard deviation for the subtest).*
3. **Scaled UTBK Score (Bounded 200 to 1000):**
   $$\text{Score}_{\text{UTBK}} = \text{clamp}\Big(500 + (Z_j \times 100), \, 200, \, 1000\Big)$$
4. **Divergence Property:** Two students with the exact same raw correct count (e.g., 14/20) will achieve different final IRT scores if Student A solved more difficult questions than Student B.

---

## 8. Results, Analytics & Visualization Specifications

The Try Out Result page (`/tryout/{code}/{session}/result`) provides deep student-centric diagnostics:

1. **Overall Performance Hero:**
   - **Combined Overall Average Score:** Calculated as the arithmetic mean of all 7 subtests:
     $$\text{Total Average} = \frac{\sum_{k=1}^{7} \text{Score}_k}{7}$$
   - National percentile rank estimate (e.g., *"Top 8% Nasional"*).
   - Overall accuracy rate (`Total Benar / 160`).
2. **Circular Visual Data Chart (Per Subtest):**
   - Each subtest card features an interactive circular/donut/radial progress chart:
     - Visual stroke indicating score achieved relative to 1000 max.
     - Center value displaying the subtest IRT score (e.g., `685`).
     - Subtest status indicator (e.g., `Sangat Baik` for $\ge 700$, `Baik` for $600-699$, `Cukup` for $500-599$, `Perlu Latihan` for $< 500$).
3. **Subtest Comparison Table:**
   - Columns: Subtest Name, Jumlah Soal, Benar, Salah, Kosong, Waktu Rata-rata/Soal, Skor IRT.
4. **Target PTN & Major Chance Prediction:**
   - Comparison of the student's combined score against target state universities & faculties (e.g., UI Kedokteran: 740, ITB STEI: 725, UGM Hukum: 670).
   - Status badge: `Peluang Tinggi` ($\Delta \ge +30$), `Kompetitif` ($-20 \le \Delta < +30$), `Perlu Ditingkatkan` ($\Delta < -20$).
5. **Detailed Review & Evaluation Mode (`/tryout/{code}/{session}/evaluation`):**
   - Question-by-question review with color-coded correct/incorrect state.
   - Thorough explanation text (`explain`) explaining why the correct choice is right and analyzing distractors.
   - Cohort answer distribution (showing percentage of students who selected A, B, C, D, or E).

---

## 9. Admin Management Architecture (CRUD Try Out & Subtests)

The administrative suite gives administrators full power over the examination catalog without needing direct database queries or raw SQL tinkering.

```mermaid
graph TD
    A[Admin Portal /admin] --> B[Try Out Management CRUD<br>/admin/tryouts]
    A --> C[Participant Analytics<br>/admin/analytics]
    
    B --> B1[Manage 7 Subtests<br>/admin/tryouts/{id}/subtests]
    B1 --> B2[Question Bank CRUD<br>/admin/tryouts/{id}/subtests/{subtest_id}/questions]
    
    B2 --> D1[Question Stimulus / Passage]
    B2 --> D2[Question Prompt & Format]
    B2 --> D3[Answer Options A-E & Correct Key]
    B2 --> D4[Detailed Explanation - Pembahasan]
```

### 9.1 Try Out Package Management (`/admin/tryouts`)
- **List Try Outs (Index):**
  - Display all tryouts with code, title, schedule (`start_at` to `end_at`), active status toggle, total questions, and participant count.
  - Search, filter by active/upcoming/closed, and pagination.
  - Action buttons: "Edit", "Kelola Subtes & Soal", "Statistik", "Hapus".
- **Create / Edit Try Out:**
  - `title`: Name of the tryout (e.g., "Simulasi UTBK SNBT Nasional #1").
  - `code`: Unique 6–8 character access code (auto-generated or custom).
  - `description`: Overview, rules, and guidance notes.
  - `start_at` & `end_at`: Exam validity window.
  - `is_active`: Boolean switch enabling or disabling student enrollment.

### 9.2 Subtest Management (`/admin/tryouts/{tryout_id}/subtests`)
- Displays the 7 standardized subtests linked to the Try Out package:
  1. Penalaran Umum (PU)
  2. Pengetahuan & Pemahaman Umum (PPU)
  3. Pemahaman Bacaan & Menulis (PBM)
  4. Pengetahuan Kuantitatif (PK)
  5. Literasi dalam Bahasa Indonesia
  6. Literasi dalam Bahasa Inggris
  7. Penalaran Matematika
- **Subtest Configuration:**
  - Edit allocated duration in minutes (e.g., 30.0 for PU, 42.5 for Pen. Mat.).
  - Target question count indicator and current questions entered.
  - Direct CTA button: "Kelola Butir Soal" (Manage Questions).

### 9.3 Question & Explanation Authoring (`/admin/tryouts/{tryout_id}/subtests/{subtest_id}/questions`)
- **Question List:**
  - Table of all questions currently in the subtest, ordered by index.
  - Columns: No., Soal Preview, Tipe Soal, Tingkat Kesulitan, Kunci Jawaban, Status Pembahasan, Aksi.
- **Create & Edit Question Form:**
  1. **Stimulus / Reading Passage:**
     - Rich text area for long reading comprehension passages, case studies, or scientific extracts.
     - LaTeX mathematical equation support (e.g., `$\int_{0}^{1} x^2 dx$`).
  2. **Question Prompt (`question`):**
     - The explicit question sentence or task instruction.
  3. **Question Type (`type`):**
     - `multiple-choice` (Standard 5 options A–E)
     - `complex-multiple-choice` (True/False or Statement Matrix)
     - `short-answer` (Numeric or brief text input)
  4. **Difficulty Level (`difficulty`):**
     - `easy`, `medium`, `hard`
  5. **Answer Choices (`answers`):**
     - Dynamic option rows for options A, B, C, D, E.
     - Radio button selector marking the single `is_correct = true` answer.
     - For `short-answer`: specify `correct_text_answer`.
  6. **Explanation / Pembahasan (`explain`):**
     - Detailed pedagogical explanation explaining the core theorem, grammatical rule, or step-by-step mathematical reasoning.
     - Distractor analysis (explaining why common wrong options are traps).

---

## 10. Dashboard Experience: Admin vs Student

The main dashboard (`/dashboard`) dynamically tailors its display based on `auth.user.role`:

```mermaid
graph TD
    D[Dashboard /dashboard] --> Check{auth.user.role}
    Check -->|admin| AdminView[Admin Operations Dashboard]
    Check -->|user| StudentView[Student Exam Hub Dashboard]
    
    AdminView --> AV1[Summary Metrics: Total Tryouts, Soal, Peserta]
    AdminView --> AV2[Quick Action: Buat Try Out Baru]
    AdminView --> AV3[Live Try Out Management Table]
    
    StudentView --> SV1[Preserved Clean Card Grid Layout]
    StudentView --> SV2[Daftar Paket Try Out UTBK Tersedia]
    StudentView --> SV3[Recent Score Summary & Resume Session]
```

### 10.1 Student View (`role === 'user'`)
- Preserves the existing dashboard card layout cleanly.
- Displays available Try Out UTBK packages with start/end badges, total duration, question count, and "Mulai Try Out" / "Lanjutkan" buttons.
- Quick widget showing student's latest tryout score and recent progress.

### 10.2 Admin View (`role === 'admin'`)
- Top metric cards:
  - **Total Paket Try Out** (Active / Total)
  - **Total Bank Soal** (Questions across all subtests)
  - **Total Peserta Ujian** (Completed sessions)
  - **Rata-rata Skor Nasional** (Overall cohort average)
- Quick action buttons:
  - `[+ Buat Try Out Baru]`
  - `[Kelola Bank Soal]`
- Overview table of active tryout packages with direct shortcuts to edit questions and inspect submission results.
- Sidebar conditionally includes the **Admin Panel** navigation group.

---

## 11. Database Schema Architecture

Refactored relational schema supporting both student tryout sessions and administrative content authoring:

```mermaid
erDiagram
    USERS ||--o{ TRYOUT_SESSIONS : takes
    USERS ||--o{ TRYOUT_HISTORIES : owns
    TRYOUTS ||--o{ TRYOUT_SUBTESTS : contains
    TRYOUT_SUBTESTS ||--o{ TRYOUT_QUESTIONS : includes
    TRYOUT_QUESTIONS ||--o{ TRYOUT_ANSWERS : provides
    TRYOUTS ||--o{ TRYOUT_SESSIONS : instantiates
    TRYOUT_SESSIONS ||--o{ TRYOUT_SESSION_ANSWERS : logs
    TRYOUTS ||--o{ TRYOUT_HISTORIES : archives
```

### 11.1 Table: `users` (Updated with `role`)
- `id` (BIGINT, PK)
- `name` (VARCHAR(255))
- `username` (VARCHAR(255), UNIQUE)
- `email` (VARCHAR(255), UNIQUE)
- `phone_number` (VARCHAR(20), UNIQUE)
- `role` (ENUM: `admin`, `user`, **DEFAULT: `user`**, indexed)
- `grade` (ENUM, nullable)
- `password` (VARCHAR(255))
- `timestamps`

### 11.2 Table: `tryouts`
Replaces `english_pretests`. Represents an overall UTBK Try Out package.
- `id` (BIGINT, PK)
- `code` (VARCHAR(12), UNIQUE, indexed)
- `title` (VARCHAR(255))
- `description` (TEXT, nullable)
- `start_at` (TIMESTAMP)
- `end_at` (TIMESTAMP)
- `is_active` (BOOLEAN, default true)
- `timestamps`

### 11.3 Table: `tryout_subtests`
Represents the 7 subtests within a tryout package.
- `id` (BIGINT, PK)
- `tryout_id` (FOREIGN KEY -> `tryouts.id`, CASCADE)
- `subtest_type` (ENUM: `penalaran_umum`, `pengetahuan_umum`, `pemahaman_bacaan`, `pengetahuan_kuantitatif`, `literasi_indonesia`, `literasi_inggris`, `penalaran_matematika`)
- `title` (VARCHAR(255))
- `duration_minutes` (DECIMAL(5, 1))
- `question_count` (INTEGER)
- `order_index` (TINYINT)
- `timestamps`

### 11.4 Table: `tryout_questions`
Replaces `english_pretest_questions`.
- `id` (BIGINT, PK)
- `tryout_id` (FOREIGN KEY -> `tryouts.id`, CASCADE)
- `tryout_subtest_id` (FOREIGN KEY -> `tryout_subtests.id`, CASCADE)
- `question` (TEXT)
- `stimulus` (TEXT, nullable)
- `type` (ENUM: `multiple-choice`, `complex-multiple-choice`, `short-answer`)
- `difficulty` (ENUM: `easy`, `medium`, `hard`)
- `correct_answer_id` (BIGINT, nullable)
- `correct_text_answer` (TEXT, nullable)
- `explain` (TEXT, nullable) -- Pembahasan soal
- `empirical_difficulty_p` (DECIMAL(5, 4), default 0.5000)
- `irt_weight` (DECIMAL(6, 4), default 1.0000)
- `timestamps`

### 11.5 Table: `tryout_answers`
Replaces `english_pretest_answers`.
- `id` (BIGINT, PK)
- `tryout_question_id` (FOREIGN KEY -> `tryout_questions.id`, CASCADE)
- `label` (VARCHAR(5)) -- A, B, C, D, E
- `answer` (TEXT)
- `is_correct` (BOOLEAN, default false)
- `timestamps`

### 11.6 Table: `tryout_sessions`
Replaces `english_pretest_sessions`.
- `id` (BIGINT, PK)
- `tryout_id` (FOREIGN KEY -> `tryouts.id`, CASCADE)
- `user_id` (FOREIGN KEY -> `users.id`, nullable, SET NULL)
- `token` (UUID, UNIQUE, indexed)
- `subtest_order_mode` (ENUM: `sequential`, `random`)
- `subtest_sequence` (JSON) -- array of subtest IDs in order of execution
- `current_subtest_index` (TINYINT, default 0)
- `current_question_index` (INTEGER, default 0)
- `subtest_started_at` (TIMESTAMP, nullable)
- `status` (ENUM: `in_progress`, `subtest_break`, `completed`, `expired`)
- `subtest_scores` (JSON, nullable) -- breakdown of IRT scores per subtest
- `total_score` (DECIMAL(6, 2), nullable) -- combined overall average (200-1000)
- `started_at` (TIMESTAMP)
- `completed_at` (TIMESTAMP, nullable)
- `timestamps`

### 11.7 Table: `tryout_session_answers`
Replaces `english_pretest_session_answers`.
- `id` (BIGINT, PK)
- `tryout_session_id` (FOREIGN KEY -> `tryout_sessions.id`, CASCADE)
- `tryout_question_id` (FOREIGN KEY -> `tryout_questions.id`, CASCADE)
- `tryout_answer_id` (FOREIGN KEY -> `tryout_answers.id`, nullable, SET NULL)
- `text_answer` (TEXT, nullable)
- `is_flagged` (BOOLEAN, default false) -- ragu-ragu
- `is_correct` (BOOLEAN, nullable)
- `time_spent_seconds` (INTEGER, default 0)
- `answered_at` (TIMESTAMP, nullable)
- `timestamps`

### 11.8 Table: `tryout_histories`
Replaces `english_pretest_histories`.
- `id` (BIGINT, PK)
- `user_id` (FOREIGN KEY -> `users.id`, CASCADE)
- `tryout_id` (FOREIGN KEY -> `tryouts.id`, CASCADE)
- `tryout_session_id` (FOREIGN KEY -> `tryout_sessions.id`, CASCADE)
- `total_score` (DECIMAL(6, 2))
- `subtest_scores` (JSON)
- `correct_count` (INTEGER)
- `wrong_count` (INTEGER)
- `unanswered_count` (INTEGER)
- `completed_at` (TIMESTAMP)
- `timestamps`

---

## 12. Complete API Route & Wayfinder Architecture

### 12.1 Student Routes (`/tryout`)

| Method | URI Path | Route Name | Controller Action | Access |
| :--- | :--- | :--- | :--- | :---: |
| `GET` | `/dashboard` | `dashboard` | `DashboardController@index` | Authenticated |
| `GET` | `/tryout` | `tryout.index` | `TryoutController@index` | Authenticated |
| `GET` | `/tryout/history` | `tryout.history` | `TryoutController@history` | Authenticated |
| `GET` | `/tryout/{code}` | `tryout.show` | `TryoutController@show` | Authenticated |
| `POST` | `/tryout/{code}/start` | `tryout.start` | `TryoutController@start` | Authenticated |
| `GET` | `/tryout/{code}/{session}` | `tryout.exam` | `TryoutController@exam` | Authenticated |
| `POST` | `/tryout/{code}/{session}/answer` | `tryout.answer` | `TryoutController@saveAnswer` | Authenticated |
| `POST` | `/tryout/{code}/{session}/next-subtest` | `tryout.next-subtest` | `TryoutController@nextSubtest` | Authenticated |
| `POST` | `/tryout/{code}/{session}/finish` | `tryout.finish` | `TryoutController@finish` | Authenticated |
| `GET` | `/tryout/{code}/{session}/result` | `tryout.result` | `TryoutController@result` | Authenticated |
| `GET` | `/tryout/{code}/{session}/evaluation` | `tryout.evaluation` | `TryoutController@evaluation` | Authenticated |

### 12.2 Admin Routes (`/admin`)

| Method | URI Path | Route Name | Controller Action | Access |
| :--- | :--- | :--- | :--- | :---: |
| `GET` | `/admin/dashboard` | `admin.dashboard` | `Admin\AdminDashboardController@index` | `role:admin` |
| `GET` | `/admin/tryouts` | `admin.tryouts.index` | `Admin\AdminTryoutController@index` | `role:admin` |
| `GET` | `/admin/tryouts/create` | `admin.tryouts.create` | `Admin\AdminTryoutController@create` | `role:admin` |
| `POST` | `/admin/tryouts` | `admin.tryouts.store` | `Admin\AdminTryoutController@store` | `role:admin` |
| `GET` | `/admin/tryouts/{tryout}/edit` | `admin.tryouts.edit` | `Admin\AdminTryoutController@edit` | `role:admin` |
| `PUT` | `/admin/tryouts/{tryout}` | `admin.tryouts.update` | `Admin\AdminTryoutController@update` | `role:admin` |
| `DELETE` | `/admin/tryouts/{tryout}` | `admin.tryouts.destroy` | `Admin\AdminTryoutController@destroy` | `role:admin` |
| `GET` | `/admin/tryouts/{tryout}/subtests` | `admin.subtests.index` | `Admin\AdminSubtestController@index` | `role:admin` |
| `PUT` | `/admin/tryouts/{tryout}/subtests/{subtest}` | `admin.subtests.update` | `Admin\AdminSubtestController@update` | `role:admin` |
| `GET` | `/admin/tryouts/{tryout}/subtests/{subtest}/questions` | `admin.questions.index` | `Admin\AdminQuestionController@index` | `role:admin` |
| `POST` | `/admin/tryouts/{tryout}/subtests/{subtest}/questions` | `admin.questions.store` | `Admin\AdminQuestionController@store` | `role:admin` |
| `PUT` | `/admin/questions/{question}` | `admin.questions.update` | `Admin\AdminQuestionController@update` | `role:admin` |
| `DELETE` | `/admin/questions/{question}` | `admin.questions.destroy` | `Admin\AdminQuestionController@destroy` | `role:admin` |

---

## 13. Anti-Cheat & Security Safeguards

1. **Tab & Window Focus Detection:**
   - 1st blur/tab switch: Triggers a 10-second lockout modal countdown.
   - 2nd blur/tab switch: Instant automatic submission of the exam session to prevent unauthorized external browsing.
2. **Clipboard & DevTools Blocking:**
   - Disabled right-click context menu, text selection, `Ctrl+C`, `Ctrl+V`, `Ctrl+Shift+I`, `F12`.
3. **Session Integrity & RBAC Enforcement:**
   - Exam session tokens bound to authenticated user account.
   - Admin routes strictly guarded by `EnsureUserIsAdmin` middleware.
   - Subtest isolation prevents answering questions from locked or expired subtests.

---

## 14. Coding Conventions & Quality Benchmarks

- **Backend (Laravel 12 / PHP 8.4):**
  - Strict typing (`declare(strict_types=1);` where appropriate, explicit parameter and return types).
  - Use Eloquent API Resources, Form Requests (`StoreTryoutRequest`, `StoreQuestionRequest`), and dedicated service classes (`App\Services\IrtScoringService`).
  - Code formatting: Run `vendor/bin/pint --dirty --format agent`.
- **Frontend (React 19 / Inertia.js v3 / Tailwind CSS v4):**
  - Clean shadcn/ui components (`@/components/ui/*`).
  - Brand color consistency: Primary `#2563EB`, background `#FFFFFF` and `#F8FAFC`.
  - Type safety: Clean TypeScript interfaces matching Inertia page props.
  - Wayfinder functions for typed route calls (`@/routes/tryout` and `@/routes/admin`).
- **Testing:**
  - Automated Pest tests for RBAC access control (admin vs user), CRUD actions, IRT scoring calculations, subtest ordering, and transition timers.
