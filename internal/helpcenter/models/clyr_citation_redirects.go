package models

import "strings"

// clyrLegacyStarlightPath maps legacy Help Center article slugs (Pylon-era) to
// Starlight paths on knowledge.clyr.io. Keep in sync with clyr-knowledge/export/redirect-map.json.
var clyrLegacyStarlightPath = map[string]string{
	"accounts-payable-tutorial":                       "/bill-pay/bill-lifecycle/",
	"accounts-payable-usage":                          "/bill-pay/bill-lifecycle/",
	"using-clyr-s-ap-module-to-make-payments-billpay": "/bill-pay/pay-a-bill/",
	"receipt-capture-tutorial":                        "/card-expenses/capture-receipts/",
	"how-to-use-the-clyr-chrome-extension":            "/card-expenses/capture-receipts/",
	"card-expense-management-tutorial":                "/card-expenses/manage-card-expenses/",
	"setting-up-amex-real-time-expense-notifications": "/card-expenses/amex-real-time-notifications/",
	"custom-fields-tutorial":                          "/card-expenses/custom-fields/",
	"employee-reimbursements-tutorial":                "/reimbursements/employee-reimbursements/",
	"report-builder-tutorial":                         "/reports/build-reports/",
}

func clyrLegacyStarlightURL(site, articleSlug string) string {
	path, ok := clyrLegacyStarlightPath[articleSlug]
	if !ok {
		return ""
	}
	site = strings.TrimRight(strings.TrimSpace(site), "/")
	if site == "" {
		return ""
	}
	return site + path
}
