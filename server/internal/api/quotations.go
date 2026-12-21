package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (s *Server) listQuotations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where := []string{"1=1"}
	args := []any{}
	if v := q.Get("project_id"); v != "" {
		where = append(where, "q.project_id = ?")
		args = append(args, v)
	}
	if v := q.Get("completed"); v == "0" {
		where = append(where, "COALESCE(q.completed,0) = 0")
	} else if v == "1" {
		where = append(where, "COALESCE(q.completed,0) = 1")
	}
	sqlStr := `SELECT q.id, COALESCE(q.project_id,0), COALESCE(NULLIF(p.name,''), q.project_name),
	                  q.room, q.contract_type, q.quote_type, COALESCE(q.customer_id,0), q.quote_no, q.quote_date, q.client, q.title,
	                  q.tax_rate, q.subtotal, q.tax_amount, q.total, q.remark, q.completed, q.completed_at, q.abandoned, q.accepted, q.accepted_at, q.created_at
	           FROM quotations q LEFT JOIN projects p ON p.id = q.project_id
	           WHERE ` + strings.Join(where, " AND ") + `
	           ORDER BY q.id DESC LIMIT 500`
	rows, err := s.db.Query(sqlStr, args...)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()

	out := make([]Quotation, 0)
	for rows.Next() {
		var x Quotation
		if err := rows.Scan(&x.ID, &x.ProjectID, &x.ProjectName, &x.Room, &x.ContractType, &x.QuoteType,
			&x.CustomerID, &x.QuoteNo, &x.QuoteDate, &x.Client, &x.Title, &x.TaxRate, &x.Subtotal, &x.TaxAmount,
			&x.Total, &x.Remark, &x.Completed, &x.CompletedAt, &x.Abandoned, &x.Accepted, &x.AcceptedAt, &x.CreatedAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		x.Items = []QuotationItem{}
		out = append(out, x)
	}
	rows.Close()

	// 材料预算：按当前规则与材料单价重算每张报价单的材料合计
	for i := range out {
		var total float64
		for _, m := range s.computeQuotationMaterials(out[i]) {
			total += toFloat(m["amount"])
		}
		out[i].MaterialCost = round2(total)
	}
	writeJSON(w, 200, out)
}

