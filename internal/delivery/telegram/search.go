package telegram

import (
	"context"
	"strings"
	"time"

	"rrc-bot/internal/audit/domain"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (t *TGHandler) handleSearch(_ context.Context, update tgbotapi.Update) {
	logger.Info("Received search request from Telegram ", "User ID", update.Message.From.ID)

	tgID := update.Message.From.ID

	t.setState(tgID, UserState{
		Command:   search,
		Timestamp: time.Now(),
	})

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, SearchMessage)

	_, err := t.bot.Send(msg)
	if err != nil {
		logger.Error("Error sending message from telegram ID", err, "ID", tgID)

		return
	}

	return
}

func (t *TGHandler) handleSearchMessage(ctx context.Context, update tgbotapi.Update) {
	logger.Info("Received search request from Telegram", "User ID", update.Message.From.ID, "Request", update.Message.Text)

	tgID := update.Message.From.ID
	userQuery := update.Message.Text
	tgName := update.Message.From.UserName

	status, err := t.userUseCase.CheckOrRequestAccess(ctx, tgID, tgName)
	if err != nil {
		logger.Error("Error checking or requesting access for telegram ID", err, "ID", tgID)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при проверке доступа. Попробуйте позже.")
		t.bot.Send(msg)

		return
	}
	if status != repository.Granted {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Нет доступа к меню. Зарегистрируйтесь или дождитесь одобрения.")
		t.bot.Send(msg)

		return
	}

	//Проверка длины поискового запроса
	if len(userQuery) > 30 {
		logger.Warn("Search query is too long", "User ID", tgID, "Query length", len(userQuery))
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Максимальная длина запроса - 30 символов.")
		_, sendErr := t.bot.Send(msg)
		if sendErr != nil {
			logger.Error("Telegram bot error, Error sending search error message from telegram ID", sendErr, "tgID", tgID)
		}
		t.cleanState(tgID)

		return
	}

	t.cleanState(tgID)

	searchResults, err := t.searchUseCase.Search(ctx, userQuery)
	if err != nil {
		logger.Error("Error performing search for Telegram ID", err, "tgID", tgID)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла ошибка при поиске. Попробуйте позже.")
		_, sendErr := t.bot.Send(msg)
		if sendErr != nil {
			logger.Error("Error sending search error message from telegram ID", sendErr, "tgID", tgID)
		}

		return
	}

	searchResultsMessage := formatSearchResults(searchResults)

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, SearchResultMessage)
	msg.Text += searchResultsMessage

	_, err = t.bot.Send(msg)
	if err != nil {
		logger.Error("Failed to send Telegram message", err, "Telegram_ID", tgID)

		return
	}

	t.sendMenuInlineAfterSearch(ctx, update.Message.Chat.ID, searchResults)

	return
}

func (t *TGHandler) sendMenuInlineAfterSearch(ctx context.Context, chatID int64, searchResults []*domain.MenuItem) {
	if len(searchResults) != 0 {
		kb, err := t.buildFoundMenuInlineKeyboard(ctx, searchResults)
		if err != nil || len(kb.InlineKeyboard) == 0 {
			return
		}

		msg := tgbotapi.NewMessage(chatID, "Быстрый переход по найденым разделам меню:")
		msg.ReplyMarkup = kb
		t.bot.Send(msg)
		return
	}

	kb, err := t.buildTopMenuInlineKeyboard(ctx)
	if err != nil || len(kb.InlineKeyboard) == 0 {
		return
	}

	msg := tgbotapi.NewMessage(chatID, "Быстрый переход по основным разделам меню:")
	msg.ReplyMarkup = kb
	t.bot.Send(msg)
}

func formatSearchResults(results []*domain.MenuItem) string {
	var sb strings.Builder

	if len(results) == 0 {
		sb.WriteString("По вашему запросу ничего не найдено.")
		return sb.String()
	}

	for _, item := range results {
		if item == nil {
			logger.Warn("Found menu item equal to nil")
			continue
		}

		sb.WriteString("\n\n* ")
		sb.WriteString(item.Title)

		if item.Description != "" {
			sb.WriteString("\n  ")
			sb.WriteString(item.Description)
		}

		if item.Link != "" {
			sb.WriteString("\n  Ссылка: ")
			sb.WriteString(item.Link)
		}

		if len(item.Tags) > 0 {
			sb.WriteString("\n  Теги: ")
			sb.WriteString(strings.Join(item.Tags, ", "))
		}
	}

	return sb.String()
}
