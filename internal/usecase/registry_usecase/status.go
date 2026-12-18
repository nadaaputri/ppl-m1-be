package registry_usecase

import (
	"database/sql"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

// Ajuan admin modul selalu menunggu acc super admin.
func initialStatus(isSuper, actionApproved bool, actorID int32) (sqlc.ReviewStatus, sql.NullInt32) {
	if isSuper && actionApproved {
		return sqlc.ReviewStatusApproved, sql.NullInt32{Int32: actorID, Valid: true}
	}
	return sqlc.ReviewStatusPending, sql.NullInt32{}
}