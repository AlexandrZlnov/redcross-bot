package telegram

import (
	"context"
	"fmt"
	"strings"
	"time"

	"rrc-bot/internal/audit/domain"
	"rrc-bot/internal/logger"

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
		logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

		return
	}

	return
}

func (t *TGHandler) handleSearchMessage(ctx context.Context, update tgbotapi.Update) {
	logger.Info("Received search request from Telegram", "User ID", update.Message.From.ID, "Request", update.Message.Text)

	tgID := update.Message.From.ID
	userQuery := update.Message.Text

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
			logger.Error("Telegram bot error: %v, Error sending search error message from telegram ID", sendErr, "tgID", tgID)
		}
		return
	}

	searchResultsMessage := formatSearchResults(searchResults)

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, SearchResultMessage)
	msg.Text += (searchResultsMessage)

	_, err = t.bot.Send(msg)
	if err != nil {
		logger.Error("Failed to send Telegram message", err, "Telegram_ID", tgID)

		return
	}

	return
}

func formatSearchResults(results []*domain.MenuItem) string {
	var searchResultsMessage string
	if len(results) == 0 {
		searchResultsMessage = "По вашему запросу ничего не найдено."
	} else {
		for _, item := range results {
			if item == nil {
				logger.Warn("Found menu item equal to nil")
				continue
			}
			searchResultsMessage += fmt.Sprintf("\n\n* %s", item.Title)
			if item.Description != "" {
				cleanedDescription := item.Description
				searchResultsMessage += fmt.Sprintf("\n  %s", cleanedDescription)
			}
			if item.Link != "" {
				cleanedLink := item.Link
				searchResultsMessage += fmt.Sprintf("\n  [Ссылка](%s)", cleanedLink)
			}
			if len(item.Tags) > 0 {
				searchResultsMessage += fmt.Sprintf("\n  Теги: %s", strings.Join(item.Tags, ", "))
			}
		}
	}
	return searchResultsMessage
}
