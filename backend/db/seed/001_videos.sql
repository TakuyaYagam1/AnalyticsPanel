INSERT INTO videos (id, title, author_id)
VALUES
    (1, 'Обзор возможностей IfBest', 1),
    (2, 'Как оформить канал', 1),
    (3, 'Советы авторам видео', 1),
    (4, 'Работа с комментариями', 1)
ON CONFLICT (id) DO UPDATE
SET
    title = EXCLUDED.title,
    author_id = EXCLUDED.author_id,
    updated_at = now();

SELECT setval(pg_get_serial_sequence('videos', 'id'), (SELECT max(id) FROM videos));

INSERT INTO video_statistics (video_id, views_total, likes_total, views_by_day)
VALUES
    (1, 120, 8, ARRAY[10, 15, 12, 18, 22, 25, 18]),
    (2, 86, 11, ARRAY[5, 9, 14, 12, 16, 13, 17]),
    (3, 214, 25, ARRAY[20, 24, 28, 31, 35, 39, 37]),
    (4, 64, 6, ARRAY[7, 8, 6, 10, 11, 9, 13])
ON CONFLICT (video_id) DO UPDATE
SET
    views_total = EXCLUDED.views_total,
    likes_total = EXCLUDED.likes_total,
    views_by_day = EXCLUDED.views_by_day,
    updated_at = now();
