-- +goose Up
CREATE TABLE lessons (
    id         bigserial PRIMARY KEY,           -- seed uses the demo ids: (level index + 1) * 100 + position, e.g. 304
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

-- +goose Down
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS access_grants;
DROP TABLE IF EXISTS activity_days;
DROP TABLE IF EXISTS lesson_progress;
DROP TABLE IF EXISTS lesson_quiz_questions;
DROP TABLE IF EXISTS lessons;
