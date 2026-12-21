-- +goose Up
CREATE TABLE IF NOT EXISTS events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(255) NOT NULL,
    category    VARCHAR(50)  NOT NULL, -- concert, cinema, theater, sport
    city        VARCHAR(100) NOT NULL,
    venue       VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    starts_at   TIMESTAMPTZ  NOT NULL,
    created_by  UUID         NOT NULL, -- user_id из auth_db (логическая ссылка)
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_events_starts_at ON events(starts_at);
CREATE INDEX IF NOT EXISTS idx_events_city_category ON events(city, category);

CREATE TABLE IF NOT EXISTS seats (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id   UUID        NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    row_num    INT         NOT NULL CHECK (row_num > 0),
    seat_num   INT         NOT NULL CHECK (seat_num > 0),
    price      INT         NOT NULL CHECK (price >= 0), -- в тенге (KZT)
    status     VARCHAR(20) NOT NULL DEFAULT 'free' CHECK (status IN ('free', 'reserved', 'sold')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (event_id, row_num, seat_num)
);

CREATE INDEX IF NOT EXISTS idx_seats_event_id ON seats(event_id);

-- +goose Down
DROP TABLE IF EXISTS seats;
DROP TABLE IF EXISTS events;