func (s *Server) loadQuotationItems(id int64) ([]QuotationItem, error) {
	rows, err := s.db.Query(`SELECT id, room, name, spec, unit, price_mode, calc_rule_id, size_rule_id, size_kind, size_params, size_mats, quantity, unit_price, amount, sort_order
		FROM quotation_items WHERE quotation_id = ? ORDER BY sort_order, id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]QuotationItem, 0)
	for rows.Next() {
		var it QuotationItem
		if err := rows.Scan(&it.ID, &it.Room, &it.Name, &it.Spec, &it.Unit, &it.PriceMode, &it.CalcRuleID, &it.SizeRuleID, &it.SizeKind, &it.SizeParams, &it.SizeMats, &it.Quantity,
			&it.UnitPrice, &it.Amount, &it.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (s *Server) recalcQuotation(x *Quotation) string {
	x.ProjectName = strings.TrimSpace(x.ProjectName)
	if x.ProjectID == 0 && x.ProjectName == "" {
		return "请填写项目名称"
	}
	if x.ContractType == "" {
		x.ContractType = "包工包料"
	}
	if x.QuoteType == "" {
		x.QuoteType = "客户报价"
	}
	if x.QuoteDate == "" {
		x.QuoteDate = time.Now().Format("2006-01-02")
	}
	if x.Title == "" {
		x.Title = "报价单"
	}
	if len(x.Items) == 0 {
		return "至少添加一条报价明细"
	}
	subtotal := 0.0
	for i := range x.Items {
		it := &x.Items[i]
		it.Name = strings.TrimSpace(it.Name)
		if it.Name == "" {
			return fmt.Sprintf("第 %d 行缺少名称", i+1)
		}
		if it.Quantity < 0 || it.UnitPrice < 0 {
			return fmt.Sprintf("第 %d 行数量/单价不能为负", i+1)
		}
		it.Amount = round2(it.Quantity * it.UnitPrice)
		it.SortOrder = i
		subtotal += it.Amount
	}
	x.Subtotal = round2(subtotal)
	x.TaxAmount = round2(x.Subtotal * x.TaxRate / 100)
	x.Total = round2(x.Subtotal + x.TaxAmount)
	return ""
}

func (s *Server) createQuotation(w http.ResponseWriter, r *http.Request) {
	var x Quotation
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if msg := s.recalcQuotation(&x); msg != "" {
		fail(w, 400, msg)
		return
	}
	if x.CustomerID == 0 {
		if cid, cname := s.projectCustomer(x.ProjectID); cid > 0 || cname != "" {
			x.CustomerID = cid
			if strings.TrimSpace(x.Client) == "" {
				x.Client = cname
			}
		}
	}
	if x.CustomerID == 0 && strings.TrimSpace(x.Client) != "" {
		x.CustomerID = s.ensureCustomerByName(x.Client)
	}
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	t := now()
	var pid any
	if x.ProjectID > 0 {
		pid = x.ProjectID
	}
	err = tx.QueryRow(`INSERT INTO quotations
		(project_id, project_name, room, contract_type, quote_type, customer_id, quote_no, quote_date, client, title,
		 tax_rate, subtotal, tax_amount, total, remark, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) RETURNING id`,
		pid, x.ProjectName, x.Room, x.ContractType, x.QuoteType, nullableID(x.CustomerID), x.QuoteNo, x.QuoteDate, x.Client, x.Title, x.TaxRate,
		x.Subtotal, x.TaxAmount, x.Total, x.Remark, t).Scan(&x.ID)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	for _, it := range x.Items {
		if _, err := tx.Exec(`INSERT INTO quotation_items
			(quotation_id, room, name, spec, unit, price_mode, calc_rule_id, size_rule_id, size_kind, size_params, size_mats, quantity, unit_price, amount, sort_order)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			x.ID, it.Room, it.Name, it.Spec, it.Unit, it.PriceMode, it.CalcRuleID, it.SizeRuleID, it.SizeKind, it.SizeParams, it.SizeMats, it.Quantity, it.UnitPrice, it.Amount, it.SortOrder); err != nil {
			fail(w, 500, err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	x.CreatedAt = t
	if x.ProjectID > 0 {
		x.ProjectName = s.projectNameOf(x.ProjectID)
	}
	s.autoMaterialList(x)
	writeJSON(w, 200, x)
}

func (s *Server) getQuotation(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	x, err := s.findQuotation(id)
	if isNoRows(err) {
		fail(w, 404, "报价单不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}

func (s *Server) findQuotation(id int64) (Quotation, error) {
	var x Quotation
	err := s.db.QueryRow(`SELECT q.id, COALESCE(q.project_id,0),
		COALESCE(NULLIF(p.name,''), q.project_name), q.room, q.contract_type, q.quote_type, COALESCE(q.customer_id,0), q.quote_no, q.quote_date, q.client,
		q.title, q.tax_rate, q.subtotal, q.tax_amount, q.total, q.remark, q.completed, q.completed_at, q.abandoned, q.accepted, q.accepted_at, q.created_at
		FROM quotations q LEFT JOIN projects p ON p.id = q.project_id WHERE q.id = ?`, id).
		Scan(&x.ID, &x.ProjectID, &x.ProjectName, &x.Room, &x.ContractType, &x.QuoteType, &x.CustomerID, &x.QuoteNo, &x.QuoteDate, &x.Client,
			&x.Title, &x.TaxRate, &x.Subtotal, &x.TaxAmount, &x.Total, &x.Remark, &x.Completed, &x.CompletedAt, &x.Abandoned, &x.Accepted, &x.AcceptedAt, &x.CreatedAt)
	if err != nil {
		return x, err
	}
	x.Items, err = s.loadQuotationItems(id)
	return x, err
}

func (s *Server) updateQuotation(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var x Quotation
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if msg := s.recalcQuotation(&x); msg != "" {
		fail(w, 400, msg)
		return
	}
	if x.CustomerID == 0 {
		if cid, cname := s.projectCustomer(x.ProjectID); cid > 0 || cname != "" {
			x.CustomerID = cid
			if strings.TrimSpace(x.Client) == "" {
				x.Client = cname
			}
		}
	}
	if x.CustomerID == 0 && strings.TrimSpace(x.Client) != "" {
		x.CustomerID = s.ensureCustomerByName(x.Client)
	}
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	var pidUpd any
	if x.ProjectID > 0 {
		pidUpd = x.ProjectID
	}
	res, err := tx.Exec(`UPDATE quotations SET project_id=?, project_name=?, room=?, contract_type=?, quote_type=?,
		customer_id=?, quote_no=?, quote_date=?, client=?, title=?, tax_rate=?, subtotal=?, tax_amount=?, total=?, remark=?
		WHERE id=?`,
		pidUpd, x.ProjectName, x.Room, x.ContractType, x.QuoteType, nullableID(x.CustomerID), x.QuoteNo, x.QuoteDate, x.Client, x.Title, x.TaxRate,
		x.Subtotal, x.TaxAmount, x.Total, x.Remark, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "报价单不存在")
		return
	}
	if _, err := tx.Exec(`DELETE FROM quotation_items WHERE quotation_id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	for _, it := range x.Items {
		if _, err := tx.Exec(`INSERT INTO quotation_items
			(quotation_id, room, name, spec, unit, price_mode, calc_rule_id, size_rule_id, size_kind, size_params, size_mats, quantity, unit_price, amount, sort_order)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			id, it.Room, it.Name, it.Spec, it.Unit, it.PriceMode, it.CalcRuleID, it.SizeRuleID, it.SizeKind, it.SizeParams, it.SizeMats, it.Quantity, it.UnitPrice, it.Amount, it.SortOrder); err != nil {
			fail(w, 500, err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	saved := x
	saved.ID = id
	s.autoMaterialList(saved)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) deleteQuotation(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	res, err := s.db.Exec(`DELETE FROM quotations WHERE id = ?`, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "报价单不存在")
		return
	}
	// 顺带删掉这张报价单对应的材料清单
	if _, err := s.db.Exec(`DELETE FROM material_list_items WHERE list_id IN
		(SELECT id FROM material_lists WHERE quotation_id = ?)`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if _, err := s.db.Exec(`DELETE FROM material_lists WHERE quotation_id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// exportQuotation 生成报价单 Excel。
func (s *Server) exportQuotation(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	x, err := s.findQuotation(id)
	if isNoRows(err) {
		fail(w, 404, "报价单不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	data, err := buildQuotationXLSX(x)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	name := strings.TrimSpace(x.ProjectName)
	if name == "" {
		name = strings.TrimSpace(x.QuoteNo)
	}
	if name == "" {
		name = fmt.Sprintf("报价单-%d", x.ID)
	}
	writeXLSX(w, sanitizeFilename(name)+".xlsx", data)
}

// 供 settlement 复用
func (s *Server) queryOneFloat(query string, args ...any) float64 {
	var v sql.NullFloat64
	_ = s.db.QueryRow(query, args...).Scan(&v)
	if v.Valid {
		return v.Float64
	}
	return 0
}

func sanitizeFilename(name string) string {
	r := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", "\"", "-", "<", "-", ">", "-", "|", "-")
	return strings.TrimSpace(r.Replace(name))
}

func writeXLSX(w http.ResponseWriter, filename string, data []byte) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	w.Header().Set("Content-Length", fmt.Sprint(len(data)))
	_, _ = w.Write(data)
}

// completeQuotation 把报价单标记为「已完成」，之后不再出现在结算单的按报价单列表里。
func (s *Server) completeQuotation(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	res, err := s.db.Exec(`UPDATE quotations SET completed = 1,
		completed_at = CASE WHEN completed_at = '' THEN ? ELSE completed_at END
		WHERE id = ? AND COALESCE(completed,0) = 0`, now(), id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, err := s.findQuotation(id); isNoRows(err) {
			fail(w, 404, "报价单不存在")
			return
		}
		fail(w, 409, "该报价单已经是已完成状态")
		return
	}
	x, err := s.findQuotation(id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}

// acceptQuotation 已接单：自动按报价单新建工地项目，并回写 project_id。
func (s *Server) acceptQuotation(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	q, err := s.findQuotation(id)
	if isNoRows(err) {
		fail(w, 404, "报价单不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if q.Accepted {
		fail(w, 409, "该报价单已经接单")
		return
	}

	name := strings.TrimSpace(q.ProjectName)
	if name == "" {
		name = strings.TrimSpace(q.Client)
	}
	if name == "" {
		name = "报价单 " + q.QuoteNo
	}
	client := strings.TrimSpace(q.Client)
	contact, address := "", ""
	if q.CustomerID > 0 {
		var cname, ccontact, caddr string
		_ = s.db.QueryRow(`SELECT name, contact, address FROM customers WHERE id = ?`, q.CustomerID).
			Scan(&cname, &ccontact, &caddr)
		if strings.TrimSpace(client) == "" {
			client = cname
		}
		contact, address = ccontact, caddr
	}
	if strings.TrimSpace(client) == "" {
		client = name
	}
	ct := q.ContractType
	if ct == "" {
		ct = "包工包料"
	}

	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	t := now()
	var pid int64
	if err := tx.QueryRow(`INSERT INTO projects
		(name, site_address, client, contact, contract_amount, start_date, status, contract_type, remark, customer_id, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?) RETURNING id`,
		name, address, client, contact, round2(q.Total), time.Now().Format("2006-01-02"), "active", ct,
		"由报价单 "+q.QuoteNo+" 接单生成", q.CustomerID, t, t).Scan(&pid); err != nil {
		fail(w, 500, err.Error())
		return
	}
	res, err := tx.Exec(`UPDATE quotations SET accepted = 1, accepted_at = ?, project_id = ?
		WHERE id = ? AND COALESCE(accepted,0) = 0`, t, pid, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 409, "该报价单已经接单")
		return
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	mats := s.computeQuotationMaterials(q)
	_ = s.saveMaterialList(q, pid, name, mats)
	writeJSON(w, 200, map[string]any{
		"status":       "ok",
		"project_id":   pid,
		"project_name": name,
		"client":       client,
		"materials":    mats,
	})
}

// setQuotationAbandon 弃单 / 再启（body: {"abandoned": true|false}）
func (s *Server) setQuotationAbandon(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var in struct {
		Abandoned bool `json:"abandoned"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	flag := 0
	if in.Abandoned {
		flag = 1
	}
	res, err := s.db.Exec(`UPDATE quotations SET abandoned = ? WHERE id = ?`, flag, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "报价单不存在")
		return
	}
	x, err := s.findQuotation(id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}
