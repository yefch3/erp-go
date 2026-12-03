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

const matchesName = `supplier_name_key($2) <> '' AND supplier_name_key($2) IN
 (supplier_name_key(s.name),supplier_name_key(s.name_zh),supplier_name_key(s.name_en))`
const effectiveOwner = `EXISTS (SELECT 1 FROM supplier_owners o WHERE o.tenant_id=s.tenant_id AND o.supplier_id=s.id AND o.employee_id=$3 AND o.status='ACTIVE' AND (o.start_date IS NULL OR o.start_date<=CURRENT_DATE) AND (o.end_date IS NULL OR o.end_date>=CURRENT_DATE))`

// Serialize additions and renames per tenant. Only newly introduced names are
// checked, so employees can still maintain historical duplicate records.
func lockSupplierNames(ctx context.Context, tx pgx.Tx, tenant int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('supplier-name:' || $1::bigint::text,0))`, tenant)
	return err
}

func guardSupplierNames(ctx context.Context, tx pgx.Tx, tenant, id int64, in SupplierInput) error {
	if err := lockSupplierNames(ctx, tx, tenant); err != nil {
		return err
	}
	return checkSupplierNames(ctx, tx, tenant, id, in)
}

func checkSupplierNames(ctx context.Context, db ownershipDB, tenant, id int64, in SupplierInput) error {
	var collision bool
	err := db.QueryRow(ctx, `WITH added AS (
 SELECT supplier_name_key(n) k FROM unnest($3::text[]) n WHERE supplier_name_key(n)<>''
 EXCEPT SELECT supplier_name_key(n) FROM suppliers old CROSS JOIN LATERAL unnest(ARRAY[old.name,old.name_zh,old.name_en]) n WHERE old.tenant_id=$1 AND old.id=$2
 ) SELECT EXISTS(SELECT FROM added JOIN suppliers s ON added.k IN (supplier_name_key(s.name),supplier_name_key(s.name_zh),supplier_name_key(s.name_en)) WHERE s.tenant_id=$1 AND s.id<>$2)`, tenant, id, []string{in.Name, in.NameZh, in.NameEn}).Scan(&collision)
	if err == nil && collision {
		return apierr.Conflict("MD_SUPPLIER_NAME_EXISTS", "该公司已建档")
	}
	return err
}

type ownershipDB interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func supplierMatches(ctx context.Context, db ownershipDB, tenant int64, name string, scope int64) ([]*md.SupplierNameMatch, error) {
	rows, err := db.Query(ctx, `SELECT s.id,s.code,s.name,coalesce(nullif(s.country_code,''),s.country,''),s.status,
 coalesce((SELECT string_agg(DISTINCT o.employee_name,'、' ORDER BY o.employee_name)
 FROM supplier_owners o WHERE o.tenant_id=s.tenant_id AND o.supplier_id=s.id AND o.status='ACTIVE'
 AND (o.start_date IS NULL OR o.start_date<=CURRENT_DATE) AND (o.end_date IS NULL OR o.end_date>=CURRENT_DATE)),'') FROM suppliers s WHERE s.tenant_id=$1 AND `+matchesName+` AND ($3::bigint=0 OR `+effectiveOwner+`) ORDER BY s.code,s.id`, tenant, name, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*md.SupplierNameMatch
	for rows.Next() {
		v := new(md.SupplierNameMatch)
		if err := rows.Scan(&v.Id, &v.Code, &v.Name, &v.Country, &v.Status, &v.Owners); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func lookupName(ctx context.Context, db ownershipDB, tenant, employee int64, name string) (*md.LookupSupplierNameResponse, error) {
	out := new(md.LookupSupplierNameResponse)
	err := db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM suppliers s WHERE s.tenant_id=$1 AND `+matchesName+`), EXISTS(SELECT FROM supplier_ownership_requests WHERE tenant_id=$1 AND applicant_id=$3 AND status='PENDING' AND supplier_name_key(name)=supplier_name_key($2))`, tenant, name, employee).Scan(&out.Exists, &out.Pending)
	if err != nil {
		return nil, err
	}
	out.Accessible, err = supplierMatches(ctx, db, tenant, name, supplierAccessEmployee(ctx))
	return out, err
}
func (s *Service) LookupSupplierName(ctx context.Context, tenant, employee int64, name string) (*md.LookupSupplierNameResponse, error) {
	return lookupName(ctx, s.pool, tenant, employee, name)
}

const requestColumns = `id,name,applicant_name,reason,status,decision_reason,coalesce(selected_supplier_id,0),created_at`

