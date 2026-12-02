-- +goose Up
-- Matches the table GORM AutoMigrate created, so this is a no-op on an old database
-- and builds the identical table on a new one.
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
