package registry_usecase

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

const (
	maxEntries               = 200
	defaultActionDescription = "Diusulkan lewat registrasi hak akses"
)

// registryState adalah data yang dibutuhkan untuk memvalidasi payload.
type registryState struct {
	domains map[string]sqlc.ListRegistryDomainsRow
	actions map[string]sqlc.ReviewStatus // aksi kustom
	slugs   map[string]bool
}

type permissionRow struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	DomainCode  string `json:"domain_code"`
	ActionCode  string `json:"action_code"`
	Status      string `json:"status"`
}

type actionRow struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// Register mendaftarkan satu atau banyak hak akses. Atomik: satu entri gagal,
// seluruh payload ditolak (kontrak Bagian 5.3).
func (u *Usecase) Register(ctx context.Context, actor Actor, in RegisterInput) ([]Permission, error) {
	if err := checkOwnership(actor, in.Module); err != nil {
		return nil, err
	}
	if err := u.checkPayload(ctx, in); err != nil {
		return nil, err
	}
	state, err := u.loadState(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateEntries(in, state); err != nil {
		return nil, err
	}
	// Hanya super admin yang hak aksesnya langsung disetujui; ajuan admin modul menunggu.
	permissions, actions := planRegistration(in, state, actor.IsSuperAdmin)
	if err := u.saveRegistration(ctx, actor, in.Module, permissions, actions); err != nil {
		return nil, err
	}
	return u.registered(ctx, permissions)
}

func (u *Usecase) checkPayload(ctx context.Context, in RegisterInput) error {
	if strings.TrimSpace(in.Version) == "" {
		return &FieldError{"version", "version wajib diisi"}
	}
	_, err := u.module(ctx, in.Module)
	if errors.Is(err, ErrModuleNotFound) {
		return &FieldError{"module", fmt.Sprintf("Modul %q belum terdaftar", in.Module)}
	}
	if err != nil {
		return err
	}
	if len(in.Permissions) == 0 {
		return &FieldError{"permissions", "permissions tidak boleh kosong"}
	}
	if len(in.Permissions) > maxEntries {
		return &FieldError{"permissions", fmt.Sprintf("Maksimal %d hak akses per pengiriman", maxEntries)}
	}
	return nil
}

func (u *Usecase) loadState(ctx context.Context) (registryState, error) {
	state := registryState{
		domains: map[string]sqlc.ListRegistryDomainsRow{},
		actions: map[string]sqlc.ReviewStatus{},
		slugs:   map[string]bool{},
	}
	domains, err := u.store.ListRegistryDomains(ctx, sql.NullString{})
	if err != nil {
		return state, err
	}
	for _, d := range domains {
		state.domains[d.Code] = d
	}
	actions, err := u.store.ListCustomActions(ctx)
	if err != nil {
		return state, err
	}
	for _, a := range actions {
		state.actions[a.Code] = a.Status
	}
	index, err := u.store.ListPermissionIndex(ctx)
	if err != nil {
		return state, err
	}
	for _, p := range index {
		state.slugs[p.Code] = true
	}
	return state, nil
}

func validateEntries(in RegisterInput, state registryState) error {
	result := &PayloadError{Fields: map[string]string{}}
	seen := map[string]bool{}
	for i, entry := range in.Permissions {
		problems := EntryProblems(entry, seen)
		problems = append(problems, registryProblems(entry, in.Module, state)...)
		if state.slugs[entry.Slug] && !seen[entry.Slug] {
			problems = append(problems, "Slug sudah terdaftar; gunakan hak akses yang ada bila maknanya sama")
			result.Conflict = true
		}
		seen[entry.Slug] = true
		if len(problems) > 0 {
			result.Fields[fmt.Sprintf("permissions.%d.slug", i)] = JoinProblems(problems)
		}
	}
	if len(result.Fields) > 0 {
		return result
	}
	return nil
}

// registryProblems memeriksa hal yang butuh data: domain dan status aksi kustom.
func registryProblems(entry PermissionEntry, module string, state registryState) []string {
	slug, syntax := ParseSlug(entry.Slug)
	if len(syntax) > 0 {
		return nil // sudah dilaporkan EntryProblems
	}
	var problems []string
	domain, ok := state.domains[slug.Domain]
	switch {
	case !ok:
		problems = append(problems, UnregisteredDomainMessage(slug.Domain))
	case domain.Status == sqlc.DomainStatusSuspended:
		problems = append(problems, fmt.Sprintf("Domain %q sedang ditangguhkan super admin", slug.Domain))
	case domain.ModuleCode != module:
		problems = append(problems, fmt.Sprintf(
			"Domain %q milik modul %s, bukan %s", slug.Domain, domain.ModuleCode, module))
	}
	if state.actions[slug.Action] == sqlc.ReviewStatusRejected {
		problems = append(problems, fmt.Sprintf("Aksi %q sudah ditolak super admin", slug.Action))
	}
	return problems
}

// planRegistration menentukan status tiap hak akses dan aksi kustom baru yang perlu diajukan.
// Hak akses langsung disetujui hanya bila autoApprove (pendaftar super admin) dan aksinya
// sudah boleh dipakai. Selain itu berstatus pending sampai disetujui super admin.
// Hanya dipanggil setelah validateEntries lolos.
func planRegistration(in RegisterInput, state registryState, autoApprove bool) ([]permissionRow, []actionRow) {
	permissions := make([]permissionRow, 0, len(in.Permissions))
	actions := []actionRow{}
	proposed := map[string]bool{}
	for _, entry := range in.Permissions {
		slug, _ := ParseSlug(entry.Slug)
		status := sqlc.ReviewStatusPending
		custom, known := state.actions[slug.Action]
		actionReady := IsStandardAction(slug.Action) || custom == sqlc.ReviewStatusApproved
		if actionReady && autoApprove {
			status = sqlc.ReviewStatusApproved
		} else if !actionReady && !known && !proposed[slug.Action] {
			proposed[slug.Action] = true
			description := strings.TrimSpace(entry.ActionDescription)
			if description == "" {
				description = defaultActionDescription
			}
			actions = append(actions, actionRow{Code: slug.Action, Description: description})
		}
		permissions = append(permissions, permissionRow{
			Code: entry.Slug, Name: strings.TrimSpace(entry.Name),
			Description: strings.TrimSpace(entry.Description),
			DomainCode:  slug.Domain, ActionCode: slug.Action, Status: string(status),
		})
	}
	return permissions, actions
}

func (u *Usecase) saveRegistration(
	ctx context.Context, actor Actor, module string, permissions []permissionRow, actions []actionRow,
) error {
	entriesJSON, err := json.Marshal(permissions)
	if err != nil {
		return err
	}
	actionsJSON, err := json.Marshal(actions)
	if err != nil {
		return err
	}
	err = u.store.RegisterRegistryPermissions(ctx, sqlc.RegisterRegistryPermissionsParams{
		ModuleCode: module, Entries: string(entriesJSON), Actions: string(actionsJSON),
		ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	// Slug yang sama didaftarkan bersamaan oleh permintaan lain.
	if utils.IsUniqueViolation(err) {
		return &PayloadError{Conflict: true, Fields: map[string]string{
			"permissions": "Sebagian slug sudah terdaftar",
		}}
	}
	return err
}

func (u *Usecase) registered(ctx context.Context, saved []permissionRow) ([]Permission, error) {
	codes := make([]string, len(saved))
	for i, p := range saved {
		codes[i] = p.Code
	}
	rows, err := u.store.ListRegistryPermissionsByCodes(ctx, strings.Join(codes, ","))
	if err != nil {
		return nil, err
	}
	items := make([]Permission, 0, len(rows))
	for _, row := range rows {
		items = append(items, toPermission(sqlc.ListRegistryPermissionsRow(row)))
	}
	return items, nil
}
