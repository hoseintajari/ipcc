package formmaker

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/web"
	"context"
	"fmt"
	"time"

	"github.com/tealeg/xlsx"
	ptime "github.com/yaa110/go-persian-calendar"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	formResultCollection = "formresult"
)

// LoadFormResultsByUniqueCode :
func LoadFormResultsByUniqueCode(ctx context.Context, uniquecode, formType string, pagination web.Pagination) ([]map[string]interface{}, error) {
	form := make([]map[string]interface{}, 0)
	q := bson.M{"unique_code": uniquecode, "form_type": formType}

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, formResultCollection, &pagination, &form); err != nil {
		return nil, errors.NewByError(err)
	}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, formResultCollection, q)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	pagination.TotalCount = count

	return form, err

}

// InsertFormResult :
func InsertFormResult(ctx context.Context, form map[string]interface{}) (map[string]interface{}, error) {

	form["_id"] = primitive.NewObjectID()
	form["created_at"] = time.Now()
	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, formResultCollection, form); err != nil {
		return nil, errors.NewByError(err)
	}
	return form, nil

}

// RemoveFormResult :
func RemoveFormResult(ctx context.Context, id primitive.ObjectID) error {
	if err := db.GetDB().DefaultMongoConnection().DeleteOne(ctx, formResultCollection, bson.M{"_id": id}); err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// LoadFormResultByID :
func LoadFormResultByID(ctx context.Context, id primitive.ObjectID) (map[string]interface{}, error) {

	form := make(map[string]interface{})
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"_id": id}, formResultCollection, &form); err != nil {
		return nil, errors.NewByError(err)
	}
	return form, nil

}

// LoadFormsResultsByDate load form result by paginate
func LoadFormsResultsByDate(ctx context.Context, from, to, formType string, pagination *web.Pagination, excel bool) ([]map[string]interface{}, error) {

	q := make(bson.M)
	queries := []bson.M{}

	if from != "" {
		from, err := time.Parse("2006-01-02", from)
		if err != nil {
			return nil, errors.NewByError(err)
		}
		queries = append(queries, bson.M{"created_at": bson.M{"$gte": from}})

	}
	if to != "" {
		to, err1 := time.Parse("2006-01-02", to)
		if err1 != nil {
			return nil, errors.NewByError(err1)
		}

		queries = append(queries, bson.M{"created_at": bson.M{"$lte": to.Add(1439 * time.Minute)}})

	}

	if len(queries) > 0 {
		q["$and"] = queries
	}

	if formType != "" {
		q["map.code"] = formType
	}

	if excel {
		pagination = nil
	}
	res := make([]map[string]interface{}, 0)

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, formResultCollection, pagination, &res); err != nil {
		return nil, errors.NewByError(err)
	}

	if !excel {
		count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, formResultCollection, q)
		if err != nil {
			return nil, errors.NewByError(err)
		}
		pagination.TotalCount = count
	}

	return res, nil

}

