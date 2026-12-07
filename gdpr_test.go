package gdpr_test

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-gdpr"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func newApp(t *testing.T, env map[string]string) context.Context {
	t.Helper()
	env["APP_KEY"] = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	env["DATABASE_URL"] = "sqlite::memory:"
	ctx := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{gdpr.New(func(cfg *privacy.Config) {
			cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
				gdpr.Describe(privacy.Field{Column: "email", Anonymize: privacy.Hash}, "", gdpr.Contract, "billing"),
				gdpr.Describe(privacy.Field{Column: "health_notes"}, gdpr.Special, gdpr.Consent, ""),
			}}}
		})},
	}, laraveltest.Env(env), laraveltest.RefreshDatabase).Context()
	if err := schema.Create(ctx, "customers", func(t *schema.Blueprint) {
		t.ID()
		t.String("email").Nullable()
		t.String("health_notes").Nullable()
	}); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestInventoryHasGdprDetails(t *testing.T) {
	rows := privacy.From(newApp(t, map[string]string{})).Inventory()
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0]["legal_basis"] != "contract" || rows[0]["purpose"] != "billing" || rows[0]["category"] != "" {
		t.Errorf("email = %v", rows[0])
	}
	if rows[1]["category"] != "special" || rows[1]["legal_basis"] != "consent" {
		t.Errorf("health_notes = %v", rows[1])
	}
}

func anonymized(t *testing.T, env map[string]string) any {
	t.Helper()
	ctx := newApp(t, env)
	id, err := db.Table("customers").InsertGetID(ctx, db.Values{"email": "ana@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := privacy.From(ctx).Anonymize(ctx, "Customer", id); err != nil {
		t.Fatal(err)
	}
	row, err := db.Table("customers").Where("id", "=", id).Pluck[string](ctx, "email")
	if err != nil || len(row) != 1 {
		t.Fatal(row, err)
	}
	return row[0]
}

func TestGdprHashKey(t *testing.T) {
	if got := anonymized(t, map[string]string{"GDPR_HASH_KEY": "gdpr-key", "PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("ana@example.com", "gdpr-key") {
		t.Errorf("email = %v, want the GDPR_HASH_KEY hash", got)
	}
	if got := anonymized(t, map[string]string{"PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("ana@example.com", "other") {
		t.Errorf("email = %v, want the PRIVACY_HASH_KEY fallback", got)
	}
}

func TestLegalBasis(t *testing.T) {
	if gdpr.Contract.Article() != "Art. 6(1)(b)" || gdpr.LegitimateInterests.Article() != "Art. 6(1)(f)" {
		t.Error("articles")
	}
	if b, ok := gdpr.ParseLegalBasis("public_task"); !ok || b != gdpr.PublicTask {
		t.Error("parse")
	}
	if _, ok := gdpr.ParseLegalBasis("nope"); ok {
		t.Error("parse unknown")
	}
}
