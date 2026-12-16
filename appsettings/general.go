// Package appsettings holds the application's settings groups, which the settings package
// stores in the database so administrators can change them without a deploy.
package appsettings

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// General holds the settings on the admin settings page.
type General struct {
	SiteName            string `json:"site_name"`
	RegistrationEnabled bool   `json:"registration_enabled"`
	Announcement        string `json:"announcement"`
}

func (General) Group() string { return "general" }

// Defaults fills the settings that have no row yet.
func (General) Defaults() General {
	return General{SiteName: "Laravel", RegistrationEnabled: true}
}

func (g *General) Rules() validation.Rules {
	return validation.For(g,
		rule.Field(&g.SiteName, rule.Required, rule.Max(255)),
		rule.Field(&g.Announcement, rule.Max(500)),
	)
}