// WriteFormResultIntoExcel :
func WriteFormResultIntoExcel(ctx context.Context, datas []map[string]interface{}) (*bytes.Buffer, error) {
	if len(datas) < 1 {
		return &bytes.Buffer{}, nil
	}
	file := xlsx.NewFile()

	//Write header
	// id, _ := datas[0]["form_type"].(string)

	// blankForm, err := LoadBlankFormByCode(ctx, id)
	// if err != nil {
	// 	return nil, err
	// }
	name := "form result"
	// if tmp, _ := blankForm["form_type"].(string); tmp != "" && len(tmp) < 30 {
	// 	name = tmp
	// }

	sheet, err := file.AddSheet(name)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	head := sheet.AddRow()
	cell := head.AddCell()
	cell.SetValue("تاریخ ثبت ")

	cell = head.AddCell()
	cell.SetValue("عنوان فرم")

	cell = head.AddCell()
	cell.SetValue("کد پیگیری")

	cell = head.AddCell()
	cell.SetValue("کاربر ثبت کننده")

	cell = head.AddCell()
	cell.SetValue("گروه کاربر")

	cell = head.AddCell()
	cell.SetValue("کد ملی")

	cell = head.AddCell()
	cell.SetValue("نمایندگی")

	cell = head.AddCell()
	cell.SetValue("نماینده")

	cell = head.AddCell()
	cell.SetValue("مدل دستگاه")

	cell = head.AddCell()
	cell.SetValue("نام محل نصب")

	cell = head.AddCell()
	cell.SetValue("بانک")

	cell = head.AddCell()
	cell.SetValue("پشتیبان نمایندگی")

	cell = head.AddCell()
	cell.SetValue("پایانه")

	cell = head.AddCell()
	cell.SetValue("نام و نام خانوادگی مشتری")
	multiple := false
	var header = make(map[string]int)
	count := 6
	var headCount = make(map[string]int)

	for i, data := range datas {
		m, ok := data["map"].(map[string]interface{})
		if !ok {
			continue
		}
		if m["questions"] == nil {
			row := sheet.AddRow()
			cell := row.AddCell()
			tempTime, ok := data["created_at"].(primitive.DateTime)
			if ok {
				t := ptime.New(tempTime.Time().Local())
				cell.SetValue(t.Format("yyyy-MM-dd HH:mm"))
			}
			cell = row.AddCell()
			cell.SetValue(name)

			cell = row.AddCell()
			cell.SetValue(m["code"])
			cell1 := row.AddCell()
			cell2 := row.AddCell()
			cell1.SetValue(data["user_id"])

			cell2.SetValue(m["usergroup"])
			cell = row.AddCell()
			cell.SetValue(m["ncode"])

			cell = row.AddCell()
			cell.SetValue(m["agency_name"])

			cell = row.AddCell()
			cell.SetValue(m["agency_code"])

			cell = row.AddCell()
			cell.SetValue(m["term_model_f"])

			cell = row.AddCell()
			cell.SetValue(m["tma_install_loc_name"])

			cell = row.AddCell()
			cell.SetValue(m["bank_f"])

			cell = row.AddCell()
			cell.SetValue(m["techinfo"])

			cell = row.AddCell()
			cell.SetValue(m["terminalid"])

			cell = row.AddCell()
			cell.SetValue(m["customer_name"])
		}

		if m["rf"] != nil { //rf
			rf, ok := m["rf"].(map[string]interface{})
			if !ok {
				continue
			}

			for key, value := range rf {

				if key == "created_at" {
					continue
				}

				if _, ok := header[key]; !ok {
					cell := head.AddCell()
					if key == "responsive_phone" {
						cell.SetValue("شماره تماس")
					}
					if key == "form_type" {
						cell.SetValue("نحوه تکمیل فرم ")

					}
					if key == "responsive_info" {
						cell.SetValue("نام و نام خانوادگی مصاحبه شونده")

					}

					if key == "agency_action" {
						cell.SetValue("اقدام نمایندگی ")

					}
					if key == "description" {
						cell.SetValue("توضیحات")

					}

					if key == "status" {
						cell.SetValue("وضعیت احیا ")

					}

					header[key] = count
					count++
				}

				cell := sheet.Cell(i+1, header[key])
				cell.SetValue(value)

			}

		} else if m["questions"] != nil {
			multiple = true
			questions, ok := m["questions"].([]interface{})
			if !ok {
				continue
			}

			for _, question := range questions {

				tmp, ok := question.(map[string]interface{})
				if !ok {
					continue
				}
				var key string

				key, _ = tmp["title"].(string)
				if _, ok := header[key]; !ok {

					header[key] = count
					count++
				}
				if _, ok := headCount[key]; !ok {
					headCount[key] = 1
				}
				answers, ok := tmp["answers"].([]interface{})
				if !ok {
					continue
				}

				j := 0
				for _, answer := range answers {
					_, ok := answer.(map[string]interface{})
					if !ok {
						return nil, errors.New("error in parsing answer")
					}
					if formType, _ := tmp["type"].(string); formType == "checkbox" {
						j++

					}
				}

				if headCount[key] < j {
					headCount[key] = j
				}
			}
		}
	}

	if multiple {
		for j, data := range datas {
			m, ok := data["map"].(map[string]interface{})
			if !ok {
				continue
			}
			row := sheet.AddRow()
			cell := row.AddCell()
			tempTime, ok := data["created_at"].(primitive.DateTime)
			if ok {
				t := ptime.New(tempTime.Time().Local())
				cell.SetValue(t.Format("yyyy-MM-dd HH:mm"))
			}
			cell = row.AddCell()
			cell.SetValue(name)

			cell = row.AddCell()
			cell.SetValue(m["code"])
			cell1 := row.AddCell()
			cell2 := row.AddCell()
			cell1.SetValue(data["user_id"])

			cell2.SetValue(m["usergroup"])
			cell = row.AddCell()
			cell.SetValue(m["ncode"])

			cell = row.AddCell()
			cell.SetValue(m["agency_name"])

			cell = row.AddCell()
			cell.SetValue(m["agency_code"])

			cell = row.AddCell()
			cell.SetValue(m["term_model_f"])

			cell = row.AddCell()
			cell.SetValue(m["tma_install_loc_name"])

			cell = row.AddCell()
			cell.SetValue(m["bank_f"])

			cell = row.AddCell()
			cell.SetValue(m["techinfo"])

			cell = row.AddCell()
			cell.SetValue(m["terminalid"])

			cell = row.AddCell()
			cell.SetValue(m["customer_name"])

			if m["questions"] != nil {
				questions, ok := m["questions"].([]interface{})
				if !ok {
					continue
					// return nil, errors.New("error in parsing questions")
				}

				for _, question := range questions {

					tmp, ok := question.(map[string]interface{})
					if !ok {
						continue
						// return nil, errors.New("error in converting questions")
					}
					var key string

					key, _ = tmp["title"].(string)
					// if _, ok := header[key]; !ok {
					// 	// cell := head.AddCell()

					// 	// cell.SetValue(key)
					// 	header[key] = count
					// 	count++
					// }
					// if _, ok := headCount[key]; !ok {
					// 	headCount[key] = 1
					// }

					if j == 0 {

						for i := 0; i < headCount[key]; i++ {
							c := head.AddCell()
							c.SetValue(key)
						}
					}
					answers, ok := tmp["answers"].([]interface{})
					if !ok {
						continue
						// return nil, errors.New("error in parsing answers")
					}
					// cel := row.AddCell()
					// var answ []string
					answCount := 0
					for _, answer := range answers {
						t, ok := answer.(map[string]interface{})
						if !ok {
							return nil, errors.New("error in parsing answer")
						}
						selected, _ := t["selected"].(bool)
						formType, _ := tmp["type"].(string)
						if formType != "checkbox" && selected == false {
							continue
						}
						answCount++
						c := row.AddCell()

						v := fmt.Sprint(t["title"])
						desc, ok := t["description"].(bool)
						if ok && desc {
							if t["description_content"] == "" {
								v += " : " + " [خالی]"
							} else {
								v += " : " + fmt.Sprint(t["description_content"])
							}
						}
						if desc == false && ok && formType == "checkbox" {
							v += " : " + fmt.Sprint(selected)

						}
						if selected {
							c.SetValue(v)
						} else {
							c.SetValue(nil)
						}

					}
					if answCount < headCount[key] {
						for i := 0; i < headCount[key]-answCount; i++ {
							row.AddCell()
						}
					}

				}
			}
		}
	}

	var buff bytes.Buffer
	if err := file.Write(&buff); err != nil {
		return nil, errors.NewByError(err)
	}

	return &buff, nil

}

// LoadFormResultByStatus :
func LoadFormResultByStatus(ctx context.Context, status, ticketKey string, formCodes []string, project bson.M) ([]map[string]interface{}, error) {

	q := bson.M{"map.status": status, "map.jira_key": ticketKey, "map.code": bson.M{"$in": formCodes}}

	op := options.Find()
	if project != nil {
		op.SetProjection(project)
	}

	res := make([]map[string]interface{}, 0)

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, formResultCollection, nil, &res, op); err != nil {
		return nil, errors.NewByError(err)
	}

	return res, nil
}
