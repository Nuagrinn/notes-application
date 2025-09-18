CREATE TABLE notes (
    id BIGSERIAL PRIMARY KEY ,
    title TEXT NOT NULL CHECK (char_length(title) > 0 AND char_length(title) <= 100),
    text TEXT NOT NULL CHECK (char_length(text) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notes_created_at_desc_idx ON notes (created_at DESC);