package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/menu/models"
	"rrc-bot/internal/menu/repository"
	"strings"
	"unicode"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
)

type MenuHandler struct {
	repo *repository.MenuRepo
	bot  *tgbotapi.BotAPI
}

func NewMenuHandler(repo *repository.MenuRepo, bot *tgbotapi.BotAPI) *MenuHandler {
	return &MenuHandler{repo: repo, bot: bot}
}

func (h *MenuHandler) HandleCreateSection(ctx context.Context, update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "")
	params, err := parseCreateParams(update.Message.Text)
	if err != nil {
		logger.Error("Ошибка формата при парсинге параметров", err, "text", update.Message.Text)
		msg.Text = "Ошибка формата: " + err.Error()
		h.bot.Send(msg)
		return
	}

	section, err := h.repo.CreateMenuSection(ctx, params)
	if err != nil {
		logger.Error("Ошибка создания секции", err, "params", params)
		msg.Text = "Ошибка создания: " + err.Error()
		h.bot.Send(msg)
		return
	}

	response, _ := json.MarshalIndent(section, "", "  ")
	msg.Text = "Секция создана:\n" + string(response)
	h.bot.Send(msg)
}

func (h *MenuHandler) HandleGetSubsections(ctx context.Context, update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "")
	text := strings.TrimSpace(strings.TrimPrefix(update.Message.Text, "/get_subsections"))

	parentID, err := uuid.Parse(text)
	if err != nil {
		logger.Error("Invalid UUID format in /get_subsections", err, "text", text)
		msg.Text = "Ошибка: неверный формат ID"
		h.bot.Send(msg)
		return
	}

	sections, err := h.repo.GetSubsections(ctx, parentID)
	if err != nil {
		logger.Error("Failed to get subsections", err, "parent_id", parentID)
		msg.Text = "Ошибка при получении подразделов"
		h.bot.Send(msg)
		return
	}

	if len(sections) == 0 {
		msg.Text = "Подразделов не найдено"
		h.bot.Send(msg)
		return
	}

	result := "Найденные подразделы:\n"
	for _, sec := range sections {
		result += fmt.Sprintf("- %s (ID: %s)\n", sec.Title, sec.ID.String())
	}

	msg.Text = result
	h.bot.Send(msg)
}

func parseCreateParams(text string) (models.MenuSectionCreateParams, error) {
	params := models.MenuSectionCreateParams{}

	cleaned := strings.TrimSpace(strings.TrimPrefix(text, "/create_section"))
	if cleaned == text {
		err := fmt.Errorf("команда не содержит параметров")
		logger.Error("Ошибка: команда не содержит параметров", err, "text", text)
		return params, err
	}

	// Разбиваем на ключ-значение
	pairs, err := splitKeyValuePairs(cleaned)
	if err != nil {
		logger.Error("Ошибка разбора ключ-значение", err, "input", cleaned)
		return params, err
	}

	for key, value := range pairs {
		switch strings.ToLower(key) {
		case "title":
			params.Title = value
		case "description":
			params.Description = value
		case "text_content":
			params.TextContent = []byte(value)
		case "link":
			params.Link = value
		case "parent_id":
			if value == "null" {
				params.ParentID = nil
			} else {
				id, err := uuid.Parse(value)
				if err != nil {
					logger.Error("Неверный формат parent_id", err, "value", value)
					return params, fmt.Errorf("неверный формат parent_id: %w", err)
				}
				params.ParentID = &id
			}
		case "prev_id":
			if value == "null" {
				params.PrevID = nil
			} else {
				id, err := uuid.Parse(value)
				if err != nil {
					logger.Error("Invalid prev_id format", err, "value", value)
					return params, fmt.Errorf("неверный формат prev_id: %w", err)
				}
				params.PrevID = &id
			}

		case "next_id":
			if value == "null" {
				params.NextID = nil
			} else {
				id, err := uuid.Parse(value)
				if err != nil {
					logger.Error("Invalid next_id format", err, "value", value)
					return params, fmt.Errorf("неверный формат next_id: %w", err)
				}
				params.NextID = &id
			}
		case "tags":
			params.Tags = splitTags(value)
		default:
			err := fmt.Errorf("неизвестный параметр: %s", key)
			logger.Error("Неизвестный параметр", err, "key", key, "value", value)
			return params, err
		}
	}

	// Валидация обязательных полей
	if params.Title == "" {
		err := fmt.Errorf("обязательный параметр 'title' отсутствует")
		logger.Error("Отсутствует обязательный параметр title", err)
		return params, err
	}

	return params, nil
}

