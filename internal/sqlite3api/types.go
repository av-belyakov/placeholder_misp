package sqlite3api

import (
	"gorm.io/gorm"

	"github.com/av-belyakov/placeholder_misp/v2/interfaces"
)

// ApiSqlite3Module модуль взаимодействия с БД
type ApiSqlite3Module struct {
	db            *gorm.DB          //дескриптор соединения с БД
	logger        interfaces.Logger //логирование событий
	pathSqlite3Db string            //путь к файлу с БД
	chRequest     chan Request      //канал для запросов к БД
}

// Request запрос к модулю
type Request struct {
	Payload    []byte
	Command    string
	ChResponse chan Response
}

// Response ответ от модуля
type Response struct {
	Payload []byte
	Error   error
}

type PlaceholderMisp struct {
	//gorm.Model
	DateTime string `gorm:"column:datetime"`
	//	Source   string `gorm:"column:source;primaryKey;uniqueIndex:idx_case_source"`
	//	CaseId   int    `gorm:"column:caseId;primaryKey;uniqueIndex:idx_case_source"`
	Source  string `gorm:"column:source"`
	CaseId  int    `gorm:"column:caseId"`
	EventId int    `gorm:"column:eventId"`
}

type Placeholders []PlaceholderMisp
