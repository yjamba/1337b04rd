-- На время разработки очищаем БД с учётом зависимостей
DROP TABLE IF EXISTS comment_likes CASCADE;
DROP TABLE IF EXISTS post_likes CASCADE;
DROP TABLE IF EXISTS comments CASCADE;
DROP TABLE IF EXISTS posts CASCADE;
DROP TABLE IF EXISTS sessions CASCADE;
DROP TYPE IF EXISTS user_role CASCADE;

-- Подключаем расширение для генерации UUID
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Роли пользователей
CREATE TYPE user_role AS ENUM ('user', 'moderator', 'admin');

-- Сессии пользователей
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(50) NOT NULL,
    avatar_url TEXT NOT NULL,
    role user_role DEFAULT 'user',
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL
);

-- Посты
CREATE TABLE posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    image_url TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    archived BOOLEAN DEFAULT false,
    expires_at TIMESTAMP
);

-- Комментарии (ИСПРАВЛЕНО: reply_to_comment_id может быть NULL)
CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    reply_to_comment_id UUID REFERENCES comments(id) ON DELETE SET NULL, -- ← ИЗМЕНЕНО: ON DELETE SET NULL
    text TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Лайки постов
CREATE TABLE post_likes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(post_id, session_id)
);

-- Лайки комментариев
CREATE TABLE comment_likes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id UUID NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(comment_id, session_id)
);

-- Индексы
CREATE INDEX idx_posts_session_id ON posts(session_id);
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_comments_session_id ON comments(session_id);
CREATE INDEX idx_comments_reply_to ON comments(reply_to_comment_id); -- ← ДОБАВЛЕНО
CREATE INDEX idx_post_likes_post_id ON post_likes(post_id);
CREATE INDEX idx_comment_likes_comment_id ON comment_likes(comment_id);

-- Тестовые данные (ОБНОВЛЕНО: добавлены правильные UUID)
INSERT INTO sessions (id, username, avatar_url, role, expires_at)
VALUES
    ('11111111-1111-1111-1111-111111111111', 'AnonAlice', 'https://rickandmortyapi.com/api/character/avatar/1.jpeg', 'user', NOW() + INTERVAL '7 days'),
    ('22222222-2222-2222-2222-222222222222', 'AnonBob', 'https://rickandmortyapi.com/api/character/avatar/2.jpeg', 'moderator', NOW() + INTERVAL '7 days'),
    ('33333333-3333-3333-3333-333333333333', 'AdminMorty', 'https://rickandmortyapi.com/api/character/avatar/3.jpeg', 'admin', NOW() + INTERVAL '7 days');

INSERT INTO posts (id, session_id, title, content, image_url, archived)
VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '11111111-1111-1111-1111-111111111111', 'Hello World', 'This is my first post!', NULL, false),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '22222222-2222-2222-2222-222222222222', 'Second Post', 'Some interesting content.', 'https://giphy.com/gifs/firstwefeast-jets-new-york-ny-4R0EHwA0sWcI23GtqN', false),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc', '33333333-3333-3333-3333-333333333333', 'Admin Post', 'Site rules and announcements.', NULL, true);

INSERT INTO comments (id, post_id, session_id, text, reply_to_comment_id)
VALUES
    ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '22222222-2222-2222-2222-222222222222', 'Nice post!', NULL),
    ('eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '11111111-1111-1111-1111-111111111111', 'Thanks!', 'dddddddd-dddd-dddd-dddd-dddddddddddd'), -- ← Ответ на первый комментарий
    ('ffffffff-ffff-ffff-ffff-ffffffffffff', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '33333333-3333-3333-3333-333333333333', 'Interesting thoughts.', NULL);

INSERT INTO post_likes (id, post_id, session_id)
VALUES
    ('99999999-9999-9999-9999-999999999991', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '22222222-2222-2222-2222-222222222222'),
    ('99999999-9999-9999-9999-999999999992', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '33333333-3333-3333-3333-333333333333'),
    ('99999999-9999-9999-9999-999999999993', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '11111111-1111-1111-1111-111111111111');

INSERT INTO comment_likes (id, comment_id, session_id)
VALUES
    ('88888888-8888-8888-8888-888888888881', 'dddddddd-dddd-dddd-dddd-dddddddddddd', '11111111-1111-1111-1111-111111111111'),
    ('88888888-8888-8888-8888-888888888882', 'dddddddd-dddd-dddd-dddd-dddddddddddd', '33333333-3333-3333-3333-333333333333');