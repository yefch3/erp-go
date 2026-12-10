// Package app contains shipping schedule use cases and business validation.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/pkg/pgdb"
	"github.com/sgao19/erp-go/services/shipping/internal/store"
)

const SchemaVersion int32 = 20

type Approvals interface {
	Submit(context.Context, ApprovalSubmission) (int64, error)
}
type ApprovalSubmission struct {
	BizType               string
	BizID                 int64
	BizNo, Summary        string
	SubmitterID           int64
	SubmitterName, Amount string
}

type databasePinger interface{ Ping(context.Context) error }

type Service struct {
	contractGuard   ContractGuard
	deliveryQuality DeliveryQualityGuard
	// 按角色找人（E2 提单提醒的收件人来源）。
	directory        Directory
	db               databasePinger
	pool             *pgxpool.Pool
	q                *store.Queries
	files            Files
	log              *slog.Logger
	reminderNotifier ReminderNotifier
	reminderWake     chan struct{}
	scopes           Scopes
	customerAccess   CustomerAccess
	approvals        Approvals
	holidayClient    *http.Client
	holidayBaseURL   string
}

func (s *Service) UseApprovals(a Approvals) { s.approvals = a }

// New accepts the small pinger interface so the readiness check remains easy
// to unit test. Schedule commands require the production pgx pool.
func New(db databasePinger, fileStores ...Files) *Service {
	s := &Service{db: db, log: slog.Default(), reminderWake: make(chan struct{}, 1), holidayClient: &http.Client{Timeout: 8 * time.Second}, holidayBaseURL: "https://calendar.google.com/calendar/ical/"}
	if pool, ok := db.(*pgxpool.Pool); ok {
		s.pool, s.q = pool, store.New(pool)
	}
	if len(fileStores) > 0 {
		s.files = fileStores[0]
	}
	return s
}

func (s *Service) UseLogger(log *slog.Logger) {
	if log != nil {
		s.log = log
	}
}

func (s *Service) ModuleStatus(ctx context.Context) error { return s.db.Ping(ctx) }

type Operator struct {
	ID   int64
	Name string
}

type ScheduleInput struct {
	ContractID, CustomerID, CarrierID, ContractHandoffID int64
	LoadingPortID, DischargePortID                       int64
	ContractNo, CustomerName, CarrierForwarder           string
	VesselName, VoyageNo, PortOfLoading, PortOfDischarge string
	LoadingPortCode, LoadingPortTimezone                 string
	DischargePortCode, DischargePortTimezone             string
	ETD, ATD, ETA, ATA                                   string
	BookingNo, BillOfLadingNo                            string
	WarehouseEntryDate, CustomsDeclarationDate           string
	FreightCurrency, FreightAmount                       string
	ResponsibleEmployeeID                                int64
	ResponsibleName, Remark                              string
}

type ListFilter struct {
	Keyword, Status, PortOfLoading, PortOfDischarge string
	ETDFrom, ETDTo, ETAFrom, ETATo                  string
	Page, PageSize                                  int32
	ScopeAll                                        bool
	VisibleEmployeeIDs, VisibleCustomerIDs          []int64
}

