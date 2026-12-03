-- Write your migrate up statements here

INSERT INTO OWNERS (id, name, email, password)
VALUES (
    '11111111-1111-1111-1111-111111111111',
    'test_1',
    'test_1@gmail.com',
    '$2b$10$IhrtmOdc8nuc90.P8v113eJYZJewie7vDv0WoOQhXjU8EYplsCLGW'
);

INSERT INTO POLICIES (OWNER_ID, RESOURCE, BUCKET_CAPACITY, TIME_IN_SECONDS)
VALUES
    ('11111111-1111-1111-1111-111111111111', 'post', 3, 3600),
    ('11111111-1111-1111-1111-111111111111', 'signup', 3, 3600),
    ('11111111-1111-1111-1111-111111111111', 'login', 3, 3600);

---- create above / drop below ----


