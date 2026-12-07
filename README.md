![Laravel Go GDPR](banners/laravel-go-gdpr.png)

# Laravel Go GDPR

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-gdpr?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gdpr/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-gdpr/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gdpr/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-gdpr?style=flat-square)](LICENSE.md)

GDPR (EU General Data Protection Regulation) core for [Laravel for Go](https://go.laravel.com): the GDPR data categories (Art. 4, 9 and 10) and lawful bases (Art. 6(1)), typed on each personal data column, on top of the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine (inventory, export, anonymization, retention, audit log, consent ledger).

Go port of [jeffersongoncalves/laravel-gdpr](https://github.com/jeffersongoncalves/laravel-gdpr).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-gdpr
```

Register `gdpr.New` instead of `privacy.New`: it is the same engine (models, purposes, the `privacy_*` migrations and `privacy:*` commands), keyed with `GDPR_HASH_KEY`.

```go
import (
	"github.com/jeffersongoncalves/laravel-go-gdpr"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

laravel.Options{
	Packages: []laravel.Package{gdpr.New(func(cfg *privacy.Config) {
		cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
			gdpr.Describe(privacy.Field{Column: "email", Anonymize: privacy.Hash}, gdpr.Personal, gdpr.Contract, "billing"),
			gdpr.Describe(privacy.Field{Column: "health_notes"}, gdpr.Special, gdpr.Consent, ""),
		}}}
	})},
}
```

| Env | Default | |
|---|---|---|
| `GDPR_HASH_KEY` | `PRIVACY_HASH_KEY`, then `APP_KEY` | Key of the `Hash` strategy's HMAC-SHA256 |

## Usage

The category, lawful basis and purpose land in the inventory (`privacy:inventory`); everything else is the engine's:

```go
p := privacy.From(ctx)
p.Inventory()                        // one row per column, with category/legal_basis/purpose
p.Export(ctx, "Customer", 1)         // access / portability (Art. 15 and 20)
p.Anonymize(ctx, "Customer", 1)      // erasure (Art. 17), tombstoned and audited

gdpr.Contract.Article()              // "Art. 6(1)(b)"
gdpr.ParseLegalBasis("public_task")  // gdpr.PublicTask, true
```

Categories: `Personal`, `Special` (Art. 9), `Criminal` (Art. 10). Lawful bases: `Consent`, `Contract`, `LegalObligation`, `VitalInterests`, `PublicTask`, `LegitimateInterests`.

Errors come back as `error` (unknown model, missing record, no hash key, query errors).

Differences from the PHP package: columns are declared on a `privacy.Model` (no `#[PersonalData]` attribute or model trait), and the anonymize strategies are the engine's `privacy.Strategy`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
