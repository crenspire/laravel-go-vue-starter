// Package present turns models into the props the frontend's pages expect, as CONTRACT.md
// describes them.
package present

import (
	"context"
	"strconv"
	"time"

	"github.com/crenspire/laravel-go-activitylog"
	"github.com/crenspire/laravel-go-permission"
	"github.com/crenspire/laravel-go-twofactor"
	"go.laravel.com/model"

	"app/models"
)

// User is a user as pages receive it.
type User struct {
	ID               int64      `json:"id"`
	Name             string     `json:"name"`
	Email            string     `json:"email"`
	EmailVerifiedAt  *time.Time `json:"email_verified_at"`
	Avatar           *string    `json:"avatar"`
	TwoFactorEnabled bool       `json:"two_factor_enabled"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// AdminUser is a user with their roles, for the admin pages.
type AdminUser struct {
	User
	Roles []string `json:"roles"`
}

// Causer names who caused an activity.
type Causer struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Activity is an activity log entry as pages receive it.
type Activity struct {
	ID          int64          `json:"id"`
	LogName     string         `json:"log_name"`
	Description string         `json:"description"`
	Event       *string        `json:"event"`
	SubjectType *string        `json:"subject_type"`
	SubjectID   *string        `json:"subject_id"`
	Causer      *Causer        `json:"causer"`
	Properties  map[string]any `json:"properties"`
	CreatedAt   time.Time      `json:"created_at"`
}

// NewUser presents a user without checking two-factor authentication.
func NewUser(u *models.User) User {
	return User{
		ID:              u.ID,
		Name:            u.Name,
		Email:           u.Email,
		EmailVerifiedAt: u.EmailVerifiedAt,
		Avatar:          u.Avatar,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}

// CurrentUser presents the logged-in user, with whether they turned on two-factor
// authentication, or returns nil for a guest.
func CurrentUser(ctx context.Context) (*User, error) {
	u := models.CurrentUser(ctx)
	if u == nil {
		return nil, nil
	}
	user := NewUser(u)
	enabled, err := twofactor.IsEnabled(ctx, u)
	if err != nil {
		return nil, err
	}
	user.TwoFactorEnabled = enabled

	return &user, nil
}

// NewAdminUser presents a user with their roles.
func NewAdminUser(ctx context.Context, u *models.User) (AdminUser, error) {
	roles, err := permission.RolesOf(ctx, u)
	if err != nil {
		return AdminUser{}, err
	}
	if roles == nil {
		roles = []string{}
	}

	return AdminUser{User: NewUser(u), Roles: roles}, nil
}

// AdminUsers presents users with their roles.
func AdminUsers(ctx context.Context, users []models.User) ([]AdminUser, error) {
	out := make([]AdminUser, 0, len(users))
	for i := range users {
		user, err := NewAdminUser(ctx, &users[i])
		if err != nil {
			return nil, err
		}
		out = append(out, user)
	}

	return out, nil
}

// Activities presents activity log entries, loading the users who caused them in one query.
func Activities(ctx context.Context, activities []activitylog.Activity) ([]Activity, error) {
	userType := model.MorphName[models.User]()
	var ids []int64
	for _, a := range activities {
		if a.CauserType != nil && *a.CauserType == userType && a.CauserID != nil {
			if id, err := strconv.ParseInt(*a.CauserID, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
	}

	names := map[string]string{}
	if len(ids) > 0 {
		users, err := model.Query[models.User]().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, u := range users {
			names[strconv.FormatInt(u.ID, 10)] = u.Name
		}
	}

	out := make([]Activity, 0, len(activities))
	for _, a := range activities {
		item := Activity{
			ID:          a.ID,
			LogName:     a.LogName,
			Description: a.Description,
			Event:       a.Event,
			SubjectType: a.SubjectType,
			SubjectID:   a.SubjectID,
			Properties:  a.Properties.V,
			CreatedAt:   a.CreatedAt,
		}
		if item.Properties == nil {
			item.Properties = map[string]any{}
		}
		if a.CauserID != nil {
			if name, ok := names[*a.CauserID]; ok {
				id, _ := strconv.ParseInt(*a.CauserID, 10, 64)
				item.Causer = &Causer{ID: id, Name: name}
			}
		}
		out = append(out, item)
	}

	return out, nil
}

// Access returns the user's roles and every permission they have, directly or through their
// roles. Holders of the super admin role pass every check, so they get every permission.
func Access(ctx context.Context, u *models.User) (roles, permissions []string, err error) {
	roles, err = permission.RolesOf(ctx, u)
	if err != nil {
		return nil, nil, err
	}
	for _, role := range roles {
		if role == models.RoleSuperAdmin {
			all, err := permission.AllPermissions(ctx)
			if err != nil {
				return nil, nil, err
			}
			for _, p := range all {
				permissions = append(permissions, p.Name)
			}

			return roles, permissions, nil
		}
	}
	permissions, err = permission.PermissionsOf(ctx, u)
	if err != nil {
		return nil, nil, err
	}
	if roles == nil {
		roles = []string{}
	}
	if permissions == nil {
		permissions = []string{}
	}

	return roles, permissions, nil
}
