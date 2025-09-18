-- +goose Up
-- +goose StatementBegin
ALTER TABLE menu_sections ADD COLUMN prev_id UUID;
ALTER TABLE menu_sections ADD COLUMN next_id UUID;

ALTER TABLE menu_sections
ADD CONSTRAINT fk_menu_sections_prev_id
FOREIGN KEY (prev_id) REFERENCES menu_sections(id)
ON DELETE SET NULL;

ALTER TABLE menu_sections
ADD CONSTRAINT fk_menu_sections_next_id
FOREIGN KEY (next_id) REFERENCES menu_sections(id)
ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE menu_sections DROP CONSTRAINT fk_menu_sections_prev_id;
ALTER TABLE menu_sections DROP CONSTRAINT fk_menu_sections_next_id;

ALTER TABLE menu_sections DROP COLUMN prev_id;
ALTER TABLE menu_sections DROP COLUMN next_id;
-- +goose StatementEnd