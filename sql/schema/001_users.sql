-- +goose Up
CREATE TABLE "users" (
    "id" SERIAL,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "email" TEXT NOT NULL,
    PRIMARY KEY("id")
);

-- +goose Down
DROP TABLE "users";