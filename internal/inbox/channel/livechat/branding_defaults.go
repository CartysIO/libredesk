package livechat

import "encoding/json"

// DefaultBrandingLogoURL is the Clyr mark; keep frontend livechatDefaults.js in sync.
const DefaultBrandingLogoURL = "/static/public/clyr-inbox-logo.png"

// DefaultLauncherLogoURL is the floating chat launcher on embed host pages; keep livechatDefaults.js in sync.
const DefaultLauncherLogoURL = "/static/public/clyr-launcher-support.svg"

// ApplyDefaultBrandingLogos fills empty header and launcher logo URLs (new inbox defaults).
func ApplyDefaultBrandingLogos(cfg *Config) {
	for _, branding := range []*Branding{&cfg.Branding.Light, &cfg.Branding.Dark} {
		if branding.LogoURL == "" {
			branding.LogoURL = DefaultBrandingLogoURL
		}
		if branding.Launcher.LogoURL == "" {
			branding.Launcher.LogoURL = DefaultLauncherLogoURL
		}
	}
}

// ApplyDefaultBrandingLogosJSON decodes livechat config, applies logo defaults, and re-encodes.
func ApplyDefaultBrandingLogosJSON(raw json.RawMessage) (json.RawMessage, error) {
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	ApplyDefaultBrandingLogos(&cfg)
	return json.Marshal(cfg)
}
