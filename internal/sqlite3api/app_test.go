package sqlite3api_test

import (
	"context"
	"fmt"
	"log"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/av-belyakov/placeholder_misp/v2/interfaces"
	"github.com/av-belyakov/placeholder_misp/v2/internal/sqlite3api"
	"github.com/av-belyakov/placeholder_misp/v2/test/helpers"
)

func TestSqlite3Api(t *testing.T) {
	ctx, cancel := context.WithCancel(context.TODO())

	logging := helpers.NewLogging()
	go func(ctx context.Context, l interfaces.Logger) {
		for {
			select {
			case <-ctx.Done():
				return

			case msg := <-l.GetChan():
				fmt.Println("LOG:", msg)

				if msg.GetType() == "error" {
					log.Fatal(msg.GetMessage())
				}

			}
		}
	}(ctx, logging)

	module, err := sqlite3api.New(ctx, "../../sqlite3/sqlite3.db", logging)
	if err != nil {
		log.Fatalln(err)
	}

	t.Run("Тест 1. Получаем существующую запись", func(t *testing.T) {
		chRes := make(chan sqlite3api.Response)

		module.SendData(sqlite3api.Request{
			Command:    "search caseId",
			ChResponse: chRes,
			Payload:    []byte("4478:rcmkha"),
		})

		msg := <-chRes

		fmt.Println("--- msg.Payload:", string(msg.Payload))

		eventId := string(msg.Payload)
		assert.Equal(t, eventId, "10936")
	})

	t.Run("Тест 2. Добавляем информацию если её нет", func(t *testing.T) {
		//добавляем информацию
		module.SendData(sqlite3api.Request{
			Command:    "set case id",
			ChResponse: make(chan sqlite3api.Response),
			Payload:    []byte("999999:989898"),
		})

		//проверяем её наличие
		chRes := make(chan sqlite3api.Response)
		module.SendData(sqlite3api.Request{
			Command:    "search caseId",
			ChResponse: chRes,
			Payload:    []byte("999999"),
		})

		msg := <-chRes
		eventId := string(msg.Payload)
		assert.Equal(t, eventId, "989898")
	})

	t.Run("Тест 3. Обновляем существующую информацию", func(t *testing.T) {
		// обновляем информацию
		module.SendData(sqlite3api.Request{
			Command:    "set case id",
			ChResponse: make(chan sqlite3api.Response),
			Payload:    []byte("999999:898989"),
		})

		//проверяем результат
		chRes := make(chan sqlite3api.Response)
		module.SendData(sqlite3api.Request{
			Command:    "search caseId",
			ChResponse: chRes,
			Payload:    []byte("999999"),
		})

		msg := <-chRes
		eventId := string(msg.Payload)
		assert.Equal(t, eventId, "898989")
	})

	t.Run("Тест 4. Удаляем существующую информацию", func(t *testing.T) {
		// удаляем информацию
		module.SendData(sqlite3api.Request{
			Command:    "delete case id",
			ChResponse: make(chan sqlite3api.Response),
			Payload:    []byte("999999"),
		})

		//проверяем наличие
		chRes := make(chan sqlite3api.Response)
		module.SendData(sqlite3api.Request{
			Command:    "search caseId",
			ChResponse: chRes,
			Payload:    []byte("999999"),
		})

		msg := <-chRes
		eventId := string(msg.Payload)
		assert.Equal(t, eventId, "0")
	})

	t.Cleanup(func() {
		cancel()
	})
}
