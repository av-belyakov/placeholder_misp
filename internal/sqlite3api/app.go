package sqlite3api

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/av-belyakov/placeholder_misp/v2/interfaces"
	"github.com/av-belyakov/placeholder_misp/v2/internal/supportingfunctions"
)

var indexes []struct {
	Name string
	SQL  string
}

// New инициализирует новый модуль взаимодействия с Sqlite3 API
func New(ctx context.Context, pathToDataBase string, logging interfaces.Logger) (*ApiSqlite3Module, error) {
	module := &ApiSqlite3Module{
		logger:    logging,
		chRequest: make(chan Request)}

	if pathToDataBase == "" {
		return module, supportingfunctions.CustomError(errors.New("module Sqlite3api - the pathDb parameter must not be empty"))
	}

	client, err := gorm.Open(sqlite.Open(pathToDataBase), &gorm.Config{})
	if err != nil {
		return module, supportingfunctions.CustomError(fmt.Errorf("module Sqlite3api - %w", err))
	}

	module.pathSqlite3Db = pathToDataBase
	module.db = client

	// миграция структуры таблицы из структуры (если таблица создаётся впервые)
	if err := module.db.AutoMigrate(&PlaceholderMisp{}); err != nil {
		return module, err
	}

	// создание составного индекса
	res := module.db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_case_event ON placeholder_misp (caseId, source)`)
	if res.Error != nil {
		return module, err
	}

	// проверка наличия индекса
	module.db.Raw(`
	SELECT name, sql 
	FROM sqlite_master 
	WHERE type='index' AND tbl_name='placeholder_misp'
	`).Scan(&indexes)

	for _, idx := range indexes {
		logging.Send("info", fmt.Sprintf("sqlite3api - the table `placeholder_misp` has an index named `%s`", idx.Name))
	}

	fmt.Println(1111)

	module.route(ctx)

	fmt.Println(2222)

	go func(ctx context.Context, m *ApiSqlite3Module) {
		<-ctx.Done()
	}(ctx, module)

	return module, nil
}

func (module *ApiSqlite3Module) route(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return

			case data := <-module.GetChRequest():
				switch data.Command {
				case "search caseId":
					tmp := strings.Split(string(data.Payload), ":")
					if len(tmp) < 2 {
						module.logger.Send("error", supportingfunctions.CustomError(errors.New("incorrect number of accepted parameters for the search query")).Error())

						continue
					}

					source := tmp[1]

					caseId, err := strconv.Atoi(tmp[0])
					if err != nil {
						data.ChResponse <- Response{Error: err}
						module.logger.Send("error", supportingfunctions.CustomError(err).Error())

						continue
					}

					res, err := module.SearchCaseId(ctx, source, caseId)
					if err != nil {
						data.ChResponse <- Response{Error: err}
						module.logger.Send("error", supportingfunctions.CustomError(err).Error())

						continue
					}

					var eventId int
					if len(res) > 0 {
						eventId = res[0]
					}

					data.ChResponse <- Response{Payload: fmt.Append(nil, eventId)}

				case "set case id":
					tmp := strings.Split(string(data.Payload), ":")
					if len(tmp) < 3 {
						module.logger.Send("error", supportingfunctions.CustomError(errors.New("it is not possible to split a string")).Error())

						continue
					}

					caseId, err := strconv.Atoi(tmp[0])
					if err != nil {
						module.logger.Send("error", supportingfunctions.CustomError(err).Error())

						continue
					}

					eventId, err := strconv.Atoi(tmp[1])
					if err != nil {
						module.logger.Send("error", supportingfunctions.CustomError(err).Error())

						continue
					}

					source := tmp[2]
					eventIds, err := module.SearchCaseId(ctx, source, caseId)
					if err != nil {
						module.logger.Send("error", supportingfunctions.CustomError(err).Error())

						continue
					}

					if len(eventIds) > 0 {
						if err = module.DeleteCaseId(ctx, caseId, source); err != nil {
							module.logger.Send("error", supportingfunctions.CustomError(err).Error())

							continue
						}
					}

					if err = module.CreateCaseId(
						ctx,
						PlaceholderMisp{
							CaseId:  caseId,
							EventId: eventId,
							Source:  source,
						}); err != nil {
						module.logger.Send("error", supportingfunctions.CustomError(err).Error())
					}
					//if err = module.UpdateCaseId(ctx, , caseId, eventId); err != nil {
					//	module.logger.Send("warning", supportingfunctions.CustomError(err).Error())
					//}

					/*
						case "delete case id":
							fmt.Println("333333")

							str := string(data.Payload)
							caseId, err := strconv.Atoi(str)
							if err != nil {
								module.logger.Send("error", supportingfunctions.CustomError(err).Error())

								continue
							}

							if err := module.DeleteCaseId(ctx, caseId); err != nil {
								module.logger.Send("error", supportingfunctions.CustomError(err).Error())
							}
					*/
				}
			}
		}
	}()
}
