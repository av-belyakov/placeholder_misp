package coremodule

import "fmt"

// wrapperSetAnyThreatLevelId это обёртка для свойства eventsMisp.SetAnyThreatLevelId
// которое устанавливает значение для ThreatLevelId
// из TheHive для threat_level_id за основу берутся данные за
// поля event.object.severity
// однако надо обратить внимание на то что параметры у MISP и TheHive
// кординально отличаются в противоположную сторону, так параметры MISP
// 1 - High
// 2 - Medium
// 3 - Low
// 4 - Undefined
// а параметры TheHive
// 1 - (L) Low
// 2 - (M) Medium
// 3 - (H) High
// 4 - С - не понятно что это означает
// по этому при добавлении значения поля event.object.severity в threat_level_id
// нужно вносить некоторые коррективы
func wrapperSetAnyThreatLevelId(f func(a any, num int)) func(a any, num int) {
	return func(a any, num int) {
		levelId := "4"
		if value, ok := a.(string); ok {
			levelId = value
		}

		if value, ok := a.(float64); ok {
			levelId = fmt.Sprint(value)
		}

		fmt.Println("------- func 'wrapperSetAnyThreatLevelId', BEFORE levelId", levelId)

		switch levelId {
		case "1":
			levelId = "3"

		case "3":
			levelId = "1"
		}

		fmt.Println("------- func 'wrapperSetAnyThreatLevelId', AFTER levelId", levelId)

		f(levelId, num)
	}
}