func parseDate(value, field string, required bool) (pgtype.Date, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		if required {
			return pgtype.Date{}, apierr.Invalid("SHIPPING_REQUIRED_FIELDS", field+"必填")
		}
		return pgtype.Date{}, nil
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return pgtype.Date{}, apierr.Invalid("SHIPPING_DATE_INVALID", field+"必须是 YYYY-MM-DD 日期")
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

func dateDifferenceDays(oldDate, newDate pgtype.Date) int32 {
	if !oldDate.Valid || !newDate.Valid {
		return 0
	}
	return int32(newDate.Time.Sub(oldDate.Time).Hours() / 24)
}

func validateInput(in ScheduleInput) (store.CreateScheduleParams, error) {
	return validateScheduleInput(in, true)
}

func validateScheduleInput(in ScheduleInput, requireDates bool) (store.CreateScheduleParams, error) {
	in.VesselName = strings.TrimSpace(in.VesselName)
	in.VoyageNo = strings.TrimSpace(in.VoyageNo)
	in.PortOfLoading = strings.TrimSpace(in.PortOfLoading)
	in.PortOfDischarge = strings.TrimSpace(in.PortOfDischarge)
	in.ResponsibleName = strings.TrimSpace(in.ResponsibleName)
	if in.PortOfLoading == "" ||
		in.PortOfDischarge == "" || in.ResponsibleEmployeeID == 0 || in.ResponsibleName == "" {
		return store.CreateScheduleParams{}, apierr.Invalid(
			"SHIPPING_REQUIRED_FIELDS", "起运港、目的港和负责人必填")
	}
	etd, err := parseDate(in.ETD, "ETD", requireDates)
	if err != nil {
		return store.CreateScheduleParams{}, err
	}
	eta, err := parseDate(in.ETA, "ETA", requireDates)
	if err != nil {
		return store.CreateScheduleParams{}, err
	}
	if eta.Valid && etd.Valid && eta.Time.Before(etd.Time) {
		return store.CreateScheduleParams{}, apierr.Invalid("SHIPPING_ETA_BEFORE_ETD", "ETA 不能早于 ETD")
	}
	if _, err = parseDate(in.WarehouseEntryDate, "进仓日期", false); err != nil {
		return store.CreateScheduleParams{}, err
	}
	if _, err = parseDate(in.CustomsDeclarationDate, "报关日期", false); err != nil {
		return store.CreateScheduleParams{}, err
	}
	var contractID, customerID, carrierID *int64
	if in.ContractID > 0 {
		contractID = &in.ContractID
	}
	if in.CustomerID > 0 {
		customerID = &in.CustomerID
	}
	if in.CarrierID > 0 {
		carrierID = &in.CarrierID
	}
	var loadingPortID, dischargePortID *int64
	if in.LoadingPortID > 0 {
		loadingPortID = &in.LoadingPortID
	}
	if in.DischargePortID > 0 {
		dischargePortID = &in.DischargePortID
	}
	if strings.TrimSpace(in.LoadingPortTimezone) == "" {
		in.LoadingPortTimezone = "UTC"
	}
	if strings.TrimSpace(in.DischargePortTimezone) == "" {
		in.DischargePortTimezone = "UTC"
	}
	return store.CreateScheduleParams{
		ContractID: contractID, ContractNo: strings.TrimSpace(in.ContractNo),
		CustomerID: customerID, CustomerName: strings.TrimSpace(in.CustomerName),
		CarrierID: carrierID, CarrierForwarder: strings.TrimSpace(in.CarrierForwarder), VesselName: in.VesselName,
		VoyageNo: in.VoyageNo, PortOfLoading: in.PortOfLoading,
		PortOfDischarge: in.PortOfDischarge, Etd: etd, Eta: eta,
		ResponsibleEmployeeID: in.ResponsibleEmployeeID, ResponsibleName: in.ResponsibleName,
		Remark: strings.TrimSpace(in.Remark), LoadingPortID: loadingPortID,
		LoadingPortCode: strings.TrimSpace(in.LoadingPortCode), LoadingPortTimezone: strings.TrimSpace(in.LoadingPortTimezone),
		DischargePortID: dischargePortID, DischargePortCode: strings.TrimSpace(in.DischargePortCode),
		DischargePortTimezone: strings.TrimSpace(in.DischargePortTimezone),
		BookingNo:             strings.TrimSpace(in.BookingNo), BillOfLadingNo: strings.TrimSpace(in.BillOfLadingNo),
		WarehouseEntryDate: strings.TrimSpace(in.WarehouseEntryDate), CustomsDeclarationDate: strings.TrimSpace(in.CustomsDeclarationDate),
		FreightCurrency: strings.ToUpper(strings.TrimSpace(in.FreightCurrency)), FreightAmount: strings.TrimSpace(in.FreightAmount),
	}, nil
}

func (s *Service) rejectDuplicate(ctx context.Context, q *store.Queries, tenantID, excludeID int64, p store.CreateScheduleParams, confirmed bool) error {
	if confirmed || strings.TrimSpace(p.VesselName) == "" || strings.TrimSpace(p.VoyageNo) == "" {
		return nil
	}
	rows, err := q.FindPossibleDuplicates(ctx, store.FindPossibleDuplicatesParams{
		TenantID: tenantID, VesselName: p.VesselName, VoyageNo: p.VoyageNo,
		PortOfLoading: p.PortOfLoading, Etd: p.Etd, ID: excludeID,
	})
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	numbers := make([]string, len(rows))
	for i, row := range rows {
		numbers[i] = row.ScheduleNo
	}
	return apierr.Conflict("SHIPPING_POSSIBLE_DUPLICATE",
		"发现可能重复的船期（"+strings.Join(numbers, "、")+"），请确认后继续")
}

func (s *Service) CreateSchedule(ctx context.Context, tenantID int64, in ScheduleInput, op Operator, confirmed bool) (store.ShippingSchedule, error) {
	if in.ContractHandoffID != 0 {
		if err := s.checkHandoffExecution(ctx, tenantID, in.ContractHandoffID); err != nil {
			return store.ShippingSchedule{}, err
		}
		handoff, err := s.q.GetContractShippingHandoffForUpdate(ctx, store.GetContractShippingHandoffForUpdateParams{TenantID: tenantID, ID: in.ContractHandoffID})
		if err != nil {
			return store.ShippingSchedule{}, err
		}
		if handoff.Status == "SCHEDULED" && handoff.ScheduleID != nil {
			return s.q.GetSchedule(ctx, store.GetScheduleParams{TenantID: tenantID, ID: *handoff.ScheduleID})
		}
		if handoff.Status != "PAYMENT_REQUESTED" || handoff.CustomerManaged {
			return store.ShippingSchedule{}, apierr.Conflict("SHIPPING_HANDOFF_NOT_DELEGATED", "物流订单进入已委托后才能建立正式船期")
		}
		in.ContractID, in.ContractNo = handoff.ContractID, handoff.ContractNo
		in.CustomerID, in.CustomerName = handoff.CustomerID, handoff.CustomerName
		in.CarrierID, in.CarrierForwarder = handoff.FinalForwarderID, handoff.FinalForwarderName
		if handoff.ActualCarrierID != 0 {
			in.CarrierID, in.CarrierForwarder = handoff.ActualCarrierID, handoff.ActualCarrierName
		}
		in.FreightCurrency, in.FreightAmount = handoff.FinalCurrency, numericText(handoff.FinalFreightAmount)
		if in.ETD == "" && handoff.EstimatedDeparture.Valid {
			in.ETD = handoff.EstimatedDeparture.Time.Format("2006-01-02")
		}
		if in.ETA == "" && handoff.EstimatedArrival.Valid {
			in.ETA = handoff.EstimatedArrival.Time.Format("2006-01-02")
		}
	}
	if s.contractGuard != nil && in.ContractID > 0 {
		if err := s.contractGuard.Check(ctx, in.ContractID); err != nil {
			return store.ShippingSchedule{}, err
		}
	}
	if err := s.authorizeAssignment(ctx, in.ResponsibleEmployeeID, op); err != nil {
		return store.ShippingSchedule{}, err
	}
	p, err := validateInput(in)
	if err != nil {
		return store.ShippingSchedule{}, err
	}
	if in.ContractHandoffID == 0 {
		if err = s.rejectDuplicate(ctx, s.q, tenantID, 0, p, confirmed); err != nil {
			return store.ShippingSchedule{}, err
		}
	}
	p.TenantID, p.CreatedBy, p.CreatedByName = tenantID, op.ID, op.Name
	if in.ContractHandoffID != 0 {
		p.ContractHandoffID = in.ContractHandoffID
	}
	var out store.ShippingSchedule
	err = pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		// Re-read and lock the handoff in the same transaction that creates the
		// schedule. The earlier read is only used to prefill and validate input;
		// it cannot serialize two operators clicking the action together.
		if in.ContractHandoffID != 0 {
			handoff, lockErr := q.GetContractShippingHandoffForUpdate(ctx, store.GetContractShippingHandoffForUpdateParams{
				TenantID: tenantID, ID: in.ContractHandoffID,
			})
			if lockErr != nil {
				return lockErr
			}
			if handoff.Status == "SCHEDULED" && handoff.ScheduleID != nil {
				out, err = q.GetSchedule(ctx, store.GetScheduleParams{TenantID: tenantID, ID: *handoff.ScheduleID})
				return err
			}
			if handoff.Status != "PAYMENT_REQUESTED" || handoff.CustomerManaged {
				return apierr.Conflict("SHIPPING_HANDOFF_NOT_DELEGATED", "物流订单进入已委托后才能建立正式船期")
			}
		}
		out, err = q.CreateSchedule(ctx, p)
		if err != nil {
			return err
		}
		if err = createInitialRoute(ctx, q, out, op); err != nil {
			return err
		}
		if in.ContractHandoffID != 0 {
			if err = q.MarkContractShippingHandoffScheduled(ctx, store.MarkContractShippingHandoffScheduledParams{TenantID: tenantID, ID: in.ContractHandoffID, ScheduleID: &out.ID}); err != nil {
				return err
			}
		}
		out, err = q.GetSchedule(ctx, store.GetScheduleParams{TenantID: tenantID, ID: out.ID})
		return err
	})
	if err == nil {
		s.wakeReminderWorker()
	}
	return out, err
}

