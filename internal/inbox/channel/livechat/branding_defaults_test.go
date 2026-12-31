package livechat

import (
	"encoding/json"
	"testing"
)

func TestApplyDefaultBrandingLogosFillsEmptyOnly(t *testing.T) {
	var cfg Config
	if err := json.Unmarshal([]byte(`{
		"branding":{
			"light":{"logo_url":"","launcher":{"logo_url":""}},
			"dark":{"logo_url":"https://example.com/dark.png","launcher":{"logo_url":""}}
		}
	}`), &cfg); err != nil {
		t.Fatal(err)
	}
	ApplyDefaultBrandingLogos(&cfg)
	if cfg.Branding.Light.LogoURL != DefaultBrandingLogoURL {
		t.Fatalf("light logo = %q", cfg.Branding.Light.LogoURL)
	}
	if cfg.Branding.Light.Launcher.LogoURL != DefaultLauncherLogoURL {
		t.Fatalf("light launcher logo = %q", cfg.Branding.Light.Launcher.LogoURL)
	}
	if cfg.Branding.Dark.LogoURL != "https://example.com/dark.png" {
		t.Fatalf("dark logo = %q", cfg.Branding.Dark.LogoURL)
	}
	if cfg.Branding.Dark.Launcher.LogoURL != DefaultLauncherLogoURL {
		t.Fatalf("dark launcher logo = %q", cfg.Branding.Dark.Launcher.LogoURL)
	}
}

func TestApplyDefaultBrandingLogosJSON(t *testing.T) {
	out, err := ApplyDefaultBrandingLogosJSON(json.RawMessage(`{"branding":{"light":{},"dark":{}}}`))
	if err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err := json.Unmarshal(out, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Branding.Light.LogoURL != DefaultBrandingLogoURL {
		t.Fatalf("light logo = %q", cfg.Branding.Light.LogoURL)
	}
}
