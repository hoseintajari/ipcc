package formmaker

import (
	"bytes"
	"company/ipcc/aecbase/web"
	"company/ipcc/ticketing/internal/domain/formmaker"
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func saveResult(ctx context.Context, form map[string]interface{}) error {
	_, err := formmaker.InsertFormResult(ctx, form)
	return err
}

func deleteFormResult(ctx context.Context, idStr string) error {
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		return err
	}
	return formmaker.RemoveFormResult(ctx, id)
}

func loadResultByID(ctx context.Context, idStr string) (map[string]interface{}, error) {
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		return nil, err
	}
	return formmaker.LoadFormResultByID(ctx, id)
}

func insertBlankForm(ctx context.Context, form map[string]interface{}) error {
	_, err := formmaker.InsertBlankForm(ctx, form)
	return err
}

func updateForm(ctx context.Context, form map[string]interface{}, idStr string) error {
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		return err
	}

	blankForm, err := formmaker.LoadBlankFormByID(ctx, id)
	if err != nil {
		return err
	}

	form["code"] = blankForm["code"]
	return formmaker.UpdateBlankForm(ctx, form, id)
}

func removeForm(ctx context.Context, idStr string) error {
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		return err
	}
	return formmaker.RemoveBlankForm(ctx, id)
}

func loadFormByID(ctx context.Context, idStr string) (map[string]interface{}, error) {
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		return nil, err
	}
	return formmaker.LoadBlankFormByID(ctx, id)
}

func loadAllForm(ctx context.Context, code, search string) ([]map[string]interface{}, error) {
	codes := []string{}
	if code != "" {
		for _, c := range strings.Split(code, ",") {
			codes = append(codes, c)
		}
	}
	return formmaker.LoadBlankForm(ctx, codes, search)
}

func loadFormResultList(ctx context.Context, f *formResultList, p *web.Pagination) ([]map[string]interface{}, error) {
	return formmaker.LoadFormsResultsByDate(ctx, f.From, f.To, f.FormTypeID, p, f.Excel)
}

func dataInToExcel(ctx context.Context, data []map[string]interface{}) (*bytes.Buffer, error) {
	return formmaker.WriteFormResultIntoExcel(ctx, data)
}
