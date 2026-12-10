package coremodule

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/av-belyakov/objectsmispformat"
	"github.com/av-belyakov/placeholder_misp/v2/internal/mispapi"
	"github.com/av-belyakov/placeholder_misp/v2/internal/sqlite3api"
)

// Start создаёт набор объектов в формате MISP
func (g *GenerateObjectsFormatMISP) Start(chDecodeJSON <-chan ChanInputCreateMispFormat, taskId string) {
	go func() {
		var (
			maxCountObservables int
			seqNumObservable    int
			caseId              float64
			rootId              string
			userEmail           string
			caseSource          string
			patterIsNum         *regexp.Regexp = regexp.MustCompile(`^\d+$`)
		)

		//формируем шаблоны для заполнения
		eventsMisp := objectsmispformat.NewEventMisp()
		listObjectsMisp := objectsmispformat.NewListObjectsMispFormat(objectsmispformat.WithDistributionForObjects("1"))
		defer listObjectsMisp.CleanList()

		listAttributeTmp := objectsmispformat.NewListAttributeTmp(objectsmispformat.WithDistributionForAttribute("1"))
		defer listAttributeTmp.CleanAttribute()

		listAttributesMisp := objectsmispformat.NewListAttributesMispFormat()
		defer listAttributesMisp.CleanList()

		listEventObjectTags := objectsmispformat.NewListEventObjectTags()
		defer listEventObjectTags.CleanListTags()

		supportiveListExcludeRule := NewSupportiveListExcludeRuleTmp(g.listRule.GetRuleExclude())

		//вспомогательные обёртки
		wrapperThreatLevelId := wrapperSetAnyThreatLevelId(eventsMisp.SetAnyThreatLevelId)
		wrapperDistribution := wrapperSetAnyDistribution(eventsMisp.SetAnyDistribution)

		//это основной обработчик параметров входящего объекта
		listHandlerMisp := map[string][]func(any, int){
			//event -> events
			"event.object.title":     {eventsMisp.SetAnyInfo},
			"event.object.startDate": {eventsMisp.SetAnyTimestamp},
			"event.details.endDate":  {eventsMisp.SetAnyDate},
			"event.object.tlp": {
				wrapperDistribution, // приходится использовать обёртку так как есть есть расхождение в идентификаторах
			},
			"event.object.severity": {
				wrapperThreatLevelId, // приходится использовать обёртку так как есть есть расхождение в идентификаторах
			},
			"event.organisationId":   {eventsMisp.SetAnyOrgId},
			"event.object.updatedAt": {eventsMisp.SetAnySightingTimestamp},
			"event.object.owner":     {eventsMisp.SetAnyEventCreatorEmail},
			"event.object.customFields.class-attack.string": {func(i any, num int) {
				listEventObjectTags.SetTag(fmt.Sprintf("class-attack=\"%v\"", i))
			}},
			//observables -> attributes
			"observables._id": {
				listAttributesMisp.SetAnyObjectId,
				listObjectsMisp.SetValueId,
			},
			"observables.data": {listAttributesMisp.SetAnyValue},
			"observables.dataType": {
				listObjectsMisp.SetValueName,
				//здесь выполняем автоподстановку значений для полей Type и Category объекта
				//AttributesMisp на основе некоторой логики, а так же уже предустановленных
				//значений, при этом значения, заданные пользователем для этих полей, обрабатываются
				//отдельно и хранятся в listTags, а после закрытия канала совмещаются с
				//объектами AttributesMisp и следовательно перезаписывают значения выполненные
				//через автоподстановку
				listAttributesMisp.HandlingAnyDataType,
			},
			"observables._createdAt": {listAttributesMisp.SetAnyTimestamp},
			"observables.message": {
				listAttributesMisp.SetAnyComment,
				listObjectsMisp.SetValueDescription,
				listObjectsMisp.SetValueComment,
			},
			"observables.startDate": {
				listAttributesMisp.SetAnyFirstSeen,
				listObjectsMisp.SetValueFirstSeen,
				listObjectsMisp.SetValueTimestamp,
			},
			//observables.attachment -> objects
			"observables.attachment.size": {listObjectsMisp.SetValueSize},
		}

		svn := NewStorageValueName()
		exclusionRules := NewExclusionRules()
		listGalaxyTags := NewMispGalaxyTags()
		addFuncGalaxyTags := addListGalaxyTags(listGalaxyTags)

		for key := range listHandlerMisp {
			if strings.Contains(key, "observables") {
				maxCountObservables++
			}
		}

		listTags := make(map[int][2]string)

		for msg := range chDecodeJSON {
			//ищем источник события
			if source, ok := searchEventSource(msg); ok {
				caseSource = source
			}

			//ищем id события
			if cid, ok := searchCaseId(msg); ok {
				caseId = cid
			}

			// ищем email владельца события
			if uemail, ok := searchOwnerEmail(msg); ok {
				userEmail = uemail
			}

			//*************** Обработка правил ***************
			//обработка правил REPLACEMENT (замена)
			newValue, _, err := g.listRule.ReplacementRuleHandler(msg.ValueType, msg.FieldBranch, msg.Value)
			if err != nil {
				g.logger.Send("warning", fmt.Sprintf("search value '%s' from rule of section 'REPLACE' is not fulfilled", msg.Value))
			}
			//обработка правил PASS (пропуск)
			g.listRule.PassRuleHandler(msg.FieldBranch, newValue)
			//**********************************************

			//для observables которые содержат свойства, являющиеся картами,
			//такими как свойства 'attachment', 'reports' и т.д. не
			//осуществлять подсчет свойств
			isObservables := strings.Contains(msg.FieldBranch, "observables")
			countOne := strings.Count(msg.FieldBranch, ".") <= 1

			if isObservables && countOne {
				var newFieldName = msg.FieldName
				//сделал проверку на число что бы исключить повторение
				//имен для свойств являющихся срезами, так как в данной ситуации
				//имя содержащееся в msg.FieldName представляет собой числовой
				//индекс, соответственное, если будет еще одно свойство являющееся
				//срезом, то может быть совпадение имен и изменение seqNumObservable, а как
				//результат будет переход на другой объект 'observables'
				if patterIsNum.MatchString(msg.FieldName) {
					tmp := strings.Split(msg.FieldBranch, ".")
					var nameTmp string
					if len(tmp) > 0 {
						nameTmp = tmp[len(tmp)-1] + "_"
					}

					newFieldName = nameTmp + msg.FieldName
				}

				//подсчет свойств для объектов типа 'observables' выполняется для
				//того что бы отделить один объект 'observables' от другого
				if svn.GetValueName(newFieldName) {
					svn.CleanValueName()
					seqNumObservable++
				}

				svn.SetValueName(newFieldName)

				// ************* обработка правил EXCLUSION (исключения) *************
				if addrRule, isEqual := g.listRule.ExcludeRuleHandler(msg.FieldBranch, newValue); isEqual {
					supportiveListExcludeRule.Add(seqNumObservable, msg.FieldBranch, newValue, addrRule, isEqual)
				}
			}

			//обрабатываем свойство observables.attachment
			if strings.Contains(msg.FieldBranch, "attachment") {
				listAttributeTmp.AddAttribute(msg.FieldBranch, newValue, seqNumObservable)
			}

			//получаем rootId
			if msg.FieldBranch == "event.rootId" || msg.FieldBranch == "event.object.rootId" {
				rid, ok := newValue.(string)
				if ok && rootId == "" {
					rootId = rid
				}
			}

			//обрабатываем свойство event.object.tags, оно ответственно за
			//наполнение поля "Теги" MISP
			if msg.FieldBranch == "event.object.tags" {
				if tag, ok := newValue.(string); ok {
					listEventObjectTags.SetTag(tag)
				}
			}

			//заполняем временный объект listGalaxyTags данными, предназначенными
			//для формирования специализированных тегов на основе которых в MISP
			//будут формироватся галактики
			addFuncGalaxyTags(msg.FieldBranch, newValue)

			//обрабатываем свойство observables.tags
			if msg.FieldBranch == "observables.tags" {
				listTags = handlerObservablesTags(newValue, listTags, listAttributesMisp, seqNumObservable)
			}

			//проверяем есть ли путь до обрабатываемого свойства в списке обработчиков
			//это главный обработчик который выполняет всю работу, особенно если выше идущие
			//обработчики не выполнялись так как принимаемые значения не соответствовали
			//параметрам для их вызова
			lf, ok := listHandlerMisp[msg.FieldBranch]
			if ok {
				//основной обработчик путей из msg.FieldBranch
				for _, f := range lf {
					f(newValue, seqNumObservable)
				}
			}
		}

		caseIdStr := fmt.Sprint(caseId)

		var isAllowed bool
		//проверяем что бы хотя бы одно правило разрешало пропуск кейса
		if g.listRule.GetRulePassany() || g.listRule.SomePassRuleIsTrue() {
			isAllowed = true

			//сетчик кейсов соответствующих или не соответствующих правилам
			g.counter.SendMessage("update events meet rules", 1)
		}

		//удаляем те объекты Attributes которые соответствуют правилам EXCLUDE
		delElementAttributes(exclusionRules, listAttributesMisp, g.logger)

		g.listRule.CleanStatementExpressionRulePass()

		if caseId == 0 {
			if len(eventsMisp.EventCreatorEmail) != 0 {
				g.logger.Send("error", fmt.Sprintf("the caseId in the event cannot be equal to 0 (event creator email '%s')", eventsMisp.EventCreatorEmail))
			}

			return
		}

		if !isAllowed {
			g.logger.Send("warning", fmt.Sprintf("the message with case id %s was not sent to MISP because it does not comply with the rules", caseIdStr))

			return
		}

		//добавляем case id в поле Info
		eventsMisp.Info += fmt.Sprintf(" :::TheHive caseId:'%s':::", caseIdStr)

		//добавляем в datemodels.ListObjectEventTags дополнительные теги
		//ответственные за формирование галактик в MISP
		galaxyTags := createGalaxyTags(listGalaxyTags)
		joinEventTags(listEventObjectTags, galaxyTags)

		for k := range listAttributesMisp.GetList() {
			if supportiveListExcludeRule.CheckRuleTrue(k) {
				//удаляем элементы подходящие под правила группы EXCLUDE
				listAttributesMisp.DelElementList(k)
			}
		}

		mispFormat := objectsmispformat.NewListFormatsMISP()
		mispFormat.ID = rootId
		mispFormat.Event = eventsMisp
		mispFormat.Objects = getNewListObjects(listObjectsMisp.GetList(), listAttributeTmp.GetListAttribute())
		tmpListTags := listEventObjectTags.GetListTags()
		mispFormat.ObjectTags = &tmpListTags
		mispFormat.Attributes = getNewListAttributes(listAttributesMisp.GetList(), listTags)
		reports := objectsmispformat.NewEventReports()
		reports.SetName(caseIdStr)
		reports.SetDistribution("1")
		mispFormat.Reports = reports

		g.logger.Send("info", fmt.Sprintf("the case with id:'%s' complies with the specified rules and has been submitted for further processing", caseIdStr))

		//выполняем поиск события MISP по caseId в СУБД Sqlite3
		var eventId string
		chRes := make(chan sqlite3api.Response)
		g.sqlite3Module.SendData(sqlite3api.Request{
			Command:    "search caseId",
			ChResponse: chRes,
			Payload:    fmt.Append(nil, fmt.Sprintf("%s:%s", caseIdStr, caseSource)),
		})
		res := <-chRes
		if res.Error != nil {
			g.logger.Send("error", res.Error.Error())
		} else {
			eventId = string(res.Payload)
		}

		g.logger.Send("info", fmt.Sprintf("the case with id:'%s' event search performed in the database, an event id:'%s' was received", caseIdStr, eventId))

		//тут отправляем сформированные по формату MISP пользовательские структуры
		g.mispModule.SendDataInput(mispapi.InputSettings{
			Command:    "process event",
			TaskId:     taskId,
			CaseId:     caseIdStr,
			EventId:    eventId,
			RootId:     rootId,
			UserEmail:  userEmail,
			CaseSource: caseSource,
			Data:       *mispFormat,
		})
	}()
}
