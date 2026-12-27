-- +goose Up

CREATE TABLE user_rutracker_login
(
    user_id BIGINT NOT NULL PRIMARY KEY,
    token   VARCHAR(64) NOT NULL UNIQUE,

    CONSTRAINT fk_user_rutracker_login_user
        FOREIGN KEY (user_id)
            REFERENCES "user" (id)
            ON DELETE CASCADE
);


-- +goose Down

DROP TABLE user_rutracker_login;