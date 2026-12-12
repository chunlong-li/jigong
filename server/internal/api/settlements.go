package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (s *Server) listSettlements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where := []string{"1=1"}
	args := []any{}
	if v := q.Get("project_id"); v != "" {
		where = append(where, "s.project_id = ?")
		args = append(args, v)
	}
	sqlStr := `SELECT s.id, COALESCE(s.project_id,0), COALESCE(NULLIF(p.name,''), s.project_name),
	                  COALESCE(NULLIF(c.name,''), s.payee),
	                  s.room, COALESCE(s.customer_id,0), s.contract_type, s.settle_no, s.settle_date, s.period_start,
	                  s.period_end, s.payee, s.title, s.work_amount, s.material_amount,
	                  s.deduction, s.payable, s.received, s.remark, s.settled, s.settled_at, s.created_at
	           FROM settlements s
	           LEFT JOIN projects p ON p.id = s.project_id
	           LEFT JOIN customers c ON c.id = s.customer_id
	           WHERE ` + strings.Join(where, " AND ") + `
	           ORDER BY s.id DESC LIMIT 500`
	rows, err := s.db.Query(sqlStr, args...)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()

	out := make([]Settlement, 0)
	for rows.Next() {
		var x Settlement
		if err := rows.Scan(&x.ID, &x.ProjectID, &x.ProjectName, &x.CustomerName, &x.Room, &x.CustomerID, &x.ContractType, &x.SettleNo, &x.SettleDate,
			&x.PeriodStart, &x.PeriodEnd, &x.Payee, &x.Title, &x.WorkAmount, &x.MaterialAmount,
			&x.Deduction, &x.Payable, &x.Received, &x.Remark, &x.Settled, &x.SettledAt, &x.CreatedAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		x.Items = []SettlementItem{}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

// previewSettlement 按项目 + 期间汇总记工和进料，生成结算明细草稿。
func (s *Server) previewSettlement(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ProjectID int64   `json:"project_id"`
		From      string  `json:"period_start"`
		To        string  `json:"period_end"`
		Deduction float64 `json:"deduction"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if in.ProjectID == 0 {
		fail(w, 400, "请选择项目")
		return
	}

	items := make([]SettlementItem, 0)
	order := 0

	// 记工：按工人 + 计价方式 + 单价 汇总
	rows, err := s.db.Query(`SELECT k.name, w.mode, w.unit_price,
	       SUM(w.quantity), SUM(w.amount), COUNT(*)
		FROM worklogs w JOIN workers k ON k.id = w.worker_id
		WHERE w.project_id = ? AND w.work_date >= ? AND w.work_date <= ?
		GROUP BY w.worker_id, w.mode, w.unit_price
		ORDER BY k.name`, in.ProjectID, in.From, in.To)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var name, mode string
		var price, qty, amount float64
		var cnt int
		if err := rows.Scan(&name, &mode, &price, &qty, &amount, &cnt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		items = append(items, SettlementItem{
			Category:  "记工",
			Name:      fmt.Sprintf("%s（%s，%d 条）", name, modeLabel(mode), cnt),
			Quantity:  round2(qty),
			UnitPrice: price,
			Amount:    round2(amount),
			SortOrder: order,
		})
		order++
	}

	// 进料：按材料 + 规格 + 单位 + 单价 汇总
	mrows, err := s.db.Query(`SELECT name, spec, unit, unit_price,
	       SUM(quantity), SUM(amount), COUNT(*)
		FROM materials
		WHERE project_id = ? AND in_date >= ? AND in_date <= ?
		GROUP BY name, spec, unit, unit_price
		ORDER BY name`, in.ProjectID, in.From, in.To)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer mrows.Close()
	for mrows.Next() {
		var name, spec, unit string
		var price, qty, amount float64
		var cnt int
		if err := mrows.Scan(&name, &spec, &unit, &price, &qty, &amount, &cnt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		display := name
		if spec != "" {
			display += " " + spec
		}
		items = append(items, SettlementItem{
			Category:  "进料",
			Name:      fmt.Sprintf("%s（%d 条）", display, cnt),
			Quantity:  round2(qty),
			UnitPrice: price,
			Amount:    round2(amount),
			SortOrder: order,
		})
		order++
	}

	work, material := 0.0, 0.0
	for _, it := range items {
		if it.Category == "记工" {
			work += it.Amount
		} else {
			material += it.Amount
		}
	}
	work, material = round2(work), round2(material)

	writeJSON(w, 200, map[string]any{
		"items":           items,
		"work_amount":     work,
		"material_amount": material,
		"deduction":       round2(in.Deduction),
		"payable":         round2(work + material - in.Deduction),
	})
}

func modeLabel(m string) string {
	switch m {
	case "day":
		return "按天"
	case "hour":
		return "按时"
	case "piece":
		return "计件"
	}
	return m
}

func (s *Server) recalcSettlement(x *Settlement) string {
	x.ProjectName = strings.TrimSpace(x.ProjectName)
	if x.ProjectID == 0 && x.ProjectName == "" {
		return "请选择项目或填写项目名称"
	}
	if x.ContractType == "" {
		x.ContractType = "包工包料"
	}
	if x.SettleDate == "" {
		x.SettleDate = time.Now().Format("2006-01-02")
	}
	if x.Title == "" {
		x.Title = "结算单"
	}
	work, material := 0.0, 0.0
	for i := range x.Items {
		it := &x.Items[i]
		it.Name = strings.TrimSpace(it.Name)
		if it.Name == "" {
			return fmt.Sprintf("第 %d 行缺少名称", i+1)
		}
		if it.Category == "" {
			it.Category = "记工"
		}
		it.Amount = round2(it.Quantity * it.UnitPrice)
		it.SortOrder = i
		if it.Category == "记工" {
			work += it.Amount
		} else {
			material += it.Amount
		}
	}
	x.WorkAmount = round2(work)
	x.MaterialAmount = round2(material)
	x.Payable = round2(x.WorkAmount + x.MaterialAmount - x.Deduction)
	// 实收默认 0（未收款），客户欠款 = 应付 - 实收；收款走结算单「实收」或客户页「已收」
	x.Received = round2(x.Received)
	return ""
}

func (s *Server) createSettlement(w http.ResponseWriter, r *http.Request) {
	var x Settlement
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if msg := s.recalcSettlement(&x); msg != "" {
		fail(w, 400, msg)
		return
	}
		if x.CustomerID == 0 {
		if cid, cname := s.projectCustomer(x.ProjectID); cid > 0 || cname != "" {
			x.CustomerID = cid
			if strings.TrimSpace(x.Payee) == "" {
				x.Payee = cname
			}
		}
	}
	if x.CustomerID == 0 && strings.TrimSpace(x.Payee) != "" {
		x.CustomerID = s.ensureCustomerByName(x.Payee)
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
	err = tx.QueryRow(`INSERT INTO settlements
		(project_id, project_name, room, customer_id, contract_type, settle_no, settle_date, period_start, period_end,
		 payee, title, work_amount, material_amount, deduction, payable, received, remark, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) RETURNING id`,
		pid, x.ProjectName, x.Room, nullableID(x.CustomerID), x.ContractType, x.SettleNo, x.SettleDate, x.PeriodStart, x.PeriodEnd,
		x.Payee, x.Title, x.WorkAmount, x.MaterialAmount, x.Deduction, x.Payable, x.Received, x.Remark, t).Scan(&x.ID)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	for _, it := range x.Items {
		if _, err := tx.Exec(`INSERT INTO settlement_items
			(settlement_id, category, room, name, spec, unit, price_mode, quantity, unit_price, amount, sort_order)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
			x.ID, it.Category, it.Room, it.Name, it.Spec, it.Unit, it.PriceMode, it.Quantity, it.UnitPrice, it.Amount, it.SortOrder); err != nil {
			fail(w, 500, err.Error())
			return
		}
	}
	if x.Received > 0 {
		_, _ = tx.Exec(`INSERT INTO settlement_payments (settlement_id, amount, source, note, paid_at)
			VALUES (?,?,?,?,?)`, x.ID, x.Received, "manual", "建单时登记", t)
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	x.CreatedAt = t
	if x.ProjectID > 0 {
		x.ProjectName = s.projectNameOf(x.ProjectID)
	}
	writeJSON(w, 200, x)
}

func (s *Server) getSettlement(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	x, err := s.findSettlement(id)
	if err == sql.ErrNoRows {
		fail(w, 404, "结算单不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}

func (s *Server) findSettlement(id int64) (Settlement, error) {
	var x Settlement
	err := s.db.QueryRow(`SELECT s.id, COALESCE(s.project_id,0),
		COALESCE(NULLIF(p.name,''), s.project_name), COALESCE(NULLIF(c.name,''), s.payee),
		s.room, COALESCE(s.customer_id,0), s.contract_type, s.settle_no, s.settle_date,
		s.period_start, s.period_end, s.payee, s.title, s.work_amount, s.material_amount,
		s.deduction, s.payable, s.received, s.remark, s.settled, s.settled_at, s.created_at
		FROM settlements s
		LEFT JOIN projects p ON p.id = s.project_id
		LEFT JOIN customers c ON c.id = s.customer_id
		WHERE s.id = ?`, id).
		Scan(&x.ID, &x.ProjectID, &x.ProjectName, &x.CustomerName, &x.Room, &x.CustomerID, &x.ContractType, &x.SettleNo, &x.SettleDate, &x.PeriodStart,
			&x.PeriodEnd, &x.Payee, &x.Title, &x.WorkAmount, &x.MaterialAmount,
			&x.Deduction, &x.Payable, &x.Received, &x.Remark, &x.Settled, &x.SettledAt, &x.CreatedAt)
	if err != nil {
		return x, err
	}
	rows, err := s.db.Query(`SELECT id, category, room, name, spec, unit, price_mode, quantity, unit_price, amount, sort_order
		FROM settlement_items WHERE settlement_id = ? ORDER BY sort_order, id`, id)
	if err != nil {
		return x, err
	}
	defer rows.Close()
	x.Items = make([]SettlementItem, 0)
	for rows.Next() {
		var it SettlementItem
		if err := rows.Scan(&it.ID, &it.Category, &it.Room, &it.Name, &it.Spec, &it.Unit, &it.PriceMode, &it.Quantity, &it.UnitPrice,
			&it.Amount, &it.SortOrder); err != nil {
			return x, err
		}
		x.Items = append(x.Items, it)
	}
	return x, nil
}

func (s *Server) deleteSettlement(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	res, err := s.db.Exec(`DELETE FROM settlements WHERE id = ?`, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "结算单不存在")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) exportSettlement(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	x, err := s.findSettlement(id)
	if err == sql.ErrNoRows {
		fail(w, 404, "结算单不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	data, err := buildSettlementXLSX(x)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	name := strings.TrimSpace(x.ProjectName)
	if name == "" {
		name = strings.TrimSpace(x.SettleNo)
	}
	if name == "" {
		name = fmt.Sprintf("结算单-%d", x.ID)
	}
	writeXLSX(w, sanitizeFilename(name)+".xlsx", data)
}

// updateSettlementReceived 登记实收金额。
func (s *Server) updateSettlementReceived(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var in struct {
		Received float64 `json:"received"`
		Note     string  `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if in.Received < 0 {
		fail(w, 400, "已收金额不能为负")
		return
	}
	// 已结的不能改实收
	if x, err := s.findSettlement(id); err == nil && x.Settled {
		fail(w, 409, "该结算单已结清，不能再修改实收金额")
		return
	}
	var oldReceived float64
	if err := s.db.QueryRow(`SELECT received FROM settlements WHERE id = ?`, id).Scan(&oldReceived); err != nil {
		fail(w, 404, "结算单不存在")
		return
	}
	delta := round2(in.Received - oldReceived)
	res, err := s.db.Exec(`UPDATE settlements SET received = ? WHERE id = ?`, round2(in.Received), id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "结算单不存在")
		return
	}
	if delta != 0 {
		note := strings.TrimSpace(in.Note)
		if note == "" {
			note = "手动登记实收"
		}
		_, _ = s.db.Exec(`INSERT INTO settlement_payments (settlement_id, amount, source, note, paid_at)
			VALUES (?,?,?,?,?)`, id, delta, "manual", note, now())
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "received": round2(in.Received)})
}

// listSettlementPayments 结算单的实收记录
func (s *Server) listSettlementPayments(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	rows, err := s.db.Query(`SELECT id, amount, source, note, paid_at FROM settlement_payments
		WHERE settlement_id = ? ORDER BY id DESC LIMIT 200`, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var pid int64
		var amount float64
		var source, note, paidAt string
		if err := rows.Scan(&pid, &amount, &source, &note, &paidAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out = append(out, map[string]any{"id": pid, "amount": amount, "source": source, "note": note, "paid_at": paidAt})
	}
	writeJSON(w, 200, out)
}

// updateSettlement 编辑结算单（已结的不可改）。
func (s *Server) updateSettlement(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	old, err := s.findSettlement(id)
	if err == sql.ErrNoRows {
		fail(w, 404, "结算单不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if old.Settled {
		fail(w, 409, "该结算单已结清，不能再修改")
		return
	}

	var x Settlement
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if msg := s.recalcSettlement(&x); msg != "" {
		fail(w, 400, msg)
		return
	}
	x.ID = id

		if x.CustomerID == 0 {
		if cid, cname := s.projectCustomer(x.ProjectID); cid > 0 || cname != "" {
			x.CustomerID = cid
			if strings.TrimSpace(x.Payee) == "" {
				x.Payee = cname
			}
		}
	}
	if x.CustomerID == 0 && strings.TrimSpace(x.Payee) != "" {
		x.CustomerID = s.ensureCustomerByName(x.Payee)
	}
tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	var pid any
	if x.ProjectID > 0 {
		pid = x.ProjectID
	}
	if _, err := tx.Exec(`UPDATE settlements SET
			project_id=?, project_name=?, room=?, customer_id=?, contract_type=?, settle_no=?, settle_date=?,
			period_start=?, period_end=?, payee=?, title=?, work_amount=?, material_amount=?,
			deduction=?, payable=?, received=?, remark=?
		WHERE id=?`,
		pid, x.ProjectName, x.Room, nullableID(x.CustomerID), x.ContractType, x.SettleNo, x.SettleDate,
		x.PeriodStart, x.PeriodEnd, x.Payee, x.Title, x.WorkAmount, x.MaterialAmount,
		x.Deduction, x.Payable, x.Received, x.Remark, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if _, err := tx.Exec(`DELETE FROM settlement_items WHERE settlement_id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	for _, it := range x.Items {
		if _, err := tx.Exec(`INSERT INTO settlement_items
			(settlement_id, category, room, name, spec, unit, price_mode, quantity, unit_price, amount, sort_order)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
			id, it.Category, it.Room, it.Name, it.Spec, it.Unit, it.PriceMode, it.Quantity, it.UnitPrice, it.Amount, it.SortOrder); err != nil {
			fail(w, 500, err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) settleSettlement(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	res, err := s.db.Exec(`UPDATE settlements SET settled = 1,
		settled_at = CASE WHEN settled_at = '' THEN ? ELSE settled_at END
		WHERE id = ? AND settled = 0`, now(), id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, err := s.findSettlement(id); err == sql.ErrNoRows {
			fail(w, 404, "结算单不存在")
			return
		}
		fail(w, 409, "该结算单已经结清")
		return
	}
	// 结算结清后，把对应的报价单自动标记为已完成（未标记的才动）
	s.completeQuotationOfSettlement(id)

	out, err := s.findSettlement(id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// completeQuotationOfSettlement 找到结算单对应项目的报价单，未完成则自动标记完成。
func (s *Server) completeQuotationOfSettlement(settlementID int64) {
	var projectID int64
	var projectName string
	if err := s.db.QueryRow(`SELECT COALESCE(project_id,0), project_name FROM settlements WHERE id = ?`, settlementID).
		Scan(&projectID, &projectName); err != nil {
		return
	}
	// 优先按项目关联，其次按项目名匹配
	if projectID > 0 {
		if _, err := s.db.Exec(`UPDATE quotations SET completed = 1, completed_at = ?
			WHERE project_id = ? AND completed = 0`, now(), projectID); err == nil {
			return
		}
	}
	if projectName != "" {
		_, _ = s.db.Exec(`UPDATE quotations SET completed = 1, completed_at = ?
			WHERE project_id IS NULL AND project_name = ? AND completed = 0`, now(), projectName)
	}
}

// updateSettlementPayment 修改一条已收记录（改金额会同步调整结算单已收金额）。
func (s *Server) updateSettlementPayment(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("id")
	pid := r.PathValue("pid")
	var sID, pID int64
	if _, err := fmt.Sscanf(sid, "%d", &sID); err != nil {
		fail(w, 400, "无效结算单 ID")
		return
	}
	if _, err := fmt.Sscanf(pid, "%d", &pID); err != nil {
		fail(w, 400, "无效记录 ID")
		return
	}
	var in struct {
		Amount float64 `json:"amount"`
		Note   string  `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}

	var settled bool
	if err := s.db.QueryRow(`SELECT COALESCE(settled,0) FROM settlements WHERE id = ?`, sID).Scan(&settled); err != nil {
		fail(w, 404, "结算单不存在")
		return
	}
	if settled {
		fail(w, 409, "该结算单已结清，不能再修改已收记录")
		return
	}

	var oldAmount float64
	var oldNote string
	if err := s.db.QueryRow(`SELECT amount, note FROM settlement_payments WHERE id = ? AND settlement_id = ?`, pID, sID).
		Scan(&oldAmount, &oldNote); err != nil {
		fail(w, 404, "记录不存在")
		return
	}

	delta := round2(in.Amount - oldAmount)
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE settlement_payments SET amount = ?, note = ? WHERE id = ?`, round2(in.Amount), in.Note, pID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if err := recomputeReceived(tx, sID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	var over int
	_ = tx.QueryRow(`SELECT CASE WHEN received > payable + 0.005 THEN 1 ELSE 0 END FROM settlements WHERE id = ?`, sID).Scan(&over)
	if over == 1 {
		tx.Rollback()
		fail(w, 400, "修改后已收金额会超过应付金额，已取消")
		return
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "delta": delta})
}

// deleteSettlementPayment 删除一条已收记录（同步冲减结算单已收）。
func (s *Server) deleteSettlementPayment(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("id")
	pid := r.PathValue("pid")
	var sID, pID int64
	if _, err := fmt.Sscanf(sid, "%d", &sID); err != nil {
		fail(w, 400, "无效结算单 ID")
		return
	}
	if _, err := fmt.Sscanf(pid, "%d", &pID); err != nil {
		fail(w, 400, "无效记录 ID")
		return
	}
	var settled bool
	if err := s.db.QueryRow(`SELECT COALESCE(settled,0) FROM settlements WHERE id = ?`, sID).Scan(&settled); err != nil {
		fail(w, 404, "结算单不存在")
		return
	}
	if settled {
		fail(w, 409, "该结算单已结清，不能再删除已收记录")
		return
	}
	var amount float64
	if err := s.db.QueryRow(`SELECT amount FROM settlement_payments WHERE id = ? AND settlement_id = ?`, pID, sID).Scan(&amount); err != nil {
		fail(w, 404, "记录不存在")
		return
	}
	var cur float64
	_ = s.db.QueryRow(`SELECT received FROM settlements WHERE id = ?`, sID).Scan(&cur)
	if round2(cur-amount) < 0 {
		fail(w, 400, "删除后会变成负的已收金额，已取消（可先修改记录金额）")
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM settlement_payments WHERE id = ?`, pID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if err := recomputeReceived(tx, sID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}


// recomputeReceived 以「已收记录」为准重算单头已收金额，避免两者漂移出现负数。
func recomputeReceived(tx *sql.Tx, settlementID int64) error {
	var sum float64
	var cnt int
	if err := tx.QueryRow(`SELECT COALESCE(SUM(amount),0), COUNT(*) FROM settlement_payments WHERE settlement_id = ?`,
		settlementID).Scan(&sum, &cnt); err != nil {
		return err
	}
	if cnt == 0 {
		sum = 0
	}
	_, err := tx.Exec(`UPDATE settlements SET received = ? WHERE id = ?`, round2(sum), settlementID)
	return err
}
