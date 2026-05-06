INSERT INTO users (id, name, email, password, created_at) VALUES
(1, 'John Doe', 'john@example.com', '$2a$10$BdJ2rj/ZyGY8XB3ECom2AeQSXUhY1hStYgIyFaz83cUZHt5W9uePC', '2025-01-01 10:00:00'),
(2, 'Jane Smith', 'jane@example.com', '$2a$10$BdJ2rj/ZyGY8XB3ECom2AeQSXUhY1hStYgIyFaz83cUZHt5W9uePC', '2025-01-02 11:00:00');
-- password : fun1234
INSERT INTO posts (id, users_id, title, body, published_at, deleted_at) VALUES
(1, 1, 'First Post', 'This is the first post by John.', '2025-01-03 09:00:00', NULL),
(2, 2, 'Second Post', 'This is the first post by Jane.', '2025-01-04 10:00:00', NULL);

INSERT INTO comments (id, users_id, posts_id, content, published_at, deleted_at) VALUES
(1, 2, 1, 'Nice post John!', '2025-01-03 12:00:00', NULL),
(2, 1, 1, 'Thank you Jane!', '2025-01-03 12:30:00', NULL),
(3, 1, 2, 'Great post Jane!', '2025-01-04 13:00:00', NULL),
(4, 2, 2, 'Thanks John!', '2025-01-04 13:30:00', NULL);