func (s *Service) GetSchedule(ctx context.Context, tenantID, id int64) (store.ShippingSchedule, []store.ShippingScheduleChange, error) {
	schedule, err := s.q.GetSchedule(ctx, store.GetScheduleParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ShippingSchedule{}, nil, apierr.NotFound("SHIPPING_NOT_FOUND", "船期不存在")
	}
	if err != nil {
		return store.ShippingSchedule{}, nil, err
	}
	changes, err := s.q.ListScheduleChanges(ctx, store.ListScheduleChangesParams{TenantID: tenantID, ScheduleID: id})
	return schedule, changes, err
}

func (s *Service) ListSchedules(ctx context.Context, tenantID int64, f ListFilter, operators ...Operator) ([]store.ListSchedulesRow, int64, int32, int32, error) {
	var op Operator
	if len(operators) > 0 {
		op = operators[0]
	}
	visible, err := s.visibleTo(ctx, op)
	if err != nil {
		return nil, 0, f.Page, f.PageSize, err
	}
	f.ScopeAll, f.VisibleEmployeeIDs, f.VisibleCustomerIDs = visible.All, visible.EmployeeIDs, visible.CustomerIDs
	f.Status = strings.ToUpper(strings.TrimSpace(f.Status))
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	if f.PageSize > 200 {
		f.PageSize = 200
	}
	if f.Status != "" && f.Status != "ACTIVE" && f.Status != "ARCHIVED" && !validStatus(f.Status) {
		return nil, 0, f.Page, f.PageSize, apierr.Invalid("SHIPPING_STATUS_INVALID", "船期状态无效")
	}
	etdFrom, err := parseDate(f.ETDFrom, "ETD 起始日期", false)
	if err != nil {
		return nil, 0, f.Page, f.PageSize, err
	}
	etdTo, err := parseDate(f.ETDTo, "ETD 结束日期", false)
	if err != nil {
		return nil, 0, f.Page, f.PageSize, err
	}
	etaFrom, err := parseDate(f.ETAFrom, "ETA 起始日期", false)
	if err != nil {
		return nil, 0, f.Page, f.PageSize, err
	}
	etaTo, err := parseDate(f.ETATo, "ETA 结束日期", false)
	if err != nil {
		return nil, 0, f.Page, f.PageSize, err
	}
	rows, err := s.q.ListSchedules(ctx, store.ListSchedulesParams{
		TenantID: tenantID, Keyword: strings.TrimSpace(f.Keyword), Status: f.Status,
		PortOfLoading: strings.TrimSpace(f.PortOfLoading), PortOfDischarge: strings.TrimSpace(f.PortOfDischarge),
		EtdFrom: etdFrom, EtdTo: etdTo, EtaFrom: etaFrom, EtaTo: etaTo,
		RowLimit: f.PageSize, RowOffset: (f.Page - 1) * f.PageSize,
		ScopeAll: f.ScopeAll, VisibleEmployeeIds: f.VisibleEmployeeIDs, VisibleCustomerIds: f.VisibleCustomerIDs,
	})
	if err != nil {
		return nil, 0, f.Page, f.PageSize, err
	}
	var total int64
	if len(rows) > 0 {
		total = rows[0].Total
	} else {
		total, err = s.q.CountSchedules(ctx, store.CountSchedulesParams{
			TenantID: tenantID, Keyword: strings.TrimSpace(f.Keyword), Status: f.Status,
			PortOfLoading: strings.TrimSpace(f.PortOfLoading), PortOfDischarge: strings.TrimSpace(f.PortOfDischarge),
			EtdFrom: etdFrom, EtdTo: etdTo, EtaFrom: etaFrom, EtaTo: etaTo,
			ScopeAll: f.ScopeAll, VisibleEmployeeIds: f.VisibleEmployeeIDs, VisibleCustomerIds: f.VisibleCustomerIDs,
		})
		if err != nil {
			return nil, 0, f.Page, f.PageSize, err
		}
	}
	return rows, total, f.Page, f.PageSize, nil
}

