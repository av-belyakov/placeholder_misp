package mispapi_test

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"

	"github.com/av-belyakov/objectsmispformat"
	"github.com/av-belyakov/placeholder_misp/v2/internal/mispapi"
)

func TestUpdateEvent(t *testing.T) {
	const MISP_Event_Id = "144927"
	//загружаем ключи и пароли
	if err := godotenv.Load("../../.env"); err != nil {
		t.Log(err)
	}

	/*
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill, syscall.SIGINT)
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
	*/

	api, err := mispapi.NewMispRequest(
		mispapi.WithHost(os.Getenv("GO_PHMISP_MHOST")),
		mispapi.WithUserAuthKey(os.Getenv("GO_PHMISP_MAUTH")),
		mispapi.WithMasterAuthKey(os.Getenv("GO_PHMISP_MAUTH")),
	)
	if err != nil {
		log.Fatalln("error initialization module 'mispapi':", err)
	}

	var oldEvent mispapi.EventMISP

	fmt.Printf("time unix %d\n", time.Now().Unix())
	fmt.Printf("time unix milli %d\n", time.Now().UnixMilli())
	fmt.Printf("time unix micro %d\n", time.Now().UnixMicro())

	t.Run("Запрос события MISP", func(t *testing.T) {
		statusCode, rawResponse, err := api.GetEvent_ForTest(t.Context(), MISP_Event_Id)
		assert.NoError(t, err)
		assert.Equal(t, statusCode, http.StatusOK)

		err = json.Unmarshal(rawResponse, &oldEvent)
		assert.NoError(t, err)

		fmt.Printf("Event ID:'%s', UUID:'%s'\n", oldEvent.Event.Id, oldEvent.Event.UUID)
	})

	t.Run("Обновление события MISP", func(t *testing.T) {
		updateEvent := objectsmispformat.EventsMispFormat{
			OrgId:        oldEvent.Event.OrgId,
			OrgcId:       oldEvent.Event.OrgcId,
			Info:         oldEvent.Event.Info,
			Uuid:         oldEvent.Event.UUID, // ВАЖНЫЙ ПАРАМЕТР, нужен именно UUID уже существующего события
			Date:         oldEvent.Event.Date,
			Analysis:     oldEvent.Event.Analysis,
			Distribution: "3",
			//Distribution:   oldEvent.Event.Distribution,
			AttributeCount: oldEvent.Event.AttributeCount,
			SharingGroupId: oldEvent.Event.SharingGroupId,
			ThreatLevelId:  "3", // Low
			//oldEvent.Event.ThreatLevelId,
			//Timestamp:          data.Data.Event.Timestamp, // ВАЖНЫЙ ПАРАМЕТР, если это значение меньше значения в MISP событие не будет обновлено
			Timestamp:        fmt.Sprintf("%d", time.Now().Unix()), // ВАЖНЫЙ ПАРАМЕТР, если это значение меньше значения в MISP событие не будет обновлено
			PublishTimestamp: oldEvent.Event.PublishTimestamp,
			//SightingTimestamp:  oldEvent.Event.SightingTimestamp,
			ExtendsUuid:        oldEvent.Event.ExtendsUUID,
			EventCreatorEmail:  oldEvent.Event.EventCreatorEmail,
			Published:          oldEvent.Event.Published,
			ProposalEmailLock:  oldEvent.Event.ProposalEmailLock,
			Locked:             oldEvent.Event.Locked,
			DisableCorrelation: oldEvent.Event.DisableCorrelation,
		}

		// обновляем существующее событие
		statusCode, rawResponse, err := api.EditEvent_ForTest(t.Context(), MISP_Event_Id, updateEvent)
		assert.NoError(t, err)
		assert.Equal(t, statusCode, http.StatusOK)

		fmt.Println("Выполнено обновление", string(rawResponse))
	})

	t.Cleanup(func() {
		os.Unsetenv("GO_PHMISP_MHOST")
		os.Unsetenv("GO_PHMISP_MAUTH")
	})
}
