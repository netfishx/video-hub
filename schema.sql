-- 管理员
CREATE TABLE sys_user (
    id          BIGSERIAL PRIMARY KEY,
    username    VARCHAR(64)  NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    nickname    VARCHAR(64)  NOT NULL DEFAULT '',
    email       VARCHAR(128) NOT NULL DEFAULT '',
    phone       VARCHAR(20)  NOT NULL DEFAULT '',
    status      SMALLINT     NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE sys_role (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(64)  NOT NULL,
    code        VARCHAR(64)  NOT NULL UNIQUE,
    sort        INT          NOT NULL DEFAULT 0,
    status      SMALLINT     NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE sys_menu (
    id          BIGSERIAL PRIMARY KEY,
    parent_id   BIGINT       NOT NULL DEFAULT 0,
    name        VARCHAR(64)  NOT NULL,
    type        SMALLINT     NOT NULL,
    path        VARCHAR(255) NOT NULL DEFAULT '',
    icon        VARCHAR(64)  NOT NULL DEFAULT '',
    sort        INT          NOT NULL DEFAULT 0,
    perms       VARCHAR(128) NOT NULL DEFAULT '',
    status      SMALLINT     NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE sys_user_role (
    user_id     BIGINT NOT NULL REFERENCES sys_user(id),
    role_id     BIGINT NOT NULL REFERENCES sys_role(id),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE sys_role_menu (
    role_id     BIGINT NOT NULL REFERENCES sys_role(id),
    menu_id     BIGINT NOT NULL REFERENCES sys_menu(id),
    PRIMARY KEY (role_id, menu_id)
);

CREATE TABLE creator (
    id              BIGSERIAL PRIMARY KEY,
    username        VARCHAR(64)  NOT NULL UNIQUE,
    nickname        VARCHAR(64)  NOT NULL DEFAULT '',
    avatar_url      VARCHAR(512) NOT NULL DEFAULT '',
    phone           VARCHAR(20)  NOT NULL DEFAULT '',
    status          SMALLINT     NOT NULL DEFAULT 1,
    video_count     INT          NOT NULL DEFAULT 0,
    published_count INT          NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE video (
    id              BIGSERIAL PRIMARY KEY,
    s3_key          VARCHAR(512) NOT NULL,
    file_url        VARCHAR(512) NOT NULL,
    file_name       VARCHAR(255) NOT NULL,
    file_size       BIGINT       NOT NULL DEFAULT 0,
    mime_type       VARCHAR(64)  NOT NULL DEFAULT '',
    title           VARCHAR(200) NOT NULL DEFAULT '',
    description     TEXT         NOT NULL DEFAULT '',
    thumbnail_url   VARCHAR(512) NOT NULL DEFAULT '',
    duration        INT          NOT NULL DEFAULT 0,
    tags            TEXT[]       NOT NULL DEFAULT '{}',
    status          SMALLINT     NOT NULL DEFAULT 1,
    creator_id      BIGINT       NOT NULL REFERENCES creator(id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE review_record (
    id              BIGSERIAL PRIMARY KEY,
    video_id        BIGINT       NOT NULL REFERENCES video(id),
    reviewer_id     BIGINT       NOT NULL REFERENCES sys_user(id),
    action          VARCHAR(16)  NOT NULL,
    reason          TEXT         NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE sys_op_log (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT       NOT NULL DEFAULT 0,
    username        VARCHAR(64)  NOT NULL DEFAULT '',
    nickname        VARCHAR(64)  NOT NULL DEFAULT '',
    module          VARCHAR(32)  NOT NULL DEFAULT '',
    action          VARCHAR(128) NOT NULL DEFAULT '',
    method          VARCHAR(8)   NOT NULL DEFAULT '',
    path            VARCHAR(255) NOT NULL DEFAULT '',
    ip              VARCHAR(64)  NOT NULL DEFAULT '',
    user_agent      VARCHAR(512) NOT NULL DEFAULT '',
    request_body    TEXT         NOT NULL DEFAULT '',
    status_code     INT          NOT NULL DEFAULT 0,
    duration_ms     INT          NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE sys_login_log (
    id              BIGSERIAL PRIMARY KEY,
    username        VARCHAR(64)  NOT NULL DEFAULT '',
    ip              VARCHAR(64)  NOT NULL DEFAULT '',
    user_agent      VARCHAR(512) NOT NULL DEFAULT '',
    status          SMALLINT     NOT NULL DEFAULT 1,
    message         VARCHAR(255) NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX idx_video_status ON video(status);
CREATE INDEX idx_video_creator_id ON video(creator_id);
CREATE INDEX idx_video_created_at ON video(created_at DESC);
CREATE INDEX idx_review_record_video_id ON review_record(video_id);
CREATE INDEX idx_sys_op_log_created_at ON sys_op_log(created_at DESC);
CREATE INDEX idx_sys_login_log_created_at ON sys_login_log(created_at DESC);
