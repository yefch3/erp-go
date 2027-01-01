package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	commonv1 "github.com/sgao19/erp-go/gen/go/erp/common/v1"
	mdv1 "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
)

// Mirror the display-name lookups in the sales and contract lists. The lookup
// is lazy so a denied or empty list never triggers a second service request.
func (s *Server) customerSortLabel(r *http.Request, enabled bool, permission string, size int32) func(string, string) string {
	var byID, byName map[string]string
	return func(id, name string) string {
		if !enabled {
			return name
		}
		if byID == nil {
			byID = map[string]string{}
			byName = map[string]string{}
			if ok, err := s.hasPermission(r, permission); err == nil && ok {
				resp, err := s.Customers.ListCustomers(r.Context(), &mdv1.ListCustomersRequest{Page: &commonv1.PageRequest{Page: 1, PageSize: size}})
				if err == nil {
					for _, x := range resp.GetCustomers() {
						label := firstLabel(x.ShortName, x.Name)
						byID[strconv.FormatInt(x.Id, 10)] = label
						byName[strings.ToLower(strings.TrimSpace(x.Name))] = label
					}
				}
			}
		}
		return firstLabel(byID[id], byName[strings.ToLower(strings.TrimSpace(name))], name)
	}
}