func dateText(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format("2006-01-02")
}

func numericText(value pgtype.Numeric) string {
	if !value.Valid {
		return ""
	}
	plain, err := value.Value()
	if err != nil || plain == nil {
		return ""
	}
	return fmt.Sprint(plain)
}

func addChange(ctx context.Context, q *store.Queries, tenantID, id int64, kind, field, oldValue, newValue, reason string, op Operator) error {
	if oldValue == newValue {
		return nil
	}
	return q.AddScheduleChange(ctx, store.AddScheduleChangeParams{
		TenantID: tenantID, ScheduleID: id, ChangeType: kind, FieldName: field,
		OldValue: oldValue, NewValue: newValue, Reason: reason,
		OperatorID: op.ID, OperatorName: op.Name,
	})
}

func (s *Service) UpdateSchedule(ctx context.Context, tenantID, id int64, in ScheduleInput, reason string, op Operator, confirmed bool) (store.ShippingSchedule, error) {
	current, err := s.authorizeSchedule(ctx, tenantID, id, op)
	if err != nil {
		return store.ShippingSchedule{}, err
	}
	if current.ContractHandoffID != nil {
		handoff, err := s.q.GetContractShippingHandoffForUpdate(ctx, store.GetContractShippingHandoffForUpdateParams{TenantID: tenantID, ID: *current.ContractHandoffID})
		if err != nil {
			return store.ShippingSchedule{}, err
		}
		in.ContractID, in.ContractNo = handoff.ContractID, handoff.ContractNo
		in.CustomerID, in.CustomerName = handoff.CustomerID, handoff.CustomerName
	} else if current.ContractID != nil && in.ContractID == 0 && in.ContractNo == current.ContractNo {
		in.ContractID = *current.ContractID
	}
	// 只有实际更换负责人时才检查候选范围；客户负责人可以保留原负责人并维护其可见船期。
	if in.ResponsibleEmployeeID != current.ResponsibleEmployeeID {
		if err := s.authorizeAssignment(ctx, in.ResponsibleEmployeeID, op); err != nil {
			return store.ShippingSchedule{}, err
		}
	}
	p, err := validateInput(in)
	if err != nil {
		return store.ShippingSchedule{}, err
	}
	if err = s.rejectDuplicate(ctx, s.q, tenantID, id, p, confirmed); err != nil {
		return store.ShippingSchedule{}, err
	}
	var out store.ShippingSchedule
	err = pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		current, err := q.GetScheduleForUpdate(ctx, store.GetScheduleForUpdateParams{TenantID: tenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return apierr.NotFound("SHIPPING_NOT_FOUND", "船期不存在")
		}
		if err != nil {
			return err
		}
		if current.Status == "COMPLETED" || current.Status == "CANCELLED" {
			return apierr.Conflict("SHIPPING_FINAL_STATE", "已完成或已取消的船期不能编辑")
		}
		alertPlans, err := s.scheduleChangeAlertPlans(ctx, tenantID, current, p)
		if err != nil {
			return err
		}
		// Actual departure/arrival belong to progress tracking. A basic edit
		// must preserve them instead of accepting or clearing those timestamps.
		p.Atd, p.Ata = current.Atd, current.Ata
		dateChanged := dateText(current.Etd) != dateText(p.Etd) || dateText(current.Eta) != dateText(p.Eta)
		reminderOwnerChanged := current.ResponsibleEmployeeID != p.ResponsibleEmployeeID
		if dateChanged && strings.TrimSpace(reason) == "" {
			return apierr.Invalid("SHIPPING_DATE_REASON_REQUIRED", "修改 ETD 或 ETA 时必须填写原因")
		}
		out, err = q.UpdateSchedule(ctx, store.UpdateScheduleParams{
			TenantID: tenantID, ID: id, ContractID: p.ContractID, ContractNo: p.ContractNo,
			CustomerID: p.CustomerID, CustomerName: p.CustomerName, CarrierID: p.CarrierID, CarrierForwarder: p.CarrierForwarder,
			VesselName: p.VesselName, VoyageNo: p.VoyageNo, PortOfLoading: p.PortOfLoading,
			PortOfDischarge: p.PortOfDischarge, Etd: p.Etd, Atd: p.Atd, Eta: p.Eta, Ata: p.Ata,
			ResponsibleEmployeeID: p.ResponsibleEmployeeID, ResponsibleName: p.ResponsibleName,
			Remark: p.Remark, UpdatedBy: op.ID, UpdatedByName: op.Name,
			LoadingPortID: p.LoadingPortID, LoadingPortCode: p.LoadingPortCode,
			LoadingPortTimezone: p.LoadingPortTimezone, DischargePortID: p.DischargePortID,
			DischargePortCode: p.DischargePortCode, DischargePortTimezone: p.DischargePortTimezone,
			BookingNo: p.BookingNo, BillOfLadingNo: p.BillOfLadingNo,
			WarehouseEntryDate: p.WarehouseEntryDate, CustomsDeclarationDate: p.CustomsDeclarationDate,
			FreightCurrency: p.FreightCurrency, FreightAmount: p.FreightAmount,
		})
		if err != nil {
			return err
		}
		if current.Status == "PLANNED" && current.BookingNo != p.BookingNo {
			progress := "待订舱"
			if p.BookingNo != "" {
				progress = "待开船"
			}
			out, err = q.UpdateScheduleProgress(ctx, store.UpdateScheduleProgressParams{
				TenantID: tenantID, ID: id, CurrentRouteNodeID: current.CurrentRouteNodeID,
				CurrentProgress: progress, UpdatedBy: op.ID, UpdatedByName: op.Name,
			})
			if err != nil {
				return err
			}
		}
		if dateText(current.Eta) != dateText(p.Eta) {
			out, err = q.UpdateScheduleETA(ctx, store.UpdateScheduleETAParams{
				TenantID: tenantID, ID: id, Eta: p.Eta, UpdatedBy: op.ID, UpdatedByName: op.Name,
			})
			if err != nil {
				return err
			}
			nodes, err := q.ListRouteNodes(ctx, store.ListRouteNodesParams{TenantID: tenantID, ScheduleID: id})
			if err != nil {
				return err
			}
			var destinationID int64
			for _, node := range nodes {
				if node.NodeType == "DESTINATION" {
					destinationID = node.ID
					break
				}
			}
			if destinationID == 0 {
				return apierr.Conflict("SHIPPING_DESTINATION_MISSING", "船期缺少目的港节点")
			}
			if _, err = q.SetDestinationETA(ctx, store.SetDestinationETAParams{TenantID: tenantID, ScheduleID: id, ID: destinationID, LatestEtaAt: dateTimestamp(p.Eta, p.DischargePortTimezone), UpdatedBy: op.ID, UpdatedByName: op.Name}); err != nil {
				return err
			}
			changeDays := dateDifferenceDays(current.Eta, p.Eta)
			if _, err = q.AddDelayEvent(ctx, store.AddDelayEventParams{
				TenantID: tenantID, ScheduleID: id, ImpactType: "SCHEDULE", ReasonCode: "OTHER",
				Reason: strings.TrimSpace(reason), OldEta: current.Eta, NewEta: p.Eta,
				ChangeDays: changeDays, CumulativeDelayDays: out.DelayDays,
				OperatorID: op.ID, OperatorName: op.Name,
			}); err != nil {
				return err
			}
			if err = q.CancelPendingReminders(ctx, store.CancelPendingRemindersParams{TenantID: tenantID, ScheduleID: id}); err != nil {
				return err
			}
			if err = createConfiguredTransportReminders(ctx, q, out); err != nil {
				return err
			}
		}
		if reminderOwnerChanged && dateText(current.Eta) == dateText(p.Eta) {
			nodes, listErr := q.ListRouteNodes(ctx, store.ListRouteNodesParams{TenantID: tenantID, ScheduleID: id})
			if listErr != nil {
				return listErr
			}
			var destinationID int64
			for _, node := range nodes {
				if node.NodeType == "DESTINATION" {
					destinationID = node.ID
					break
				}
			}
			if destinationID == 0 {
				return apierr.Conflict("SHIPPING_DESTINATION_MISSING", "船期缺少目的港节点")
			}
			if err = q.CancelPendingReminders(ctx, store.CancelPendingRemindersParams{TenantID: tenantID, ScheduleID: id}); err != nil {
				return err
			}
			if err = createConfiguredTransportReminders(ctx, q, out); err != nil {
				return err
			}
		}
		if err = addChange(ctx, q, tenantID, id, "DATE", "ETD", dateText(current.Etd), dateText(p.Etd), strings.TrimSpace(reason), op); err != nil {
			return err
		}
		if err = addChange(ctx, q, tenantID, id, "ETA", "latest_eta", dateText(current.Eta), dateText(p.Eta), strings.TrimSpace(reason), op); err != nil {
			return err
		}
		if err = addChange(ctx, q, tenantID, id, "VESSEL_VOYAGE", "vessel_name", current.VesselName, p.VesselName, "基础信息修改", op); err != nil {
			return err
		}
		if err = addChange(ctx, q, tenantID, id, "VESSEL_VOYAGE", "voyage_no", current.VoyageNo, p.VoyageNo, "基础信息修改", op); err != nil {
			return err
		}
		if err = addChange(ctx, q, tenantID, id, "DOCUMENT", "booking_no", current.BookingNo, p.BookingNo, "运输资料修改", op); err != nil {
			return err
		}
		if err = addChange(ctx, q, tenantID, id, "DOCUMENT", "bill_of_lading_no", current.BillOfLadingNo, p.BillOfLadingNo, "运输资料修改", op); err != nil {
			return err
		}
		if err = addChange(ctx, q, tenantID, id, "DATE", "warehouse_entry_date", dateText(current.WarehouseEntryDate), p.WarehouseEntryDate, "运输资料修改", op); err != nil {
			return err
		}
		if err = addChange(ctx, q, tenantID, id, "DATE", "customs_declaration_date", dateText(current.CustomsDeclarationDate), p.CustomsDeclarationDate, "运输资料修改", op); err != nil {
			return err
		}
		return createOperationalAlerts(ctx, q, tenantID, id, alertPlans)
	})
	if err == nil {
		s.wakeReminderWorker()
	}
	return out, err
}

