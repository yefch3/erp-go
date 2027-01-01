package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	prv1 "github.com/sgao19/erp-go/gen/go/erp/procurement/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Keep the entire original row for rendering, including optional custom fields.
type inquirySortRow struct {
	Number, DisplayInquiryNo, CustomerDisplayName, Owner, SubmittedAt, State, PersonalQuoteStatus string
	ProcurementCount, LogisticsCount                                                              int
	Body                                                                                          struct{ CustomerID, Customer, Delivery, LoadingPort, DestinationPort string }
	raw                                                                                           json.RawMessage
}

func (s *Server) sortedInquiries(w http.ResponseWriter, r *http.Request, order listOrder, data []byte) {
	var cmd struct {
		Action  string `json:"action"`
		View    string `json:"view"`
		Keyword string `json:"keyword"`
		State   string `json:"state"`
		Page    int32  `json:"page"`
		Size    int32  `json:"size"`
	}
	if json.Unmarshal(data, &cmd) != nil || cmd.Action != "list" {
		s.writeError(w, 400, "INQUIRY_INPUT", "Sorting requires a list request")
		return
	}
	type row = *inquirySortRow
	type result struct {
		Items []row
		Total int64
	}
	customerLabel := s.customerSortLabel(r, order.field == "customerShort" && (cmd.View == "SALES" || cmd.View == "QUOTATIONS"), "sales:inquiry:read", 200)
	columns := orderFields[row]{
		"number": func(x row) sortValue {
			return labelValue(firstLabel(x.DisplayInquiryNo, strings.Replace(x.Number, "SC-", "INQ-", 1)))
		},
		"procurementCustomer": func(x row) sortValue { return labelValue(firstLabel(x.CustomerDisplayName, x.Body.Customer)) },
		"customerShort":       func(x row) sortValue { return labelValue(customerLabel(x.Body.CustomerID, x.Body.Customer)) },
		"customer":            func(x row) sortValue { return labelValue(x.Body.Customer) },
		"owner":               func(x row) sortValue { return labelValue(x.Owner) },
		"delivery":            func(x row) sortValue { return labelValue(x.Body.Delivery) },
		"loadingPort":         func(x row) sortValue { return labelValue(x.Body.LoadingPort) },
		"destinationPort":     func(x row) sortValue { return labelValue(x.Body.DestinationPort) },
		"submittedAt":         func(x row) sortValue { return dateValue(x.SubmittedAt) },
		"status": func(x row) sortValue {
			if x.PersonalQuoteStatus != "" {
				return workflowValue(x.PersonalQuoteStatus, "WAITING MY_QUOTED UPDATED")
			}
			state := x.State
			if state != "UNSUBMITTED" && state != "WITHDRAWN" {
				state = "INQUIRING"
				if x.ProcurementCount+x.LogisticsCount > 0 {
					state = "HAS_QUOTES"
				}
			}
			return workflowValue(state, "UNSUBMITTED INQUIRING HAS_QUOTES WITHDRAWN")
		},
	}
	fetch := func(p, n int32) (*result, error) {
		cmd.Page, cmd.Size = p, n
		payload, err := json.Marshal(cmd)
		if err != nil {
			return nil, err
		}
		resp, err := s.Sourcing.InquiryWorkspace(r.Context(), &prv1.InquiryWorkspaceRequest{CommandJson: string(payload)}, grpc.MaxCallRecvMsgSize(16*1024*1024))
		if err != nil {
			return nil, err
		}
		var page struct {
			Items []json.RawMessage
			Total int64
		}
		if json.Unmarshal([]byte(resp.GetResultJson()), &page) != nil {
			return nil, status.Error(codes.Internal, "invalid inquiry page")
		}
		out := &result{Total: page.Total}
		for _, raw := range page.Items {
			x := &inquirySortRow{raw: raw}
			if json.Unmarshal(raw, x) != nil {
				return nil, status.Error(codes.Internal, "invalid inquiry row")
			}
			out.Items = append(out.Items, x)
		}
		return out, nil
	}
	out, err := sortedList(order, cmd.Page, cmd.Size, columns, fetch, func(v *result) ([]row, int64) { return v.Items, v.Total }, func(v *result, rows []row) { v.Items = rows })
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	items := make([]json.RawMessage, len(out.Items))
	for i, x := range out.Items {
		items[i] = x.raw
	}
	body, err := json.Marshal(map[string]any{"items": items, "total": out.Total})
	if err != nil {
		s.writeError(w, 500, "INQUIRY_OUTPUT", "Invalid inquiry data")
		return
	}
	writeRawData(w, string(body))
}
