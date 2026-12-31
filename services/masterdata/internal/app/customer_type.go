package app

import "strings"

// Older spreadsheets stored translated labels (sometimes both languages)
// instead of dictionary codes. Keep tenant-defined codes outside this mapping.
var customerTypes = map[string][]string{
	"PROSPECT":     {"PROSPECT", "POTENTIAL", "POTENTIALCUSTOMER", "潜在客户", "潜在", "CLIENTEPOTENCIAL"},
	"IMPORTER":     {"IMPORTER", "进口商", "IMPORTADOR"},
	"DISTRIBUTOR":  {"DISTRIBUTOR", "经销商", "DISTRIBUIDOR"},
	"END_CUSTOMER": {"ENDCUSTOMER", "终端客户", "CLIENTEFINAL"},
	"AGENT":        {"AGENT", "代理商", "AGENTE"},
	"OTHER":        {"OTHER", "其他", "OTRO"},
}

// Keep separators consistent with the ListCustomers predicate.
const typeSeparators = " _-/()（）·\t\n\r"

func typeToken(raw string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(typeSeparators, r) {
			return -1
		}
		return r
	}, strings.ToUpper(raw))
}

var customerTypeCodes = func() map[string]string {
	codes := make(map[string]string)
	for code, labels := range customerTypes {
		for _, label := range labels {
			codes[label] = code
			for _, other := range labels {
				if label != other {
					codes[label+other] = code
				}
			}
		}
	}
	return codes
}()

func canonicalCustomerType(raw string) string {
	if code, ok := customerTypeCodes[typeToken(raw)]; ok {
		return code
	}
	return strings.TrimSpace(raw)
}

func customerTypeTokens(code string) []string {
	var tokens []string
	for alias, canonical := range customerTypeCodes {
		if canonical == code {
			tokens = append(tokens, alias)
		}
	}
	return tokens
}
