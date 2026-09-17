//go:build integration

package test

import (
	"os"
	"strings"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/embedder"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

type reviewCase struct{ id, query, expect, module string }

var reviewCases = []reviewCase{
	{id: "q01", query: "из каких частей состоит модуль ЭМК", expect: "emr_mod_structure", module: "ЭМК"},
	{id: "q02", query: "как добавить кнопку печати на экранную форму", expect: "emr_settings_forms_buttons_print", module: "ЭМК"},
	{id: "q03", query: "как подставить значение только в одно поле формы", expect: "forms_macros_for_one_field", module: "ЭМК"},
	{id: "q04", query: "где настраиваются группы направлений", expect: "directions_param_groups", module: "ЭМК"},
	{id: "q05", query: "как создать пользовательскую функцию в таблицах", expect: "tables_userfunctions", module: "ЭМК"},
	{id: "q06", query: "как вставить в макет письма таблицу с переменным числом строк", expect: "templates_creating_nline_tables", module: "ЭМК"},
	{id: "q07", query: "кому можно разрешить работу с назначениями", expect: "prescriptions_param_access", module: "ЭМК"},
	{id: "q08", query: "как установить службу поиска дубликатов пациентов", expect: "emr_merge_service_setup", module: "ЭМК"},
	{id: "q09", query: "как вывести статистический запрос прямо на экранную форму", expect: "forms_queries", module: "ЭМК"},
	{id: "q10", query: "где настраивается конфигурация листа назначений", expect: "treatment_sheet_config", module: "ЭМК"},
	{id: "q11", query: "чем активный фильтр отличается от динамического", expect: "tables_activefilters", module: "ЭМК"},
	{id: "q12", query: "как пользоваться сканером штрих-кодов в ЭМК", expect: "emr_barcode", module: "ЭМК"},
	{id: "q13", query: "что поменять в регистрации оплат из-за требований ФФД 1.05", expect: "mediafin_ffd", module: "УЧЕТ УСЛУГ"},
	{id: "q14", query: "как ведется учет по филиалам в талонах", expect: "coupons_filialities", module: "УЧЕТ УСЛУГ"},
	{id: "q15", query: "где указать гарантию оплаты по договору", expect: "mediafin_contracts_paygarant", module: "УЧЕТ УСЛУГ"},
	{id: "q16", query: "как выгрузить данные для бухгалтерии", expect: "mediafin_export", module: "УЧЕТ УСЛУГ"},
	{id: "q17", query: "как составить пациенту план лечения в медицинской программе", expect: "mediafin_mp_plans", module: "УЧЕТ УСЛУГ"},
	{id: "q18", query: "что нужно выдать сотруднику для работы с учетом услуг", expect: "mediafin_access_rights", module: "УЧЕТ УСЛУГ"},
	{id: "q19", query: "чем услуга типа медпрограмма отличается от обычной", expect: "mediafin_price_medprogram_services", module: "УЧЕТ УСЛУГ"},
	{id: "q20", query: "как загрузить список услуг из файла", expect: "import_services", module: "УЧЕТ УСЛУГ"},
	{id: "q21", query: "как закрыть карты випов от остальных врачей", expect: "admin_access_rights_descr_vip_patients", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q22", query: "какие права доступа отвечают за работу с ЭМК", expect: "admin_access_rights_descr_emr", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q23", query: "кто такой администратор системы и что он делает", expect: "admin_concept", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q24", query: "как задать формулу проверки значения в форме редактирования", expect: "admin_additional_informs_formulas", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q25", query: "какое оборудование совместимо с системой", expect: "admin_hardware", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q26", query: "как подключить сканер штрих-кодов через COM порт", expect: "admin_barcode_scanner", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q27", query: "какие права выдать кассиру для работы с деньгами", expect: "admin_access_rights_descr_mediafin", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q28", query: "где лежат системные шаблоны счетов и документов", expect: "vts_templates_list_for_documents", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q29", query: "как добавить дополнительную панель в системную форму", expect: "admin_additional_informs_fields", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q30", query: "какие права нужны кладовщику для учета материалов", expect: "admin_access_rights_descr_mediapharm", module: "АДМИНИСТРИРОВАНИЕ"},
	{id: "q31", query: "как связать две таблицы в конструкторе запросов", expect: "simpleq_constructor_tables_links", module: "СИСТЕМНОЕ ЯДРО"},
	{id: "q32", query: "можно ли отправить готовый отчет пациенту", expect: "simpleq_send", module: "СИСТЕМНОЕ ЯДРО"},
	{id: "q33", query: "как настроить внешний вид простого отчета", expect: "simpleq_design_view", module: "СИСТЕМНОЕ ЯДРО"},
	{id: "q34", query: "где хранятся файлы пакетных запросов", expect: "batchq_files", module: "СИСТЕМНОЕ ЯДРО"},
	{id: "q35", query: "как собрать запрос мышкой без написания SQL", expect: "simpleq_constructor", module: "СИСТЕМНОЕ ЯДРО"},
	{id: "q36", query: "системные запросы по привязкам пользователей", expect: "system_queries_descr_kernel_access_rights", module: "СИСТЕМНОЕ ЯДРО"},
	{id: "q37", query: "как перенести простой запрос из пакетного", expect: "simpleq_list_import", module: "СИСТЕМНОЕ ЯДРО"},
	{id: "q38", query: "что такое персонифицированная расходная накладная", expect: "mediapharm_doc_personal_acts", module: "АПТЕКА"},
	{id: "q39", query: "в каком порядке импортировать товары", expect: "import_goods_process", module: "АПТЕКА"},
	{id: "q40", query: "где параметры модуля аптека", expect: "mediapharm_parameters_main", module: "АПТЕКА"},
	{id: "q41", query: "какие справочники есть в аптеке", expect: "mediapharm_gloss", module: "АПТЕКА"},
	{id: "q42", query: "как настроить импорт товаров", expect: "import_goods_options", module: "АПТЕКА"},
	{id: "q43", query: "как загрузить нормативные составы и затраты", expect: "import_zatraty_procedure", module: "АПТЕКА"},
	{id: "q44", query: "как занести результаты анализов в карту пациента", expect: "medialab_results", module: "ЛАБОРАТОРИЯ"},
	{id: "q45", query: "как записать норматив в экспоненциальном виде", expect: "medialab_norms_exp", module: "ЛАБОРАТОРИЯ"},
	{id: "q46", query: "как работать со сканером штрих-кодов в лаборатории", expect: "medialab_barcode", module: "ЛАБОРАТОРИЯ"},
	{id: "q47", query: "нормативы для динамических таблиц на экранной форме", expect: "medialab_norms_number_dynamic", module: "ЛАБОРАТОРИЯ"},
	{id: "q48", query: "как настроить объект размещения", expect: "hotel_object_options", module: "КОЕЧНЫЙ ФОНД"},
	{id: "q49", query: "для чего нужен модуль коечного фонда", expect: "ho_main", module: "КОЕЧНЫЙ ФОНД"},
	{id: "q50", query: "почему система не дает записать двух пациентов на одно время", expect: "planning_working_conflicts", module: "РАСПИСАНИЕ"},
	{id: "q51", query: "как поменять шаг сетки в расписании", expect: "planning_making_elements_pl", module: "РАСПИСАНИЕ"},
	{id: "q52", query: "как записать пациента на сложный вид приема", expect: "planning_working_rec_complex", module: "РАСПИСАНИЕ"},
	{id: "q53", query: "как вести расписание сразу по нескольким филиалам", expect: "planning_working_filial", module: "РАСПИСАНИЕ"},
	{id: "q54", query: "как отметить что врач в отпуске и приема не будет", expect: "planning_working_events", module: "РАСПИСАНИЕ"},
	{id: "q55", query: "из чего состоит модуль учета звонков", expect: "callcenter_structure", module: "УЧЕТ ЗВОНКОВ"},
	{id: "q56", query: "как подключить call-центр CISCO", expect: "callcenter_cisco", module: "УЧЕТ ЗВОНКОВ"},
	{id: "q57", query: "зачем нужен модуль обработки изображений", expect: "images_main", module: "ОБРАБОТКА ИЗОБРАЖЕНИЙ"},
	{id: "q58", query: "для чего нужен модуль НСИ", expect: "nsi_main", module: "НСИ"},
}

func (s *Suite) TestReviewDump() {
	emb := embedder.New(config.Embedder{URL: "http://localhost:8081", Dim: 1024, Timeout: 30 * time.Second})

	var out strings.Builder

	for _, c := range reviewCases {
		if os.Getenv("REVIEW_MODULE") != "" && c.module != os.Getenv("REVIEW_MODULE") {
			continue
		}

		vector, err := emb.EmbedQuery(ctx, c.query)
		s.NoError(err)

		out.WriteString("\n" + c.id + " | " + c.query + "\n  expect: " + c.expect + "\n")

		for _, mode := range []string{"dense", "hybrid"} {
			params := domain.SearchParams{Vector: vector, Query: c.query, CandidateLimit: 50, TopK: 5, RRFConstant: 60}
			if mode == "dense" {
				params.Query = ""
			}

			hits, err := s.repo.SearchSections(ctx, params)
			s.NoError(err)

			keys := make([]string, 0, len(hits))
			for _, h := range hits {
				keys = append(keys, h.Key)
			}

			sections, err := s.repo.SectionsByKeys(ctx, keys)
			s.NoError(err)

			titles := map[string]string{}
			for _, sec := range sections {
				titles[sec.Key] = sec.Title
			}

			out.WriteString("  " + mode + ":\n")
			for i, key := range keys {
				mark := " "
				if key == c.expect {
					mark = "*"
				}
				out.WriteString("   " + mark + string(rune('1'+i)) + " " + key + " — " + titles[key] + "\n")
			}
		}
	}

	s.NoError(os.WriteFile("/tmp/review.txt", []byte(out.String()), 0o644))
}
