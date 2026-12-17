ALTER TABLE tasks
    ADD COLUMN color text NOT NULL DEFAULT '',
    ADD CONSTRAINT tasks_color_palette CHECK (
        color IN ('', 'orange', 'amber', 'coral', 'pink', 'lavender', 'blue', 'teal', 'green')
    );

---- create above / drop below ----

ALTER TABLE tasks DROP COLUMN color;
