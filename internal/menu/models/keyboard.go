package models

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func RegistrationMainBoard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(Feedback),
			tgbotapi.NewKeyboardButton(Search),
		),
	)
}
