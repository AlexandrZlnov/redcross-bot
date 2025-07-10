-- +goose Up
-- +goose StatementBegin
-- Table menu_sections
CREATE TABLE menu_sections (
                               id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                               parent_id UUID REFERENCES menu_sections(id) ON DELETE CASCADE,
                               prev_id UUID REFERENCES menu_sections(id) ON DELETE SET NULL,
                               next_id UUID REFERENCES menu_sections(id) ON DELETE SET NULL,
                                title VARCHAR(255) NOT NULL,
                               description TEXT,
                               text_content JSONB,
                               link TEXT,
                               created_at TIMESTAMP DEFAULT NOW(),
                               updated_at TIMESTAMP DEFAULT NOW()
);

-- Table tags
CREATE TABLE tags (
                      id SERIAL PRIMARY KEY,
                      name VARCHAR(100) NOT NULL UNIQUE,
                      created_at TIMESTAMP DEFAULT NOW(),
                      updated_at TIMESTAMP DEFAULT NOW()
);

-- Table menu-tags
CREATE TABLE menu_section_tags (
                                   section_id UUID NOT NULL REFERENCES menu_sections(id) ON DELETE CASCADE,
                                   tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
                                   created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
                                   PRIMARY KEY (section_id, tag_id)
);

-- Index
CREATE INDEX idx_menu_sections_parent_id ON menu_sections(parent_id);
CREATE INDEX idx_menu_section_tags_tag_id ON menu_section_tags(tag_id);
CREATE INDEX idx_menu_section_tags_section_id ON menu_section_tags(section_id);


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_menu_section_tags_section_id;
DROP INDEX idx_menu_section_tags_tag_id;
DROP TABLE menu_section_tags;
DROP TABLE tags;
DROP INDEX idx_menu_sections_parent_id;
DROP TABLE menu_sections;
-- +goose StatementEnd
