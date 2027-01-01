package httpapi

import (
	"fmt"
	"testing"

	commonv1 "github.com/sgao19/erp-go/gen/go/erp/common/v1"
	prv1 "github.com/sgao19/erp-go/gen/go/erp/procurement/v1"
)

func TestPurchaseBatchSort(t *testing.T) {
	for _, tc := range []struct {
		field, dir string
		want       int64
	}{
		{"batch", "asc", 2}, {"batch", "desc", 10}, {"requiredDate", "asc", 2}, {"requiredDate", "desc", 10},
	} {
		req := &prv1.ListRequirementsRequest{ExecutionBatchView: true, Page: &commonv1.PageRequest{Page: 1, PageSize: 1}}
		calls := 0
		result, err := sortedPurchaseBatches(listOrder{tc.field, tc.dir, "zh"}, req, func() (*prv1.ListRequirementsResponse, error) {
			calls++
			id := int64(10)
			if req.Page.Page == 2 {
				id = 2
			}
			line := &prv1.Requirement{Id: id * 10, ContractId: id, ContractNo: fmt.Sprintf("CT-%d", id), RequiredDate: fmt.Sprintf("2026-01-%02d", id)}
			key := requirementGroupKey(line)
			return &prv1.ListRequirementsResponse{
				Meta:                   &commonv1.PageMeta{Total: 2},
				Requirements:           []*prv1.Requirement{line, {Id: id*10 + 1, ContractId: id, ContractNo: line.ContractNo}},
				ExecutionProgress:      map[string]*prv1.ExecutionBatchProgress{key: {TotalSpecs: 2}},
				ExecutionQuoteStatuses: map[string]string{key: "WAITING"},
			}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		key := fmt.Sprintf("CONTRACT-ID:%d", tc.want)
		if calls != 2 || result.Meta.Total != 2 || result.Meta.PageSize != 1 || len(result.Requirements) != 2 ||
			result.Requirements[0].ContractId != tc.want || result.Requirements[1].ContractId != tc.want ||
			len(result.ExecutionProgress) != 1 || result.ExecutionProgress[key].GetTotalSpecs() != 2 ||
			len(result.ExecutionQuoteStatuses) != 1 || result.ExecutionQuoteStatuses[key] != "WAITING" {
			t.Fatalf("%v: %v", tc, result)
		}
	}
}
