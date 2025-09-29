package telegram

import (
	"context"
	"fmt"
	"strconv"
	"time"

	auditDomain "rrc-bot/internal/audit/domain"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/menu/domain"
	"rrc-bot/internal/user/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
)

func (t *TGHandler) handleMenu(ctx context.Context, update tgbotapi.Update) {
	tgID := update.Message.From.ID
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

	if t.menuUseCase == nil {
		logger.Info("menuUseCase is nil in handleMenu, skipping execution")
		return
	}

	topBlocks, err := t.menuUseCase.GetTopLevel(ctx)

	if err != nil {
		logger.Error("Error getting menu blocks", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка при получении меню. Попробуйте позже.")
		t.bot.Send(msg)

		return
	}

	if len(topBlocks) == 0 {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Меню пока пусто.")
		t.bot.Send(msg)

		return
	}

	var rows [][]tgbotapi.KeyboardButton
	var row []tgbotapi.KeyboardButton
	for _, b := range topBlocks {
		if b.Title == nil {
			continue
		}
		row = append(row, tgbotapi.NewKeyboardButton(*b.Title))
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	keyboard := tgbotapi.NewReplyKeyboard(rows...)

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите раздел меню:")
	msg.ReplyMarkup = keyboard
	_, err = t.bot.Send(msg)
	if err != nil {
		logger.Error("Error sending menu message", err)
	}

	t.setState(tgID, UserState{
		Command:   menu,
		Timestamp: time.Now(),
	})
}

// handleMenuSection покажет подменю раздела или его контент, если дочерних блоков нет
func (t *TGHandler) handleMenuSection(ctx context.Context, update tgbotapi.Update) {
	sectionTitle := update.Message.Text

	// Найдём выбранный раздел
	topBlocks, err := t.menuUseCase.GetAll(ctx)
	if err != nil {
		logger.Error("Error getting top level blocks", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка загрузки меню")
		t.bot.Send(msg)
		return
	}

	var target *domain.Block
	for _, b := range topBlocks {
		if b != nil && b.Title != nil && *b.Title == sectionTitle {
			target = b
			break
		}
	}
	if target == nil {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Раздел меню не найден")
		t.bot.Send(msg)
		return
	}

	children, err := t.menuUseCase.Get(ctx, target.ID)
	if err != nil {
		logger.Error("Error getting children blocks", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка загрузки подменю")
		t.bot.Send(msg)
		return
	}

	if len(children) > 0 {
		// Показать подменю
		t.showSubmenuReply(update.Message.Chat.ID, children)
		return
	}

	// Дочерних нет — показать контент
	content, err := t.menuUseCase.GetBlockContent(ctx, target.ID)
	if err != nil {
		logger.Error("Error getting block content", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка загрузки содержимого")
		t.bot.Send(msg)
		return
	}

	if sectionTitle == "Оценка адаптации (опросы, обратная связь)" {
		row := tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton("◀ Назад"))
		keyboard := tgbotapi.NewReplyKeyboard(row)
		keyboard.ResizeKeyboard = true

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Оцените вашу адаптацию от 1 до 5")
		msg.ReplyMarkup = keyboard
		msg.ReplyMarkup = getStarsKeyboard(0)
		_, err = t.bot.Send(msg)
		if err != nil {

		}

		return
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, content)
	backBtn := tgbotapi.NewKeyboardButton("◀ Назад")
	keyboard := tgbotapi.NewReplyKeyboard(tgbotapi.NewKeyboardButtonRow(backBtn))
	keyboard.ResizeKeyboard = true
	msg.ReplyMarkup = keyboard
	_, _ = t.bot.Send(msg)
}

// getStarsKeyboard возвращает Inline клавиатуру, содержащую 5 кнопок с оценками от 1 до 5.
// будут отображаться как "⭐" в соответствии с оценкой, а остальные - как "☆".
func getStarsKeyboard(rating int) tgbotapi.InlineKeyboardMarkup {
	var row []tgbotapi.InlineKeyboardButton

	for i := 1; i <= 5; i++ {
		star := "☆"
		if i <= rating {
			star = "⭐"
		}
		btn := tgbotapi.NewInlineKeyboardButtonData(star, strconv.Itoa(i))
		row = append(row, btn)
	}

	return tgbotapi.NewInlineKeyboardMarkup(row)
}

// showSubmenuReply строит reply‑клавиатуру из дочерних разделов (по 2 в ряд) и кнопку Назад
func (t *TGHandler) showSubmenuReply(chatID int64, blocks []*domain.Block) {
	var rows [][]tgbotapi.KeyboardButton
	var row []tgbotapi.KeyboardButton

	for _, b := range blocks {
		if b == nil || b.Title == nil {
			continue
		}
		row = append(row, tgbotapi.NewKeyboardButton(*b.Title))
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}

	// кнопка Назад
	rows = append(rows, []tgbotapi.KeyboardButton{tgbotapi.NewKeyboardButton("◀ Назад")})

	keyboard := tgbotapi.NewReplyKeyboard(rows...)
	keyboard.ResizeKeyboard = true
	msg := tgbotapi.NewMessage(chatID, "Выбери подраздел:")
	msg.ReplyMarkup = keyboard
	_, _ = t.bot.Send(msg)
}

// handleMenuBack возвращает пользователя к главному меню
func (t *TGHandler) handleMenuBack(ctx context.Context, update tgbotapi.Update) {
	t.handleMenu(ctx, update)
}

// isMenuSection проверяет, что текст соответствует названию раздела
func (t *TGHandler) isMenuSection(text string) bool {
	ctx := context.Background()
	topBlocks, err := t.menuUseCase.GetAll(ctx)
	if err != nil {
		logger.Error("Error getting top level blocks for menu section check", err)
		return false
	}
	for _, b := range topBlocks {
		if b != nil && b.Title != nil && *b.Title == text {
			return true
		}
	}
	return false
}

func (t *TGHandler) buildTopMenuInlineKeyboard(ctx context.Context) (tgbotapi.InlineKeyboardMarkup, error) {
	blocks, err := t.menuUseCase.GetTopLevel(ctx)
	if err != nil || len(blocks) == 0 {
		return tgbotapi.InlineKeyboardMarkup{}, err
	}

	var rows [][]tgbotapi.InlineKeyboardButton
	var row []tgbotapi.InlineKeyboardButton

	for _, b := range blocks {
		if b == nil || b.Title == nil {
			continue
		}
		title := *b.Title
		cb := fmt.Sprintf("%s%s%s", menuBlockPrefix, splitter, b.ID.String())
		btn := tgbotapi.NewInlineKeyboardButtonData(title, cb)

		row = append(row, btn)
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}

	return tgbotapi.NewInlineKeyboardMarkup(rows...), nil
}

// showBlockByID — единая точка показа либо подменю, либо контента по ID блока.
func (t *TGHandler) showBlockByID(ctx context.Context, chatID int64, id uuid.UUID) {
	// Пробуем получить детей: если есть — показываем подменю.
	children, err := t.menuUseCase.Get(ctx, id)
	if err == nil && len(children) > 0 {
		t.showSubmenuReply(chatID, children)
		return
	}

	// Детей нет — показываем контент.
	content, err := t.menuUseCase.GetBlockContent(ctx, id)
	if err != nil || content == "" {
		msg := tgbotapi.NewMessage(chatID, "Контент раздела временно недоступен")
		t.bot.Send(msg)
		return
	}
	msg := tgbotapi.NewMessage(chatID, content)
	t.bot.Send(msg)
}

func (t *TGHandler) buildFoundMenuInlineKeyboard(ctx context.Context, searchResults []*auditDomain.MenuItem) (tgbotapi.InlineKeyboardMarkup, error) {
	var rows [][]tgbotapi.InlineKeyboardButton
	var row []tgbotapi.InlineKeyboardButton

	for _, searchResult := range searchResults {

		searchResultUUID, err := uuid.Parse(searchResult.ID)
		if err != nil {
			logger.Error("Invalid UUID:", err)
		}

		block, err := t.menuUseCase.GetBlockByID(ctx, searchResultUUID)
		if err != nil || len(*block.Title) == 0 {
			return tgbotapi.InlineKeyboardMarkup{}, err
		}

		title := *block.Title
		cb := fmt.Sprintf("%s%s%s", menuBlockPrefix, splitter, block.ID.String())
		btn := tgbotapi.NewInlineKeyboardButtonData(title, cb)

		row = append(row, btn)
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}

	return tgbotapi.NewInlineKeyboardMarkup(rows...), nil
}
