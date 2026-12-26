CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY,
    login TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS notes (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    id_user INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    FOREIGN KEY (id_user) REFERENCES users(id)
);

INSERT INTO users (id, login) VALUES
    (1, 'user25'),
    (2, 'ivanov_dev'),
    (3, 'anna_pm');

INSERT INTO notes (id, title, content, id_user, created_at) VALUES
    ('00001', 'Конференция ИТ', 'Содержимое заметки', 1, '2027-04-15'),
    ('00002', 'План релиза', 'Проверить миграции и тесты перед деплоем.', 2, '2027-03-15'),
    ('00003', 'Идеи по API', 'Добавить фильтрацию по пользователю и валидацию.', 1, '2027-03-20'),
    ('00004', 'Встреча с командой', 'Согласовать формат проектной документации.', 3, '2027-04-01'),
    ('00005', 'Отчёт за спринт', 'Подготовить презентацию и список выполненных задач.', 2, '2027-04-10');