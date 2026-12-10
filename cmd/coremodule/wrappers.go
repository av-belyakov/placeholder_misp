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
//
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

		fmt.Printf("==== func 'wrapperSetAnyThreatLevelId', TheHive levelId:'%s'\n", levelId)

		switch levelId {
		case "1":
			levelId = "3"

		case "3":
			levelId = "1"
		}

		fmt.Printf("==== func 'wrapperSetAnyThreatLevelId', MISP levelId:'%s'\n", levelId)

		f(levelId, num)
	}
}

// wrapperSetAnyDistribution это обёртка для свойства eventsMisp.SetAnyDistribution
// которое устанавливает значение для Distribution
// из TheHive для distribution за основу берутся данные за
// поля event.object.tlp
// однако надо обратить внимание на то что параметры у MISP и TheHive
// кординально отличаются в противоположную сторону, так параметры MISP
// 0 - Your organization only
// 1 - This community only
// 2 - Connected communities
// 3 - All communities
// 4 - Sharing group
// 5 - Inherit Event
//
// а параметры TheHive
// TheHive
// 0 - WHITE
// 1 - GREEN
// 2 - AMBER
// 3 - RED
func wrapperSetAnyDistribution(f func(a any, num int)) func(a any, num int) {
	return func(a any, num int) {
		levelId := "5"
		if value, ok := a.(string); ok {
			levelId = value
		}

		if value, ok := a.(float64); ok {
			levelId = fmt.Sprint(value)
		}

		fmt.Printf("==== func 'wrapperSetAnyDistribution', TheHive levelId:'%s'\n", levelId)

		switch levelId {
		// White
		case "0":
			levelId = "3" // All communities
		// Green
		case "1":
			levelId = "2" // Connected communities
		// Amber
		case "2":
			levelId = "1" // This community only
		// Red
		case "3":
			levelId = "0" // Your organization only
		}

		fmt.Printf("==== func 'wrapperSetAnyDistribution', MISP levelId:'%s'\n", levelId)

		f(levelId, num)
	}
}

// wrapperSetAnyDistribution это обёртка для свойства eventsMisp.SetAnyDistribution
// которое устанавливает значение для Distribution
// из TheHive для distribution за основу берутся данные за
// поля event.object.tlp
// однако надо обратить внимание на то что параметры у MISP и TheHive
// кординально отличаются в противоположную сторону, так параметры MISP
// 0 - Your organization only
// 1 - This community only
// 2 - Connected communities
// 3 - All communities
// 4 - Sharing group
// 5 - Inherit Event
//
// а параметры TheHive
// TheHive
// 0 - WHITE
// 1 - GREEN
// 2 - AMBER
// 3 - RED
func wrapperSetAnyDistribution(f func(a any, num int)) func(a any, num int) {
	return func(a any, num int) {
		levelId := "5"
		if value, ok := a.(string); ok {
			levelId = value
		}

		if value, ok := a.(float64); ok {
			levelId = fmt.Sprint(value)
		}

		fmt.Printf("==== func 'wrapperSetAnyDistribution', TheHive levelId:'%s'\n", levelId)

		switch levelId {
		// White
		case "0":
			levelId = "3" // All communities
		// Green
		case "1":
			levelId = "2" // Connected communities
		// Amber
		case "2":
			levelId = "1" // This community only
		// Red
		case "3":
			levelId = "0" // Your organization only
		}

		fmt.Printf("==== func 'wrapperSetAnyDistribution', MISP levelId:'%s'\n", levelId)

		f(levelId, num)
	}
}
