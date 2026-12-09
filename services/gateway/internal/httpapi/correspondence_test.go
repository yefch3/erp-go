package httpapi

import (
	"slices"
	"testing"

	iamv1 "github.com/sgao19/erp-go/gen/go/erp/iam/v1"
)

func TestCorrespondenceDepartmentScopeRequiresCurrentAssignment(t *testing.T) {
	scope := &iamv1.VisibleEmployeesResponse{EmployeeIds: []int64{5, 8}, ScopeType: "CUSTOM"}
	for _, c := range []struct {
		name     string
		assigned bool
		scope    *iamv1.VisibleEmployeesResponse
		all      bool
		ids      []int64
		label    string
	}{
		{"missing scope", false, nil, false, []int64{5}, "SELF"},
		{"outside assignment", false, scope, false, []int64{5}, "SELF"},
		{"current assignment", true, scope, false, []int64{5, 8}, "CUSTOM"},
		{"company-wide grant", false, &iamv1.VisibleEmployeesResponse{All: true}, true, nil, "ALL"},
	} {
		t.Run(c.name, func(t *testing.T) {
			all, ids, label := correspondenceVisibility(5, c.assigned, c.scope)
			if all != c.all || !slices.Equal(ids, c.ids) || label != c.label {
				t.Fatalf("visibility = (%v, %v, %s), want (%v, %v, %s)", all, ids, label, c.all, c.ids, c.label)
			}
		})
	}
}
