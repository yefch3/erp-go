package app

import (
	"testing"
	"time"

	"github.com/sgao19/erp-go/pkg/apierr"
)

func TestHistoricalATDRemainsSeparateFromDispatch(t *testing.T) {
	ctx, pool, tenant := deliveryTestDB(t)
	svc := New(pool, documentFilesStub{})
	quality := &deliveryQualityStub{err: apierr.Conflict("QUALITY_DELIVERY_BLOCKED", "质检未通过")}
	svc.UseDeliveryQualityGuard(quality)
	normal := deliverySchedules(t, ctx, pool, tenant, svc, 1)[0]
	manual := manualDeliverySchedule(t, ctx, pool, tenant, svc, 0, []ContractShippingCargoItem{
		{ProductName: "钢材", Quantity: "3", UomCode: "MT"},
	})
	op := Operator{ID: 1, Name: "物流"}
	details, err := svc.GetScheduleDetails(ctx, tenant, manual.ID, op)
	if err != nil {
		t.Fatal(err)
	}
	history := ProgressInput{Action: "RECORD_HISTORICAL_ATD", RouteNodeID: details.Route[0].ID,
		RouteVersion: manual.RouteVersion, ActualTime: "2026-08-12T10:00:00+08:00", Reason: "按历史提单补录"}
	got, route, _, err := svc.UpdateProgress(ctx, tenant, manual.ID, history, op)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != manual.Status || got.Atd.Valid || route[0].ActualDepartureAt.Valid || quality.contractID != 0 {
		t.Fatalf("historical ATD changed dispatch or called quality: status=%s, ATD=%v, node ATD=%v, quality contract=%d", got.Status, got.Atd.Valid, route[0].ActualDepartureAt.Valid, quality.contractID)
	}

	history.ActualTime, history.Reason = "2026-08-12T11:30:00+08:00", "按承运方记录更正"
	for range 2 {
		if _, _, _, err = svc.UpdateProgress(ctx, tenant, manual.ID, history, op); err != nil {
			t.Fatal(err)
		}
	}
	details, err = svc.GetScheduleDetails(ctx, tenant, manual.ID, op)
	if err != nil {
		t.Fatal(err)
	}
	var changes int
	var correctionFound bool
	for _, change := range details.Changes {
		if change.FieldName != "historical_atd" {
			continue
		}
		changes++
		if change.NewValue == "2026-08-12T03:30:00Z" {
			correctionFound = true
			if change.OldValue != "2026-08-12T02:00:00Z" || change.Reason != history.Reason || change.OperatorID != op.ID {
				t.Fatalf("incorrect correction audit: %+v", change)
			}
		}
	}
	if changes != 2 || !correctionFound {
		t.Fatalf("expected two historical ATD entries including a correction, got %d, correction=%v", changes, correctionFound)
	}

	for _, invalid := range []struct {
		at, code string
		nodeID   int64
	}{
		{"", "SHIPPING_HISTORICAL_ATD_INVALID", details.Route[0].ID},
		{time.Now().UTC().Add(time.Hour).Format(time.RFC3339), "SHIPPING_HISTORICAL_ATD_INVALID", details.Route[0].ID},
		{history.ActualTime, "SHIPPING_HISTORICAL_ATD_NOT_AVAILABLE", details.Route[1].ID},
	} {
		in := history
		in.ActualTime, in.RouteNodeID = invalid.at, invalid.nodeID
		if _, _, _, err = svc.UpdateProgress(ctx, tenant, manual.ID, in, op); errorCode(err) != invalid.code {
			t.Fatalf("expected %s, got %v", invalid.code, err)
		}
	}
	svc.UseAccessControl(scopesStub{visibility: Visibility{EmployeeIDs: []int64{2}}}, nil)
	if _, _, _, err = svc.UpdateProgress(ctx, tenant, manual.ID, history, Operator{ID: 2}); errorCode(err) != "SHIPPING_NOT_FOUND" {
		t.Fatalf("out-of-scope operator could update history: %v", err)
	}
	svc.UseAccessControl(nil, nil)

	history.Action = "DEPART"
	if _, _, _, err = svc.UpdateProgress(ctx, tenant, manual.ID, history, op); errorCode(err) != "QUALITY_DELIVERY_CONTRACT_LINK_REQUIRED" {
		t.Fatalf("history bypassed first-dispatch contract validation: %v", err)
	}
	details, err = svc.GetScheduleDetails(ctx, tenant, normal.ID, op)
	if err != nil {
		t.Fatal(err)
	}
	history.Action, history.RouteNodeID, history.RouteVersion = "RECORD_HISTORICAL_ATD", details.Route[0].ID, normal.RouteVersion
	if _, _, _, err = svc.UpdateProgress(ctx, tenant, normal.ID, history, op); errorCode(err) != "SHIPPING_HISTORICAL_ATD_NOT_AVAILABLE" {
		t.Fatalf("normal schedule unexpectedly accepted a historical ATD: %v", err)
	}
	history.Action = "DEPART"
	if _, _, _, err = svc.UpdateProgress(ctx, tenant, normal.ID, history, op); errorCode(err) != "QUALITY_DELIVERY_BLOCKED" {
		t.Fatalf("normal dispatch bypassed quality: %v", err)
	}
	quality.err = nil
	got, route, _, err = svc.UpdateProgress(ctx, tenant, normal.ID, history, op)
	if err != nil || !got.Atd.Valid || !route[0].ActualDepartureAt.Valid || got.Status != "SAILED" {
		t.Fatalf("normal dispatch did not record operational ATD after quality passed: status=%s ATD=%v err=%v", got.Status, got.Atd.Valid, err)
	}
}
