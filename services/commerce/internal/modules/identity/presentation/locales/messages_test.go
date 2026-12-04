package locales

import (
	"context"
	"testing"

	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

func TestLoadBundles(t *testing.T) {
	for _, locale := range []i18n.Locale{i18n.VI, i18n.EN} {
		bundle, err := Load(locale)
		if err != nil {
			t.Fatalf("Load(%s): %v", locale, err)
		}
		if bundle[SuccessLogin] == "" || bundle[ErrorOTPInvalid] == "" {
			t.Fatalf("%s bundle is missing a required key", locale)
		}
	}
}

func TestRegisterRejectsNilCatalog(t *testing.T) {
	if err := Register(nil); err == nil {
		t.Fatal("Register(nil) must fail")
	}
}

func TestRegisterMergesBothLocales(t *testing.T) {
	catalog, err := i18n.NewCatalog(i18n.VI)
	if err != nil {
		t.Fatalf("NewCatalog: %v", err)
	}
	if err := Register(catalog); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := catalog.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestMustRegisterDefault(t *testing.T) {
	MustRegisterDefault()
	ctx := i18n.WithLocale(context.Background(), i18n.VI)
	if i18n.T(ctx, SuccessLogin) == SuccessLogin {
		t.Fatal("the default catalog must contain the Identity bundle")
	}
}
