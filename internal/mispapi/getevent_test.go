package mispapi_test

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"net/http"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"

	"github.com/av-belyakov/placeholder_misp/v2/internal/mispapi"
)

const MISP_Event_Id = "144916"

func TestGetEvent(t *testing.T) {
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

	t.Run("Запрос события MISP", func(t *testing.T) {
		statusCode, rawResponse, err := api.GetEvent_ForTest(t.Context(), MISP_Event_Id)
		assert.NoError(t, err)
		assert.Equal(t, statusCode, http.StatusOK)

		//		fmt.Printf("Response:'%s'\n", string(rawResponse))

		data := struct {
			Event struct {
				Id   string `json:"id"`
				UUID string `json:"uuid"`
			} `json:"Event"`
		}{}

		err = json.Unmarshal(rawResponse, &data)
		assert.NoError(t, err)

		fmt.Printf("Event ID:'%s', UUID:'%s'\n", data.Event.Id, data.Event.UUID)
	})

	t.Cleanup(func() {
		os.Unsetenv("GO_PHMISP_MHOST")
		os.Unsetenv("GO_PHMISP_MAUTH")
	})
}
