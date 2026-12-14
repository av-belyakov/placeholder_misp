package sqlite3api

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// GetChRequest канал для запросов к модулю
func (module *ApiSqlite3Module) GetChRequest() <-chan Request {
	return module.chRequest
}

// SendData передача данных в модуль
func (module *ApiSqlite3Module) SendData(req Request) {
	module.chRequest <- req
}

// SearchCaseId поиск информации по caseId
func (module *ApiSqlite3Module) SearchCaseId(ctx context.Context, source string, caseId int) (result []int, err error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	eventIds := []int{}
	res := module.db.WithContext(ctx).
		Table("placeholder_misp").
		Select("eventId").
		Where("caseId=? AND source=?", caseId, source).
		Find(&eventIds)
	if res.Error != nil && !errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return eventIds, res.Error
	}

	return eventIds, nil
}

// CreateCaseId обнавляет содержимое таблицы по caseId, если caseId не найдено, добавляет
func (module *ApiSqlite3Module) CreateCaseId(ctx context.Context, pcm PlaceholderMisp) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	res := module.db.WithContext(ctx).
		Table("placeholder_misp").
		Omit("id", "created_at", "updated_at", "deleted_at"). // не учитывать эти, обязательные для gorm, поля так как используется уже существующая таблица
		//Select("caseId", "eventId", "source"). // вывести только эти поля
		Create(&pcm)

	if res.Error != nil {
		return res.Error
	}

	return nil
}

// UpdateCaseId обнавляет содержимое таблицы по caseId, если caseId не найдено, добавляет
func (module *ApiSqlite3Module) UpdateCaseId(ctx context.Context, source string, caseId, eventId int) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	res := module.db.WithContext(ctx).
		Table("placeholder_misp").
		Where("caseId=? AND source=?", caseId, source).
		Update("eventId", eventId)
	if res.Error != nil {
		return res.Error
	}

	return nil
}

// DeleteCaseId удаляет информацию по кейсу
func (module *ApiSqlite3Module) DeleteCaseId(ctx context.Context, caseId int, source string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	res := module.db.WithContext(ctx).
		Table("placeholder_misp").
		Where("caseId=? AND source=?", caseId, source).
		Delete(&PlaceholderMisp{})
	if res.Error != nil {
		return res.Error
	}

	return nil
}
