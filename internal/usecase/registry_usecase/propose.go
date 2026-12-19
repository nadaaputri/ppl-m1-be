package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type ProposeInput struct {
	Module, Code, Description string
	Actor                     Actor
}

func (u *Usecase) ProposeAction(ctx context.Context, in ProposeInput) (Action, error) {
	in.Description = strings.TrimSpace(in.Description)
	if err := u.checkProposal(ctx, in); err != nil {
		return Action{}, err
	}
	err := u.inTx(ctx, func(q *sqlc.Queries) error { return saveProposal(ctx, q, in) })
	if err != nil {
		return Action{}, err
	}
	return Action{Code: in.Code, Description: in.Description, Status: "pending", Module: &in.Module}, nil
}

func (u *Usecase) checkProposal(ctx context.Context, in ProposeInput) error {
	if err := proposalError(in.Code, in.Description); err != nil {
		return err
	}
	_, err := u.q.GetModule(ctx, in.Module)
	if errors.Is(err, sql.ErrNoRows) {
		return &FieldError{"module", "Modul belum terdaftar"}
	}
	return err
}

func proposalError(code, description string) error {
	if err := codeError(code); err != nil {
		return err
	}
	if standard, ok := actionSynonyms[code]; ok {
		return &FieldError{"code", "Aksi ini sinonim, gunakan " + standard}
	}
	if isStandardAction(code) {
		return &FieldError{"code", "Aksi ini sudah termasuk aksi standar"}
	}
	return descriptionError(description)
}

func saveProposal(ctx context.Context, q *sqlc.Queries, in ProposeInput) error {
	rows, err := q.UpsertAction(ctx, sqlc.UpsertActionParams{
		Code: in.Code, Description: in.Description, ModuleCode: in.Module,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return &FieldError{"code", "Aksi sudah ada atau sedang menunggu persetujuan"}
	}
	after := map[string]any{"code": in.Code, "module": in.Module, "description": in.Description}
	return writeAudit(ctx, q, in.Actor, "PERMISSION_ACTION_PROPOSED", "permission_actions", nil, after)
}