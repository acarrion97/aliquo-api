CREATE TABLE artists (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE albums (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    price DOUBLE PRECISION NOT NULL,
    artist_id TEXT NOT NULL REFERENCES artists(id)
);

INSERT INTO artists (id, name) VALUES
    ('1', 'John Coltrane'),
    ('2', 'Gerry Mulligan'),
    ('3', 'Sarah Vaughan')
ON CONFLICT (id) DO NOTHING;

INSERT INTO albums (id, title, price, artist_id) VALUES
    ('1', 'Blue Train', 56.99, '1'),
    ('2', 'Jeru', 17.99, '2'),
    ('3', 'Sarah Vaughan and Clifford Brown', 39.99, '3')
ON CONFLICT (id) DO NOTHING;
