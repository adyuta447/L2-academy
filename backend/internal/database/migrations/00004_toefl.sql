-- +goose Up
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

-- +goose Down
DROP TABLE IF EXISTS cefr_cut_scores;
DROP TABLE IF EXISTS score_conversions;
DROP TABLE IF EXISTS exam_events;
DROP TABLE IF EXISTS exam_answers;
DROP TABLE IF EXISTS exam_sessions;
DROP TABLE IF EXISTS questions;
DROP TABLE IF EXISTS stimuli;
DROP TABLE IF EXISTS tryout_sections;
DROP TABLE IF EXISTS tryouts;
