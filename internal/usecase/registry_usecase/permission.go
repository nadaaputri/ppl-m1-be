package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

// Hak akses modul ini dipakai kode backend M1, jadi tidak boleh dihapus.
const builtinModule = "identity-access"

func (u *Usecase) ListPermissions(ctx context.Context, in PermissionFilter) (PermissionList, error) {
	count := sqlc.CountRegistryPermissionsParams{
		DomainCode: utils.NullText(in.Domain),
		ModuleCode: utils.NullText(in.Module),
		Status:     utils.NullText(in.Status),
	}
	if in.Query != "" {
		count.Q = utils.NullText("%" + utils.EscapeLike(in.Query) + "%")
	}
	total, err := u.store.CountRegistryPermissions(ctx, count)
	if err != nil {
		return PermissionList{}, err
	}
	rows, err := u.store.ListRegistryPermissions(ctx, sqlc.ListRegistryPermissionsParams{
		Q: count.Q, DomainCode: count.DomainCode, ModuleCode: count.ModuleCode, Status: count.Status,
		PageLimit: int32(in.PerPage), PageOffset: int32((in.Page - 1) * in.PerPage),
	})
	if err != nil {
		return PermissionList{}, err
	}
	items := make([]Permission, 0, len(rows))
	for _, row := range rows {
		items = append(items, toPermission(row))
	}
	return PermissionList{Items: items, Total: int(total)}, nil
}

// UpdatePermission hanya mengubah nama dan deskripsi; slug adalah identitas global.
func (u *Usecase) UpdatePermission(
	ctx context.Context, actor Actor, slug, name, description string,
) (Permission, error) {
	if _, err := u.ownedPermission(ctx, actor, slug); err != nil {
		return Permission{}, err
	}
	name, err := requiredText("name", "Nama", name, MaxNameLength)
	if err != nil {
		return Permission{}, err
	}
	description, err = requiredText("description", "Deskripsi", description, MaxDescriptionLength)
	if err != nil {
		return Permission{}, err
	}
	_, err = u.store.UpdateRegistryPermission(ctx, sqlc.UpdateRegistryPermissionParams{
		Code: slug, Name: name, Description: description,
		ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Permission{}, ErrPermissionNotFound
	}
	if err != nil {
		return Permission{}, err
	}
	row, err := u.findPermission(ctx, slug)
	if err != nil {
		return Permission{}, err
	}
	return toPermission(sqlc.ListRegistryPermissionsRow(row)), nil
}

func (u *Usecase) DeletePermission(ctx context.Context, actor Actor, slug string) error {
	row, err := u.ownedPermission(ctx, actor, slug)
	if err != nil {
		return err
	}
	if err := deletable(row); err != nil {
		return err
	}
	_, err = u.store.DeleteRegistryPermission(ctx, sqlc.DeleteRegistryPermissionParams{
		Code: slug, ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPermissionNotFound
	}
	// Dipasang ke peran tepat setelah pemeriksaan di atas.
	if utils.IsForeignKeyViolation(err) {
		return &InUseError{"Hak akses masih dipakai; cabut dari peran terlebih dahulu"}
	}
	return err
}

func deletable(row sqlc.ListRegistryPermissionsByCodesRow) error {
	switch {
	case row.ModuleCode == builtinModule:
		return &InUseError{"Hak akses bawaan M1 dipakai sistem dan tidak bisa dihapus"}
	case row.RoleCount > 0:
		return &InUseError{fmt.Sprintf(
			"Hak akses masih dipakai %d peran; cabut dari peran terlebih dahulu", row.RoleCount)}
	case row.DivisionCount > 0:
		return &InUseError{fmt.Sprintf(
			"Hak akses masih dipakai %d divisi; cabut dari divisi terlebih dahulu", row.DivisionCount)}
	}
	return nil
}

// findPermission mengambil satu hak akses berdasarkan slug yang persis sama.
func (u *Usecase) findPermission(
	ctx context.Context, slug string,
) (sqlc.ListRegistryPermissionsByCodesRow, error) {
	var none sqlc.ListRegistryPermissionsByCodesRow
	// Query memecah daftar dengan koma; slug yang valid tidak pernah memuat koma.
	if slug == "" || strings.Contains(slug, ",") || utf8.RuneCountInString(slug) > MaxSlugLength {
		return none, ErrPermissionNotFound
	}
	rows, err := u.store.ListRegistryPermissionsByCodes(ctx, slug)
	if err != nil {
		return none, err
	}
	if len(rows) == 0 {
		return none, ErrPermissionNotFound
	}
	return rows[0], nil
}

func (u *Usecase) ownedPermission(
	ctx context.Context, actor Actor, slug string,
) (sqlc.ListRegistryPermissionsByCodesRow, error) {
	row, err := u.findPermission(ctx, slug)
	if err != nil {
		return row, err
	}
	return row, checkOwnership(actor, row.ModuleCode)
}

func toPermission(row sqlc.ListRegistryPermissionsRow) Permission {
	return Permission{
		Slug: row.Code, Name: row.Name, Description: row.Description,
		Domain: row.DomainCode, Module: row.ModuleCode, Status: string(row.Status),
		RoleCount: row.RoleCount, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// ReviewPermission menyetujui atau menolak hak akses yang diajukan admin modul
// (khusus super admin, dijaga di route). Hak akses hanya bisa disetujui bila aksinya
// standar atau aksi kustom yang sudah disetujui. Keputusan bersifat final; hak akses
// yang ditolak bisa dihapus lalu diajukan ulang.
func (u *Usecase) ReviewPermission(ctx context.Context, actor Actor, slug string, approve bool) error {
	row, err := u.findPermission(ctx, slug)
	if err != nil {
		return err
	}
	if row.Status != sqlc.ReviewStatusPending {
		return ErrPermissionReviewed
	}
	status := sqlc.ReviewStatusRejected
	if approve {
		if err := u.checkActionApproved(ctx, slug); err != nil {
			return err
		}
		status = sqlc.ReviewStatusApproved
	}
	_, err = u.store.ReviewRegistryPermission(ctx, sqlc.ReviewRegistryPermissionParams{
		Code: slug, Status: status, ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if errors.Is(err, sql.ErrNoRows) {
		// Ditinjau orang lain di antara pengecekan dan penyimpanan.
		return ErrPermissionReviewed
	}
	return err
}

func (u *Usecase) checkActionApproved(ctx context.Context, slug string) error {
	parsed, problems := ParseSlug(slug)
	if len(problems) > 0 || IsStandardAction(parsed.Action) {
		return nil
	}
	actions, err := u.store.ListCustomActions(ctx)
	if err != nil {
		return err
	}
	for _, a := range actions {
		if a.Code == parsed.Action && a.Status == sqlc.ReviewStatusApproved {
			return nil
		}
	}
	return &ActionNotApprovedError{Action: parsed.Action}
}
