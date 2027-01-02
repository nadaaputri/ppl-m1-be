package role_route

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"ppl-m1-be/internal/usecase/role_usecase"
)

type optionalText struct {
	Set   bool
	Value *string
}

func (o *optionalText) UnmarshalJSON(b []byte) error {
	o.Set = true
	return json.Unmarshal(b, &o.Value)
}

type updateRequest struct {
	Name        optionalText `json:"name"`
	Description optionalText `json:"description"`
}

type roleStatusRequest struct {
	IsActive *bool `json:"is_active"`
}

func updateFieldErrors(req updateRequest) map[string]string {
	fields := map[string]string{}
	if !req.Name.Set {
		return fields
	}
	if req.Name.Value == nil || strings.TrimSpace(*req.Name.Value) == "" {
		fields["name"] = "Isian ini wajib diisi"
	} else if utf8.RuneCountInString(strings.TrimSpace(*req.Name.Value)) > 100 {
		fields["name"] = "Maksimal 100 karakter"
	}
	return fields
}

func toUpdateInput(id int32, req updateRequest, actor role_usecase.Actor) role_usecase.UpdateInput {
	in := role_usecase.UpdateInput{
		ID: id, Name: req.Name.Value, SetDescription: req.Description.Set, Actor: actor,
	}
	if req.Description.Value != nil {
		in.Description = *req.Description.Value
	}
	return in
}