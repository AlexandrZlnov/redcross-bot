package handler

import (
	"context"
	"encoding/json"
	"rrc-bot/internal/menu/models"
	"rrc-bot/internal/menu/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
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
	//TODO: Дописать
	// parseCreateParams временная заглушка
	// Парсинг входных данных
	params, err := parseCreateParams(update.Message.Text)
	if err != nil {
		msg.Text = "Ошибка формата: " + err.Error()
		h.bot.Send(msg)
		return
	}

	section, err := h.repo.CreateMenuSection(ctx, params)
	if err != nil {
		msg.Text = "Ошибка создания: " + err.Error()
		h.bot.Send(msg)
		return
	}

	// Формируем ответ
	response, _ := json.MarshalIndent(section, "", "  ")
	msg.Text = "Секция создана:\n" + string(response)
	h.bot.Send(msg)
}

// TODO: Дописать вспомогательную функцию
// Вспомогательная функция для парсинга параметров
func parseCreateParams(text string) (models.MenuSectionCreateParams, error) {
	// Реализация парсинга из текста сообщения
	// Например: /create_section title="Main" tags=tag1,tag2
	return models.MenuSectionCreateParams{}, nil
}
