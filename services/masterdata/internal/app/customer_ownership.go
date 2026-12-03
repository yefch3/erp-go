package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	md "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/pkg/pgdb"
	"github.com/sgao19/erp-go/services/masterdata/internal/store"
)

const customerMatchesName = `customer_name_key($2) <> '' AND customer_name_key($2) IN
 (customer_name_key(s.name),customer_name_key(s.english_name))`
const customerEffectiveOwner = `EXISTS (SELECT 1 FROM customer_owners o WHERE o.tenant_id=s.tenant_id AND o.customer_id=s.id AND o.employee_id=$3 AND o.status='ACTIVE' AND (o.start_date IS NULL OR o.start_date<=CURRENT_DATE) AND (o.end_date IS NULL OR o.end_date>=CURRENT_DATE))`

// Serialize additions and renames per tenant. Only newly introduced names are
// checked, so employees can still maintain historical duplicate records.
func lockCustomerNames(ctx context.Context, tx pgx.Tx, tenant int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('customer-name:' || $1::bigint::text,0))`, tenant)
	return err
}

func customerMatches(ctx context.Context, db ownershipDB, tenant int64, name string, scope int64) ([]*md.CustomerNameMatch, error) {
	rows, err := db.Query(ctx, `SELECT s.id,s.code,s.name,coalesce(nullif(s.country_code,''),s.country,''),s.status,
 coalesce((SELECT string_agg(DISTINCT o.employee_name,'、' ORDER BY o.employee_name)
 FROM customer_owners o WHERE o.tenant_id=s.tenant_id AND o.customer_id=s.id AND o.status='ACTIVE'
 AND (o.start_date IS NULL OR o.start_date<=CURRENT_DATE) AND (o.end_date IS NULL OR o.end_date>=CURRENT_DATE)),'') FROM customers s WHERE s.tenant_id=$1 AND `+customerMatchesName+` AND ($3::bigint=0 OR `+customerEffectiveOwner+`) ORDER BY s.code,s.id`, tenant, name, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*md.CustomerNameMatch
	for rows.Next() {
		v := new(md.CustomerNameMatch)
		if err := rows.Scan(&v.Id, &v.Code, &v.Name, &v.Country, &v.Status, &v.Owners); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func customerLookupName(ctx context.Context, db ownershipDB, tenant, employee int64, name string) (*md.LookupCustomerNameResponse, error) {
	out := new(md.LookupCustomerNameResponse)
	err := db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM customers s WHERE s.tenant_id=$1 AND `+customerMatchesName+`), EXISTS(SELECT FROM customer_ownership_requests WHERE tenant_id=$1 AND applicant_id=$3 AND status='PENDING' AND customer_name_key(name)=customer_name_key($2))`, tenant, name, employee).Scan(&out.Exists, &out.Pending)
	if err != nil {
		return nil, err
	}
	out.Accessible, err = customerMatches(ctx, db, tenant, name, customerAccessEmployee(ctx))
	return out, err
}
func (s *Service) LookupCustomerName(ctx context.Context, tenant, employee int64, name string) (*md.LookupCustomerNameResponse, error) {
	return customerLookupName(ctx, s.pool, tenant, employee, name)
}

const customerRequestColumns = `id,name,applicant_name,reason,status,decision_reason,coalesce(selected_customer_id,0),created_at`

