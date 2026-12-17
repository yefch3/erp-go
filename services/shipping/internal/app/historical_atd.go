package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/services/shipping/internal/store"
)

// The schedule row is already locked by UpdateProgress. Historical dates are
// append-only and never supply the operational ATD or a dispatch status.
func recordHistoricalATD(ctx context.Context, tx pgx.Tx, q *store.Queries, schedule store.ShippingSchedule, node store.ShippingRouteNode, in ProgressInput, op Operator) error {
	if node.NodeType != "ORIGIN" || schedule.ContractHandoffID == nil {
		return apierr.Conflict("SHIPPING_HISTORICAL_ATD_NOT_AVAILABLE", "只有历史补录物流单的起运港可以补录实际离港时间")
	}
	var isManual bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM manual_shipping_orders WHERE tenant_id=$1 AND handoff_id=$2
	)`, schedule.TenantID, *schedule.ContractHandoffID).Scan(&isManual)
	if err != nil {
		return err
	}
	if !isManual {
		return apierr.Conflict("SHIPPING_HISTORICAL_ATD_NOT_AVAILABLE", "只有历史补录物流单的起运港可以补录实际离港时间")
	}
	actual, err := parseTimestamp(in.ActualTime, "历史实际离港时间")
	if err != nil {
		return err
	}
	if !actual.Valid || actual.Time.After(time.Now()) {
		return apierr.Invalid("SHIPPING_HISTORICAL_ATD_INVALID", "请填写已发生的实际离港时间")
	}
	if node.ActualArrivalAt.Valid && actual.Time.Before(node.ActualArrivalAt.Time) {
		return apierr.Invalid("SHIPPING_HISTORICAL_ATD_BEFORE_ARRIVAL", "实际离港时间不能早于同一港口的实际到港时间")
	}
	nodes, err := q.ListRouteNodes(ctx, store.ListRouteNodesParams{TenantID: schedule.TenantID, ScheduleID: schedule.ID})
	if err != nil {
		return err
	}
	for _, next := range nodes {
		if next.SequenceNo > node.SequenceNo && next.NodeStatus != "SKIPPED" &&
			(next.ActualArrivalAt.Valid && actual.Time.After(next.ActualArrivalAt.Time) ||
				next.ActualDepartureAt.Valid && actual.Time.After(next.ActualDepartureAt.Time)) {
			return apierr.Invalid("SHIPPING_HISTORICAL_ATD_AFTER_NEXT_PORT", "实际离港时间不能晚于后续港口已记录的实际时间")
		}
	}
	var previous string
	err = tx.QueryRow(ctx, `SELECT new_value FROM shipping_schedule_changes
		WHERE tenant_id=$1 AND schedule_id=$2 AND field_name='historical_atd'
		ORDER BY id DESC LIMIT 1`, schedule.TenantID, schedule.ID).Scan(&previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return addChange(ctx, q, schedule.TenantID, schedule.ID, "DATE", "historical_atd", previous, actual.Time.UTC().Format(time.RFC3339Nano), in.Reason, op)
}