func scanOwnership(row pgx.Row) (*md.SupplierOwnershipItem, error) {
	v := new(md.SupplierOwnershipItem)
	var created time.Time
	err := row.Scan(&v.RequestId, &v.Name, &v.Applicant, &v.Reason, &v.Status, &v.DecisionReason, &v.SelectedSupplierId, &created)
	v.CreatedAt = created.UTC().Format(time.RFC3339)
	return v, err
}
func (s *Service) ApplyOwnership(ctx context.Context, tenant, employee int64, actor, name, reason string) (*md.SupplierOwnershipItem, error) {
	name = strings.TrimSpace(name)
	reason = strings.TrimSpace(reason)
	if name == "" || len([]rune(name)) > 200 {
		return nil, apierr.Invalid("MD_SUPPLIER_APPLICATION", "请填写公司全称（最多200字）")
	}
	if len([]rune(reason)) > 1000 {
		return nil, apierr.Invalid("MD_SUPPLIER_APPLICATION", "申请理由最多1000字")
	}
	var out *md.SupplierOwnershipItem
	err := pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockSupplierNames(ctx, tx, tenant); err != nil {
			return err
		}
		match, err := lookupName(ctx, tx, tenant, employee, name)
		if err != nil {
			return err
		}
		if !match.Exists || len(match.Accessible) > 0 {
			return apierr.Conflict("MD_SUPPLIER_APPLICATION_UNNEEDED", "请重新核对公司名称及访问权限")
		}
		out, err = scanOwnership(tx.QueryRow(ctx, `INSERT INTO supplier_ownership_requests(tenant_id,applicant_id,applicant_name,name,reason) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(tenant_id,applicant_id,supplier_name_key(name)) WHERE status='PENDING'
 DO UPDATE SET name=supplier_ownership_requests.name RETURNING `+requestColumns, tenant, employee, actor, name, reason))
		return err
	})
	return out, err
}
func (s *Service) ListOwnership(ctx context.Context, tenant, employee int64, review bool) (*md.ListSupplierOwnershipRequestsResponse, error) {
	filter := "applicant_id=$2"
	if review {
		filter = "status='PENDING' AND applicant_id<>$2"
	}
	rows, err := s.pool.Query(ctx, "SELECT "+requestColumns+" FROM supplier_ownership_requests WHERE tenant_id=$1 AND "+filter+" ORDER BY id DESC", tenant, employee)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := new(md.ListSupplierOwnershipRequestsResponse)
	for rows.Next() {
		item, err := scanOwnership(rows)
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
			item.Candidates, err = supplierMatches(ctx, s.pool, tenant, item.Name, 0)
			if err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}
func (s *Service) DecideOwnership(ctx context.Context, tenant, operator int64, actor string, in *md.DecideSupplierOwnershipRequest) (*md.SupplierOwnershipItem, error) {
	reason := strings.TrimSpace(in.Reason)
	if (!in.Approve && reason == "") || len([]rune(reason)) > 1000 {
		return nil, apierr.Invalid("MD_SUPPLIER_DECISION_REASON", "请填写有效的处理说明（最多1000字）")
	}
	var out *md.SupplierOwnershipItem
	err := pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockSupplierNames(ctx, tx, tenant); err != nil {
			return err
		}
		var employee int64
		var applicant, name, status string
		err := tx.QueryRow(ctx, `SELECT applicant_id,applicant_name,name,status FROM supplier_ownership_requests WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenant, in.RequestId).Scan(&employee, &applicant, &name, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return apierr.NotFound("MD_SUPPLIER_REQUEST_MISSING", "申请不存在")
		}
		if err != nil {
			return err
		}
		if employee == operator {
			return apierr.Permission("MD_SUPPLIER_SELF_APPROVAL", "不能审批自己的申请")
		}
		if status != "PENDING" {
			return apierr.Conflict("MD_SUPPLIER_REQUEST_CLOSED", "申请已处理")
		}
		status = "REJECTED"
		var selected any
		if in.Approve {
			var id int64
			err = tx.QueryRow(ctx, `SELECT id FROM suppliers s WHERE tenant_id=$1 AND `+matchesName+` AND id=$3 AND status='ACTIVE' FOR UPDATE`, tenant, name, in.SelectedSupplierId).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return apierr.Invalid("MD_SUPPLIER_REQUEST_TARGET", "请选择同名且已启用的供应商档案")
			}
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `INSERT INTO supplier_owners(tenant_id,supplier_id,employee_id,employee_name,responsibility_code,created_by,updated_by)
 SELECT $1,s.id,$3,$4,'PROCUREMENT',$5,$5 FROM suppliers s WHERE s.tenant_id=$1 AND s.id=$2 AND NOT `+effectiveOwner+`
 ON CONFLICT(tenant_id,supplier_id,employee_id,responsibility_code) WHERE status='ACTIVE'
 DO UPDATE SET start_date=LEAST(supplier_owners.start_date,CURRENT_DATE),end_date=NULL,updated_by=$5,updated_at=now()`, tenant, id, employee, applicant, operator)
			if err != nil {
				return err
			}
			err = recordSupplierChange(ctx, store.New(tx), tenant, id, "APPROVE", "OWNER", "批准共同负责申请："+applicant, nil, map[string]int64{"requestId": in.RequestId, "employeeId": employee}, operator, actor)
			if err != nil {
				return err
			}
			status = "APPROVED"
			selected = id
		}
		out, err = scanOwnership(tx.QueryRow(ctx, `UPDATE supplier_ownership_requests SET status=$3,decision_reason=$4,selected_supplier_id=$5,decided_by=$6,decided_at=now() WHERE tenant_id=$1 AND id=$2 RETURNING `+requestColumns, tenant, in.RequestId, status, reason, selected, operator))
		return err
	})
	return out, err
}