func validStatus(status string) bool {
	switch status {
	case "PLANNED", "SAILED", "IN_TRANSIT", "ARRIVED", "COMPLETED", "DELAYED", "CANCELLED":
		return true
	default:
		return false
	}
}

var transitions = map[string]map[string]bool{
	"PLANNED":    {"SAILED": true, "DELAYED": true, "CANCELLED": true},
	"SAILED":     {"IN_TRANSIT": true, "DELAYED": true, "CANCELLED": true},
	"IN_TRANSIT": {"ARRIVED": true, "DELAYED": true, "CANCELLED": true},
	"DELAYED":    {"PLANNED": true, "SAILED": true, "IN_TRANSIT": true, "ARRIVED": true, "CANCELLED": true},
	"ARRIVED":    {"COMPLETED": true},
}

func (s *Service) changeStatus(ctx context.Context, tenantID, id int64, next, reason, kind string, op Operator) (store.ShippingSchedule, error) {
	if _, err := s.authorizeSchedule(ctx, tenantID, id, op); err != nil {
		return store.ShippingSchedule{}, err
	}
	if !validStatus(next) {
		return store.ShippingSchedule{}, apierr.Invalid("SHIPPING_STATUS_INVALID", "船期状态无效")
	}
	if strings.TrimSpace(reason) == "" {
		return store.ShippingSchedule{}, apierr.Invalid("SHIPPING_STATUS_REASON_REQUIRED", "状态修改原因必填")
	}
	var out store.ShippingSchedule
	err := pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		current, err := q.GetScheduleForUpdate(ctx, store.GetScheduleForUpdateParams{TenantID: tenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return apierr.NotFound("SHIPPING_NOT_FOUND", "船期不存在")
		}
		if err != nil {
			return err
		}
		if s.contractGuard != nil && current.ContractID != nil && next == "PLANNED" {
			if err := s.contractGuard.Check(ctx, *current.ContractID); err != nil {
				return err
			}
		}
		if current.Status == next {
			if next == "COMPLETED" {
				out = current
				return nil
			}
			return apierr.Conflict("SHIPPING_STATUS_UNCHANGED", "船期已经是该状态")
		}
		if !transitions[current.Status][next] {
			return apierr.Conflict("SHIPPING_STATUS_TRANSITION_INVALID", fmt.Sprintf("不能从 %s 直接变更为 %s", current.Status, next))
		}
		firstDispatch := false
		if next == "SAILED" || next == "IN_TRANSIT" || next == "ARRIVED" {
			dispatched, err := recordedDispatch(ctx, tx, current)
			if err != nil {
				return err
			}
			firstDispatch = !dispatched
		}
		if firstDispatch {
			if err := s.checkDeliveryQuality(ctx, tx, current); err != nil {
				return err
			}
		}
		out, err = q.UpdateScheduleStatus(ctx, store.UpdateScheduleStatusParams{TenantID: tenantID, ID: id, Status: next, UpdatedBy: op.ID, UpdatedByName: op.Name})
		if err != nil {
			return err
		}
		if next == "ARRIVED" || next == "COMPLETED" || next == "CANCELLED" {
			if err = q.CancelPendingReminders(ctx, store.CancelPendingRemindersParams{TenantID: tenantID, ScheduleID: id}); err != nil {
				return err
			}
		}
		return addChange(ctx, q, tenantID, id, kind, "status", current.Status, next, strings.TrimSpace(reason), op)
	})
	return out, err
}

func (s *Service) UpdateScheduleStatus(ctx context.Context, tenantID, id int64, status, reason string, op Operator) (store.ShippingSchedule, error) {
	if status == "CANCELLED" {
		return store.ShippingSchedule{}, apierr.Invalid("SHIPPING_USE_CANCEL", "请使用取消船期操作")
	}
	return s.changeStatus(ctx, tenantID, id, status, reason, "STATUS", op)
}

func (s *Service) CancelSchedule(ctx context.Context, tenantID, id int64, reason string, op Operator) (store.ShippingSchedule, error) {
	return s.changeStatus(ctx, tenantID, id, "CANCELLED", reason, "CANCEL", op)
}
