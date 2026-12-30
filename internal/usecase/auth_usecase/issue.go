package auth_usecase

import "context"

func (u *Usecase) IssueForEmail(ctx context.Context, email, ip string) (LoginResult, error) {
	user, err := u.findUser(ctx, normalizeEmail(email))
	if err != nil {
		return LoginResult{}, err
	}
	if user.ID == 0 || accountFailureReason(user) != "" {
		return LoginResult{}, ErrInvalidCredentials
	}
	return u.issueToken(ctx, user, ip)
}