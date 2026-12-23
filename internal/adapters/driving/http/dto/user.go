package dto

import "github.com/efangly/smtrack-authentication/internal/core/domain"

// CreateUserRequest represents the create user request body
type CreateUserRequest struct {
	ID       string      `json:"id,omitempty"`
	WardID   string      `json:"wardId" validate:"required,max=100"`
	Username string      `json:"username" validate:"required,max=40"`
	Password string      `json:"password" validate:"required,min=4,max=20"`
	Status   *bool       `json:"status,omitempty"`
	Role     domain.Role `json:"role,omitempty"`
	Display  *string     `json:"display,omitempty" validate:"omitempty,min=1,max=50"`
	Pic      *string     `json:"pic,omitempty" validate:"omitempty,max=255"`
	Comment  *string     `json:"comment,omitempty" validate:"omitempty,max=255"`
	CreateBy *string     `json:"createBy,omitempty" validate:"omitempty,max=50"`
}

// ToUser converts the DTO to a domain User
func (r *CreateUserRequest) ToUser() *domain.User {
	user := &domain.User{
		ID:       r.ID,
		WardID:   r.WardID,
		Username: r.Username,
		Password: r.Password,
		Role:     r.Role,
		Display:  r.Display,
		Pic:      r.Pic,
		Comment:  r.Comment,
		CreateBy: r.CreateBy,
	}
	if r.Status != nil {
		user.Status = *r.Status
	} else {
		user.Status = true
	}
	if r.Role == "" {
		user.Role = domain.RoleGuest
	}
	return user
}

// RegisterRequest represents the body of the public /auth/register endpoint.
// It has no id, role, status or createBy field: an unauthenticated caller must
// not be able to choose them.
type RegisterRequest struct {
	WardID   string  `json:"wardId,omitempty" validate:"omitempty,max=100"`
	Username string  `json:"username" validate:"required,max=40"`
	Password string  `json:"password" validate:"required,min=4,max=20"`
	Display  *string `json:"display,omitempty" validate:"omitempty,min=1,max=50"`
	Pic      *string `json:"pic,omitempty" validate:"omitempty,max=255"`
	Comment  *string `json:"comment,omitempty" validate:"omitempty,max=255"`
}

// ToPublicUser converts the DTO to a domain User, forcing the guest role and
// falling back to the default guest ward when none was sent.
func (r *RegisterRequest) ToPublicUser() *domain.User {
	wardID := r.WardID
	if wardID == "" {
		wardID = domain.DefaultGuestWardID
	}
	return &domain.User{
		WardID:   wardID,
		Username: r.Username,
		Password: r.Password,
		Role:     domain.RoleGuest,
		Status:   true,
		Display:  r.Display,
		Pic:      r.Pic,
		Comment:  r.Comment,
	}
}

// UpdateUserRequest represents the update user request body.
// Password is intentionally absent: it would be written to the database
// unhashed. Use PATCH /auth/reset/:username instead.
type UpdateUserRequest struct {
	WardID   *string      `json:"wardId,omitempty"`
	Username *string      `json:"username,omitempty"`
	Status   *bool        `json:"status,omitempty"`
	Role     *domain.Role `json:"role,omitempty"`
	Display  *string      `json:"display,omitempty"`
	Pic      *string      `json:"pic,omitempty"`
	Comment  *string      `json:"comment,omitempty"`
}

// ToMap converts the update DTO to a map for partial update
func (r *UpdateUserRequest) ToMap() map[string]any {
	data := make(map[string]any)
	if r.WardID != nil {
		data["wardId"] = *r.WardID
	}
	if r.Username != nil {
		data["username"] = *r.Username
	}
	if r.Status != nil {
		data["status"] = *r.Status
	}
	if r.Role != nil {
		data["role"] = string(*r.Role)
	}
	if r.Display != nil {
		data["display"] = *r.Display
	}
	if r.Pic != nil {
		data["pic"] = *r.Pic
	}
	if r.Comment != nil {
		data["comment"] = *r.Comment
	}
	return data
}
