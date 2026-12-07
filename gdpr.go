// Package gdpr is the GDPR (EU General Data Protection Regulation) core for Laravel for Go, on the
// laravel-go-privacy engine: the GDPR data categories and lawful bases, typed on each personal
// data column, and the engine keyed with GDPR_HASH_KEY.
//
// Inventory, export, anonymization, retention, the audit log and the consent ledger are the
// engine's: resolve it with privacy.From(ctx).
package gdpr

import (
	"maps"

	laravel "go.laravel.com"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// DataCategory is a personal data category.
type DataCategory string

const (
	// Personal is Art. 4(1).
	Personal DataCategory = "personal"
	// Special is Art. 9(1): racial or ethnic origin, political opinions, religion, trade union
	// membership, genetic, biometric, health, sex life or sexual orientation.
	Special DataCategory = "special"
	// Criminal is Art. 10: criminal convictions and offences.
	Criminal DataCategory = "criminal"
)

// LegalBasis is a lawful basis for processing (Art. 6(1)); special categories also need an
// Art. 9(2) condition.
type LegalBasis string

const (
	Consent             LegalBasis = "consent"
	Contract            LegalBasis = "contract"
	LegalObligation     LegalBasis = "legal_obligation"
	VitalInterests      LegalBasis = "vital_interests"
	PublicTask          LegalBasis = "public_task"
	LegitimateInterests LegalBasis = "legitimate_interests"
)

var articles = map[LegalBasis]string{
	Consent:             "Art. 6(1)(a)",
	Contract:            "Art. 6(1)(b)",
	LegalObligation:     "Art. 6(1)(c)",
	VitalInterests:      "Art. 6(1)(d)",
	PublicTask:          "Art. 6(1)(e)",
	LegitimateInterests: "Art. 6(1)(f)",
}

// Article is the article and point of the regulation, such as "Art. 6(1)(b)" ("" for an unknown
// basis).
func (b LegalBasis) Article() string { return articles[b] }

// ParseLegalBasis returns the basis named value, and whether it is one.
func ParseLegalBasis(value string) (LegalBasis, bool) {
	_, ok := articles[LegalBasis(value)]
	return LegalBasis(value), ok
}

// Describe returns f with the GDPR details (category, legal_basis, purpose) the inventory
// (privacy:inventory) shows. Empty values are left out; purpose is Art. 5(1)(b), purpose
// limitation.
func Describe(f privacy.Field, category DataCategory, basis LegalBasis, purpose string) privacy.Field {
	details := maps.Clone(f.Details)
	if details == nil {
		details = map[string]string{}
	}
	for k, v := range map[string]string{"category": string(category), "legal_basis": string(basis), "purpose": purpose} {
		if v != "" {
			details[k] = v
		}
	}
	f.Details = details
	return f
}

// Package is the privacy engine with the hash key from GDPR_HASH_KEY (then PRIVACY_HASH_KEY,
// then APP_KEY). Register it instead of privacy.New.
type Package struct {
	configure []func(cfg *privacy.Config)
}

// New returns the package. configure runs after the env vars, as on privacy.New.
func New(configure ...func(cfg *privacy.Config)) *Package {
	return &Package{configure: configure}
}

// Register registers the privacy engine (services, migrations, privacy:* commands).
func (p *Package) Register(app *laravel.Registrar) error {
	configure := p.configure
	if key := app.Env().String("GDPR_HASH_KEY", ""); key != "" {
		configure = append([]func(cfg *privacy.Config){func(cfg *privacy.Config) { cfg.HashKey = key }}, p.configure...)
	}
	return privacy.New(configure...).Register(app)
}
