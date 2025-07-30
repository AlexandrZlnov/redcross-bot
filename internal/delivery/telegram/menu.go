package telegram

import (
	"context"
	"time"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (t *TGHandler) handleMenu(ctx context.Context, update tgbotapi.Update) {
	tgID := update.Message.From.ID
	tgName := update.Message.From.UserName

	status, err := t.userUseCase.CheckOrRequestAccess(ctx, tgID, tgName)
	if err != nil {
		logger.Error("Telegram bot error", err, "Error checking or requesting access for telegram ID", tgID)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при проверке доступа. Попробуйте позже.")
		t.bot.Send(msg)

		return
	}
	if status != repository.Granted {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Нет доступа к меню. Зарегистрируйтесь или дождитесь одобрения.")
		t.bot.Send(msg)

		return
	}

	blocks, err := t.menuUseCase.GetTopLevel(ctx)
	if err != nil {
		logger.Error("Telegram bot error", err, "Error getting menu blocks")
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при получении меню. Попробуйте позже.")
		t.bot.Send(msg)

		return
	}

	var topBlocks []string
	for _, b := range blocks {
		topBlocks = append(topBlocks, *b.Title)
	}

	if len(topBlocks) == 0 {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Меню пока пусто.")
		t.bot.Send(msg)

		return
	}

	var rows [][]tgbotapi.KeyboardButton
	for _, title := range topBlocks {
		rows = append(rows, tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton(title)))
	}
	keyboard := tgbotapi.NewReplyKeyboard(rows...)

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите раздел меню:")
	msg.ReplyMarkup = keyboard
	_, err = t.bot.Send(msg)
	if err != nil {
		logger.Error("Telegram bot error: %v", err, "Error sending menu message")
	}

	t.setState(tgID, UserState{
		Command:   menu,
		Timestamp: time.Now(),
	})
}
