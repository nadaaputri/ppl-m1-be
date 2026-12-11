package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

var (
	ErrActionNotFound = errors.New("aksi kustom tidak ditemukan")
	ErrActionReviewed = errors.New("aksi sudah ditinjau")
)

type ActionInput struct {
	Module      string
	Code        string
	Description string
}

// ProposeAction mengusulkan aksi kustom; berstatus pending sampai ditinjau super admin.
func (u *Usecase) ProposeAction(ctx context.Context, actor Actor, in ActionInput) (Action, error) {
	if err := checkOwnership(actor, in.Module); err != nil {
		return Action{}, err
	}
	_, err := u.module(ctx, in.Module)
	if errors.Is(err, ErrModuleNotFound) {
		return Action{}, &FieldError{"module", fmt.Sprintf("Modul %q belum terdaftar", in.Module)}
	}
	if err != nil {
		return Action{}, err
	}
	if err := u.checkActionCode(ctx, in.Code); err != nil {
		return Action{}, err
	}
	description, err := requiredText("description", "Arti aksi", in.Description, MaxDescriptionLength)
	if err != nil {
		return Action{}, err
	}
	_, err = u.store.CreateRegistryAction(ctx, sqlc.CreateRegistryActionParams{
		Code: in.Code, Description: description, ModuleCode: in.Module,
		ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if utils.IsUniqueViolation(err) {
		return Action{}, &FieldError{"code", fmt.Sprintf("Aksi %q sudah diusulkan", in.Code)}
	}
	if err != nil {
		return Action{}, err
	}
	return Action{
		Code: in.Code, Description: description, Module: &in.Module,
		Status: string(sqlc.ReviewStatusPending),
	}, nil
}

// checkActionCode menolak sinonim, aksi standar, dan aksi kustom yang sudah ada.
func (u *Usecase) checkActionCode(ctx context.Context, code string) error {
	if problem := CustomActionCodeProblem(code); problem != "" {
		return &FieldError{"code", problem}
	}
	actions, err := u.store.ListCustomActions(ctx)
	if err != nil {
		return err
	}
	for _, a := range actions {
		if a.Code == code {
			return &FieldError{"code", existingActionMessage(a)}
		}
	}
	return nil
}

func existingActionMessage(a sqlc.ListCustomActionsRow) string {
	switch a.Status {
	case sqlc.ReviewStatusApproved:
		return fmt.Sprintf("Aksi kustom %q sudah disetujui dan bisa langsung dipakai", a.Code)
	case sqlc.ReviewStatusRejected:
		return fmt.Sprintf("Aksi %q sudah pernah ditolak super admin", a.Code)
	}
	return fmt.Sprintf("Aksi %q sudah diusulkan modul %s dan menunggu persetujuan", a.Code, a.ModuleCode)
}

// ReviewAction menyetujui atau menolak aksi kustom (khusus super admin). Kalau ditolak,
// hak akses yang menunggu aksi tersebut ikut ditolak. Kalau disetujui, hak akses itu
// tetap menunggu dan disetujui satu per satu lewat ReviewPermission.
func (u *Usecase) ReviewAction(ctx context.Context, actor Actor, code string, approve bool) error {
	status := sqlc.ReviewStatusRejected
	if approve {
		status = sqlc.ReviewStatusApproved
	}
	_, err := u.store.ReviewRegistryAction(ctx, sqlc.ReviewRegistryActionParams{
		Code: code, Status: status, ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return u.unreviewableReason(ctx, code)
	}
	return err
}

// Membedakan aksi yang tidak ada dari aksi yang sudah ditinjau (keputusan bersifat final).
func (u *Usecase) unreviewableReason(ctx context.Context, code string) error {
	actions, err := u.store.ListCustomActions(ctx)
	if err != nil {
		return err
	}
	for _, a := range actions {
		if a.Code == code {
			return ErrActionReviewed
		}
	}
	return ErrActionNotFound
}