func customerScanOwnership(row pgx.Row) (*md.CustomerOwnershipItem, error) {
	v := new(md.CustomerOwnershipItem)
	var created time.Time
	err := row.Scan(&v.RequestId, &v.Name, &v.Applicant, &v.Reason, &v.Status, &v.DecisionReason, &v.SelectedCustomerId, &created)
	v.CreatedAt = created.UTC().Format(time.RFC3339)
	return v, err
}
func (s *Service) ApplyCustomerOwnership(ctx context.Context, tenant, employee int64, actor, name, reason string) (*md.CustomerOwnershipItem, error) {
	name = strings.TrimSpace(name)
	reason = strings.TrimSpace(reason)
	if name == "" || len([]rune(name)) > 200 {
		return nil, apierr.Invalid("MD_CUSTOMER_APPLICATION", "请填写公司全称（最多200字）")
	}
	if len([]rune(reason)) > 1000 {
		return nil, apierr.Invalid("MD_CUSTOMER_APPLICATION", "申请理由最多1000字")
	}
	var out *md.CustomerOwnershipItem
	err := pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockCustomerNames(ctx, tx, tenant); err != nil {
			return err
		}
		match, err := customerLookupName(ctx, tx, tenant, employee, name)
		if err != nil {
			return err
		}
		if !match.Exists || len(match.Accessible) > 0 {
			return apierr.Conflict("MD_CUSTOMER_APPLICATION_UNNEEDED", "请重新核对公司名称及访问权限")
		}
		out, err = customerScanOwnership(tx.QueryRow(ctx, `INSERT INTO customer_ownership_requests(tenant_id,applicant_id,applicant_name,name,reason) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(tenant_id,applicant_id,customer_name_key(name)) WHERE status='PENDING'
 DO UPDATE SET name=customer_ownership_requests.name RETURNING `+customerRequestColumns, tenant, employee, actor, name, reason))
		return err
	})
	return out, err
}
func (s *Service) ListCustomerOwnership(ctx context.Context, tenant, employee int64, review bool) (*md.ListCustomerOwnershipRequestsResponse, error) {
	filter := "applicant_id=$2"
	if review {
		filter = "status='PENDING' AND applicant_id<>$2"
	}
	rows, err := s.pool.Query(ctx, "SELECT "+customerRequestColumns+" FROM customer_ownership_requests WHERE tenant_id=$1 AND "+filter+" ORDER BY id DESC", tenant, employee)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := new(md.ListCustomerOwnershipRequestsResponse)
	for rows.Next() {
		item, err := customerScanOwnership(rows)
		if err != nil {
			return nil, err
		}
		out.Requests = append(out.Requests, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if review {
		for _, item := range out.Requests {
			item.Candidates, err = customerMatches(ctx, s.pool, tenant, item.Name, 0)
			if err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}
func (s *Service) DecideCustomerOwnership(ctx context.Context, tenant, operator int64, actor string, in *md.DecideCustomerOwnershipRequest) (*md.CustomerOwnershipItem, error) {
	reason := strings.TrimSpace(in.Reason)
	if (!in.Approve && reason == "") || len([]rune(reason)) > 1000 {
		return nil, apierr.Invalid("MD_CUSTOMER_DECISION_REASON", "请填写有效的处理说明（最多1000字）")
	}
	var out *md.CustomerOwnershipItem
	err := pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockCustomerNames(ctx, tx, tenant); err != nil {
			return err
		}
		var employee int64
		var applicant, name, status string
		err := tx.QueryRow(ctx, `SELECT applicant_id,applicant_name,name,status FROM customer_ownership_requests WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenant, in.RequestId).Scan(&employee, &applicant, &name, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return apierr.NotFound("MD_CUSTOMER_REQUEST_MISSING", "申请不存在")
		}
		if err != nil {
			return err
		}
		if employee == operator {
			return apierr.Permission("MD_CUSTOMER_SELF_APPROVAL", "不能审批自己的申请")
		}
		if status != "PENDING" {
			return apierr.Conflict("MD_CUSTOMER_REQUEST_CLOSED", "申请已处理")
		}
		status = "REJECTED"
		var selected any
		if in.Approve {
			var id int64
			err = tx.QueryRow(ctx, `SELECT id FROM customers s WHERE tenant_id=$1 AND `+customerMatchesName+` AND id=$3 AND status='ACTIVE' FOR UPDATE`, tenant, name, in.SelectedCustomerId).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return apierr.Invalid("MD_CUSTOMER_REQUEST_TARGET", "请选择同名且已启用的客户档案")
			}
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `INSERT INTO customer_owners(tenant_id,customer_id,employee_id,employee_name,responsibility_code,created_by,updated_by)
 SELECT $1,s.id,$3,$4,'SALES',$5,$5 FROM customers s WHERE s.tenant_id=$1 AND s.id=$2 AND NOT `+customerEffectiveOwner+`
 ON CONFLICT(tenant_id,customer_id,employee_id,responsibility_code) WHERE status='ACTIVE'
 DO UPDATE SET start_date=LEAST(customer_owners.start_date,CURRENT_DATE),end_date=NULL,updated_by=$5,updated_at=now()`, tenant, id, employee, applicant, operator)
			if err != nil {
				return err
			}
			err = recordCustomerChange(ctx, store.New(tx), tenant, id, "APPROVE", "OWNER", "批准共同负责申请："+applicant, nil, map[string]int64{"requestId": in.RequestId, "employeeId": employee}, operator, actor)
			if err != nil {
				return err
			}
			status = "APPROVED"
			selected = id
		}
		out, err = customerScanOwnership(tx.QueryRow(ctx, `UPDATE customer_ownership_requests SET status=$3,decision_reason=$4,selected_customer_id=$5,decided_by=$6,decided_at=now() WHERE tenant_id=$1 AND id=$2 RETURNING `+customerRequestColumns, tenant, in.RequestId, status, reason, selected, operator))
		return err
	})
	return out, err
}
