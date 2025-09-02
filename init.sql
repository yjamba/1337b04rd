-- db/migrations/init.sql
-- Полная схема для 1337B04RD

-- На время разработки очищаем БД
DROP TABLE IF EXISTS comment_likes;
DROP TABLE IF EXISTS post_likes;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS user_role;

-- Роли пользователей
CREATE TYPE user_role AS ENUM ('user', 'moderator', 'admin');

-- Пользователи
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    email VARCHAR(100) UNIQUE,
    role user_role DEFAULT 'user',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Посты
CREATE TABLE posts (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Комментарии
CREATE TABLE comments (
    id SERIAL PRIMARY KEY,
    post_id INT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Лайки постов
CREATE TABLE post_likes (
    id SERIAL PRIMARY KEY,
    post_id INT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(post_id, user_id) -- один лайк от одного пользователя
);

-- Лайки комментариев
CREATE TABLE comment_likes (
    id SERIAL PRIMARY KEY,
    comment_id INT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(comment_id, user_id)
);

-- Индексы для ускорения поиска
CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_post_likes_post_id ON post_likes(post_id);
CREATE INDEX idx_comment_likes_comment_id ON comment_likes(comment_id);

-- Тестовые данные
INSERT INTO users (username, password_hash, email, role)
VALUES
    ('alice', 'hash1', 'alice@example.com', 'user'),
    ('bob', 'hash2', 'bob@example.com', 'moderator'),
    ('admin', 'hash3', 'admin@example.com', 'admin');

INSERT INTO posts (user_id, title, content)
VALUES
    (1, 'Hello World', 'This is my first post!'),
    (2, 'Second Post', 'Some interesting content.'),
    (3, 'Admin Post', 'Site rules and announcements.');

INSERT INTO comments (post_id, user_id, text)
VALUES
    (1, 2, 'Nice post!'),
    (1, 1, 'Thanks!'),
    (2, 3, 'Interesting thoughts.');

INSERT INTO post_likes (post_id, user_id)
VALUES
    (1, 2),
    (1, 3),
    (2, 1);

INSERT INTO comment_likes (comment_id, user_id)
VALUES
    (1, 1),
    (1, 3);