func (h *MenuHandler) HandleUpdateSection(ctx context.Context, update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "")

	sectionID, params, err := parseUpdateParams(update.Message.Text)
	if err != nil {
		logger.Error("Failed to parse update parameters", err, "text", update.Message.Text)
		msg.Text = "Ошибка формата: " + err.Error()
		h.bot.Send(msg)
		return
	}

	section, err := h.repo.UpdateMenuSection(ctx, sectionID, params)
	if err != nil {
		logger.Error("Failed to update section", err, "section_id", sectionID)
		msg.Text = "Ошибка при обновлении: " + err.Error()
		h.bot.Send(msg)
		return
	}

	response, _ := json.MarshalIndent(section, "", "  ")
	msg.Text = "Секция успешно обновлена:\n" + string(response)
	h.bot.Send(msg)
}

func parseUpdateParams(text string) (uuid.UUID, models.MenuSectionUpdateParams, error) {
	var params models.MenuSectionUpdateParams
	var sectionID uuid.UUID

	cleaned := strings.TrimSpace(strings.TrimPrefix(text, "/update_section"))
	if cleaned == text {
		err := fmt.Errorf("команда не содержит параметров")
		logger.Error("Missing update parameters", err, "text", text)
		return sectionID, params, err
	}

	pairs, err := splitKeyValuePairs(cleaned)
	if err != nil {
		logger.Error("Failed to parse key-value pairs", err, "input", cleaned)
		return sectionID, params, err
	}

	for key, value := range pairs {
		switch strings.ToLower(key) {
		case "id":
			parsedID, err := uuid.Parse(value)
			if err != nil {
				logger.Error("Invalid UUID format for 'id'", err, "value", value)
				return sectionID, params, fmt.Errorf("неверный формат id: %w", err)
			}
			sectionID = parsedID

		case "title":
			params.Title = &value

		case "description":
			params.Description = &value

		case "text_content":
			b := []byte(value)
			params.TextContent = &b

		case "link":
			params.Link = &value

		case "tags":
			tags := splitTags(value)
			params.Tags = &tags

		default:
			err := fmt.Errorf("неизвестный параметр: %s", key)
			logger.Error("Unknown parameter in update", err, "key", key, "value", value)
			return sectionID, params, err
		}
	}

	if sectionID == uuid.Nil {
		err := fmt.Errorf("отсутствует обязательный параметр 'id'")
		logger.Error("Missing 'id' in update command", err)
		return sectionID, params, err
	}

	return sectionID, params, nil
}

func splitKeyValuePairs(input string) (map[string]string, error) {
	result := make(map[string]string)
	quoted := false
	current := ""
	key := ""
	lastChar := ' '

	for _, char := range input {
		switch {
		case char == '"' && lastChar != '\\':
			quoted = !quoted
		case char == '=' && !quoted && key == "":
			key = strings.TrimSpace(current)
			current = ""
		case unicode.IsSpace(char) && !quoted:
			if key != "" && current != "" {
				result[key] = strings.TrimSpace(current)
				key = ""
				current = ""
			}
		default:
			current += string(char)
		}
		lastChar = char
	}

	if key != "" {
		result[key] = strings.TrimSpace(current)
	} else if current != "" {
		err := fmt.Errorf("неполная пара ключ-значение")
		logger.Error("Ошибка: неполная пара ключ-значение", err, "input", input)
		return nil, err
	}

	return result, nil
}

func splitTags(input string) []string {
	tags := strings.Split(input, ",")
	result := make([]string, 0, len(tags))

	for _, tag := range tags {
		if cleaned := strings.TrimSpace(tag); cleaned != "" {
			result = append(result, cleaned)
		}
	}

	return result
}
