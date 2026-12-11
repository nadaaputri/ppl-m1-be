package integration_route

import "ppl-m1-be/internal/usecase/integration_usecase"

type partnerAccountRequest struct {
	PartnerID   *int32  `json:"partner_id" binding:"required,min=1"`
	UnitUsahaID *int32  `json:"unit_usaha_id" binding:"omitempty,min=1"`
	Status      *string `json:"status" binding:"required"`
}

type partnerAccountResponse struct {
	UserID      int32  `json:"user_id"`
	Role        string `json:"role"`
	PartnerID   *int32 `json:"partner_id"`
	UnitUsahaID *int32 `json:"unit_usaha_id"`
	Changed     bool   `json:"changed"`
}

func toPartnerAccountInput(req partnerAccountRequest, userID int32, ip string) integration_usecase.PartnerAccountInput {
	return integration_usecase.PartnerAccountInput{
		UserID:      userID,
		PartnerID:   *req.PartnerID,
		UnitUsahaID: req.UnitUsahaID,
		Status:      integration_usecase.PartnerStatus(*req.Status),
		IP:          ip,
	}
}

func toPartnerAccountResponse(a integration_usecase.PartnerAccount) partnerAccountResponse {
	return partnerAccountResponse{
		UserID: a.UserID, Role: a.Role,
		PartnerID: a.PartnerID, UnitUsahaID: a.UnitUsahaID,
		Changed: a.Changed,
	}
}
