package sqlite3api_test

import (
	"context"
	"log"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/av-belyakov/simplelogger"

	"github.com/av-belyakov/placeholder_misp/v2/constants"
	"github.com/av-belyakov/placeholder_misp/v2/interfaces"
	"github.com/av-belyakov/placeholder_misp/v2/internal/logginghandler"
	"github.com/av-belyakov/placeholder_misp/v2/internal/sqlite3api"
)

const (
	Source_Name = "test-source"
)

func TestMethods(t *testing.T) {
	caseId := 710001
	eventId := 112233

	ctx := t.Context()

	simpleLogger, err := simplelogger.NewSimpleLogger(context.Background(), constants.Root_Dir, []simplelogger.Options{})
	if err != nil {
		log.Fatalln(err)
	}

	chZabbix := make(chan interfaces.Messager)
	logging := logginghandler.New(simpleLogger, chZabbix)

	go func(ctx context.Context, log *logginghandler.LoggingChan) {
		for {
			select {
			case <-ctx.Done():
				return

			case msg := <-log.GetChan():
				t.Log("Log message:", msg)

			}
		}
	}(ctx, logging)

	module, err := sqlite3api.New(ctx, "../../sqlite3/sqlite3.db", logging)
	assert.NoError(t, err)

	t.Run("Типовые операции", func(t *testing.T) {
		t.Run("Поиск записи которой не должно быть", func(t *testing.T) {
			eventIds, err := module.SearchCaseId(ctx, Source_Name, caseId)
			assert.NoError(t, err)
			assert.Equal(t, len(eventIds), 0)
		})

		t.Run("Добавление новой записи", func(t *testing.T) {
			// добавление
			err = module.CreateCaseId(ctx, sqlite3api.PlaceholderMisp{
				CaseId:  caseId,
				EventId: eventId,
				Source:  Source_Name,
			})
			assert.NoError(t, err)
		})

		t.Run("Обновление существующей записи", func(t *testing.T) {
			newEventId := 6712
			err = module.UpdateCaseId(ctx, Source_Name, caseId, newEventId)
			assert.NoError(t, err)

			eventIds, err := module.SearchCaseId(ctx, Source_Name, caseId)
			assert.NoError(t, err)
			assert.NotEmpty(t, eventIds)
			assert.Equal(t, eventIds[0], newEventId)
		})

		t.Run("Удаляем запись", func(t *testing.T) {
			err := module.DeleteCaseId(ctx, caseId, Source_Name)
			assert.NoError(t, err)

			eventIds, err := module.SearchCaseId(ctx, Source_Name, caseId)
			assert.NoError(t, err)
			assert.Equal(t, len(eventIds), 0)
		})
	})

}
