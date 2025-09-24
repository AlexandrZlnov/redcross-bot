-- +goose Up

-- Основные блоки меню
INSERT INTO menu_sections(title, content, created_at, is_searchable) VALUES
  ('О компании', 'Текст с историей компании', NOW() + interval '1 second', true);
INSERT INTO menu_sections(title, content, created_at, is_searchable) VALUES
  ('О команде', 'Ваша команда состоит из [количество] человек. 
  Вот краткая информация о каждом:', NOW() + interval '2 second', true);
INSERT INTO menu_sections(title, content, created_at, is_searchable) VALUES
  ('О процессе адаптации', 'Процесс вашей адаптации включает несколько этапов:', NOW() + interval '3 second', true);
INSERT INTO menu_sections(title, content, created_at, is_searchable) VALUES
  ('Корпоративная культура', E'В нашей компании мы ценим [основные ценности]. \nВот несколько аспектов нашей корпоративной культуры:', NOW() + interval '4 second', true);
INSERT INTO menu_sections(title, content, created_at, is_searchable) VALUES
  ('Часто задаваемые вопросы', 'У вас есть вопросы? 
  Вот некоторые из самых популярных:', NOW() + interval '5 second', true);
INSERT INTO menu_sections(title, content, created_at, is_searchable) VALUES
  ('Обратная связь', 'Мы всегда рады вашим отзывам! 
  Как вы оцениваете процесс адаптации?', NOW() + interval '6 second', true);
INSERT INTO menu_sections(title, content, created_at, is_searchable) VALUES
  ('Новости и доп ресурсы', 'Выводится текст', NOW() + interval '7 second', true);
INSERT INTO menu_sections(title, created_at, is_searchable) VALUES
  ('Поиск', NOW() + interval '8 second', true);

-- Блоки Подменю 
-- О компании
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('История компании', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='О компании'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Миссия и ценности', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='О компании'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Основные достижения', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='О компании'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Структура компании', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='О компании'), true);

-- связи prev_id / next_id для О компании
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='История компании')
WHERE title='Миссия и ценности';
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Миссия и ценности')
WHERE title='Основные достижения';
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Основные достижения')
WHERE title='Структура компании';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Миссия и ценности')
WHERE title='История компании';
UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Основные достижения')
WHERE title='Миссия и ценности';
UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Структура компании')
WHERE title='Основные достижения';

-- Подменю О команде
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Знакомство с коллегами', 'Выводится сообщение - карта коллеги (Имя,должность,описание ,тэги)', (SELECT id FROM menu_sections WHERE title='О команде'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Контактная информация', 'Выводится текст с контактными данными (тимлида или наставника новичкa)', (SELECT id FROM menu_sections WHERE title='О команде'), true);

UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Знакомство с коллегами')
WHERE title='Контактная информация';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Контактная информация')
WHERE title='Знакомство с коллегами';

-- Подменю О процессе адаптации
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Обучение (курсы, тренинги)', 'Cсылки на курсы', (SELECT id FROM menu_sections WHERE title='О процессе адаптации'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Наставничество (назначение наставника)', 'Сообщение с карточкой сотрудника-наставника', (SELECT id FROM menu_sections WHERE title='О процессе адаптации'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Оценка адаптации (опросы, обратная связь)', 'Выводится текст и оценка адаптации от 1 до 5 ', (SELECT id FROM menu_sections WHERE title='О процессе адаптации'), true);

-- связи prev_id / next_id для О процессе адаптации
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Обучение (курсы, тренинги)')
WHERE title='Наставничество (назначение наставника)';
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Наставничество (назначение наставника)')
WHERE title='Оценка адаптации (опросы, обратная связь)';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Наставничество (назначение наставника)')
WHERE title='Обучение (курсы, тренинги)';
UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Оценка адаптации (опросы, обратная связь)')
WHERE title='Наставничество (назначение наставника)';

-- Подменю Корпоративная культура
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Обычаи и традиции', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='Корпоративная культура'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Внутренние мероприятия', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='Корпоративная культура'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Политика открытых дверей', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='Корпоративная культура'), true);

-- связи prev_id / next_id для Корпоративная культура
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Обычаи и традиции')
WHERE title='Внутренние мероприятия';
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Внутренние мероприятия')
WHERE title='Политика открытых дверей';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Внутренние мероприятия')
WHERE title='Обычаи и традиции';
UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Политика открытых дверей')
WHERE title='Внутренние мероприятия';

-- Подменю Часто задаваемые вопросы
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Как оформить отпуск?', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='Часто задаваемые вопросы'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Как получить доступ к внутренним системам?', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='Часто задаваемые вопросы'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Где найти информацию о зарплате и бонусах?', 'Выводится текст', (SELECT id FROM menu_sections WHERE title='Часто задаваемые вопросы'), true);

-- связи prev_id / next_id для FAQ
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Как оформить отпуск?')
WHERE title='Как получить доступ к внутренним системам?';
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Как получить доступ к внутренним системам?')
WHERE title='Где найти информацию о зарплате и бонусах?';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Как получить доступ к внутренним системам?')
WHERE title='Как оформить отпуск?';
UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Где найти информацию о зарплате и бонусах?')
WHERE title='Как получить доступ к внутренним системам?';

-- Подменю Обратная связь
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Оставить отзыв', 'Возможность оставить текстовый отзыв (отправляется на почту админу)', (SELECT id FROM menu_sections WHERE title='Обратная связь'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Задать вопрос', 'Возможность оставить текстовый отзыв (отправляется на почту админу)', (SELECT id FROM menu_sections WHERE title='Обратная связь'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Сообщить о проблеме', 'Возможность оставить текстовый отзыв (отправляется на почту админу)', (SELECT id FROM menu_sections WHERE title='Обратная связь'), true);

-- связи prev_id / next_id для обратной связи
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Оставить отзыв')
WHERE title='Задать вопрос';
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Задать вопрос')
WHERE title='Сообщить о проблеме';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Задать вопрос')
WHERE title='Оставить отзыв';
UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Сообщить о проблеме')
WHERE title='Задать вопрос';

-- Подменю Новости и доп ресурсы
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Ссылки на внутренние документы...', 'Выводится текст с ссылками', (SELECT id FROM menu_sections WHERE title='Новости и доп ресурсы'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Возможность связаться с HR или наставником напрямую через чат', E'Выводится сообщение с кликабельной контактной информацией\n(ссылка в тг\\номер телефона)', (SELECT id FROM menu_sections WHERE title='Новости и доп ресурсы'), true);
INSERT INTO menu_sections(title, content, parent_id, is_searchable) 
VALUES ('Новости', 'Выводится текст с последними новостями', (SELECT id FROM menu_sections WHERE title='Новости и доп ресурсы'), true);

-- связи prev_id / next_id для новостей
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Ссылки на внутренние документы...')
WHERE title='Возможность связаться с HR или наставником напрямую через чат';
UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Возможность связаться с HR или наставником напрямую через чат')
WHERE title='Новости';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Возможность связаться с HR или наставником напрямую через чат')
WHERE title='Ссылки на внутренние документы...';
UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Новости')
WHERE title='Возможность связаться с HR или наставником напрямую через чат';

-- Подменю Поиск
INSERT INTO menu_sections(title, parent_id, is_searchable) 
VALUES ('Поиск по департаментам-людям (3-5 карточек)', (SELECT id FROM menu_sections WHERE title='Поиск'), true);
INSERT INTO menu_sections(title, parent_id, is_searchable) 
VALUES ('Поиск по ключевым словам', (SELECT id FROM menu_sections WHERE title='Поиск'), true);

UPDATE menu_sections
SET prev_id = (SELECT id FROM menu_sections WHERE title='Поиск по департаментам-людям (3-5 карточек)')
WHERE title='Поиск по ключевым словам';

UPDATE menu_sections
SET next_id = (SELECT id FROM menu_sections WHERE title='Поиск по ключевым словам')
WHERE title='Поиск по департаментам-людям (3-5 карточек)';



-- +goose Down
DELETE FROM menu_sections 
WHERE title IN (
  'О компании','О команде','О процессе адаптации','Корпоративная культура',
  'Часто задаваемые вопросы','Обратная связь','Новости и доп ресурсы','Поиск',
  'История компании','Миссия и ценности','Основные достижения','Структура компании',
  'Знакомство с коллегами','Контактная информация',
  'Обучение (курсы, тренинги)','Наставничество (назначение наставника)','Оценка адаптации (опросы, обратная связь)',
  'Обычаи и традиции','Внутренние мероприятия','Политика открытых дверей',
  'Как оформить отпуск?','Как получить доступ к внутренним системам?','Где найти информацию о зарплате и бонусах?',
  'Оставить отзыв','Задать вопрос','Сообщить о проблеме',
  'Ссылки на внутренние документы...','Возможность связаться с HR или наставником напрямую через чат','Новости',
  'Поиск по департаментам-людям (3-5 карточек)','Поиск по ключевым словам'
);
