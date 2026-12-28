package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))

	sqlStr := `SELECT p.id, p.name, p.site_address, p.client, p.contact, p.contract_amount,
	                  p.start_date, p.status, p.contract_type, p.remark,
	                  COALESCE(p.customer_id,0), COALESCE(NULLIF(c.name,''), p.client),
	                  COALESCE((SELECT q1.id FROM quotations q1 WHERE q1.project_id = p.id ORDER BY q1.id DESC LIMIT 1), 0),
	                  COALESCE((SELECT q2.quote_no FROM quotations q2 WHERE q2.project_id = p.id ORDER BY q2.id DESC LIMIT 1), ''),
	                  COALESCE((SELECT SUM(w.quantity) FROM worklogs w WHERE w.project_id = p.id AND w.mode = 'day' AND COALESCE(w.day_type,'') <> 'overtime'), 0),
	                  COALESCE((SELECT SUM(w.quantity) FROM worklogs w WHERE w.project_id = p.id AND (w.mode = 'hour' OR (w.mode = 'day' AND w.day_type = 'overtime'))), 0),
	                  COALESCE((SELECT COUNT(DISTINCT w.work_date) FROM worklogs w WHERE w.project_id = p.id), 0),
	                  COALESCE((SELECT MIN(w.work_date) FROM worklogs w WHERE w.project_id = p.id), ''),
	                  COALESCE((SELECT MAX(w.work_date) FROM worklogs w WHERE w.project_id = p.id), ''),
	                  p.created_at, p.updated_at
	           FROM projects p LEFT JOIN customers c ON c.id = p.customer_id WHERE 1=1`
	args := []any{}
	if q != "" {
		sqlStr += ` AND (p.name LIKE ? OR p.client LIKE ? OR p.site_address LIKE ?)`
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	if status != "" {
		sqlStr += ` AND p.status = ?`
		args = append(args, status)
	}
	sqlStr += ` ORDER BY p.id DESC`

	rows, err := s.db.Query(sqlStr, args...)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()

	out := make([]Project, 0)
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.SiteAddress, &p.Client, &p.Contact,
			&p.ContractAmount, &p.StartDate, &p.Status, &p.ContractType, &p.Remark,
			&p.CustomerID, &p.CustomerName,
			&p.QuotationID, &p.QuotationNo, &p.WorkDays, &p.WorkHours, &p.WorkDateCount, &p.FirstWorkDate, &p.LastWorkDate, &p.CreatedAt, &p.UpdatedAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out = append(out, p)
	}
	writeJSON(w, 200, out)
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	var p Project
	if err := decode(r, &p); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		fail(w, 400, "项目名称不能为空")
		return
	}
	if p.Status == "" {
		p.Status = "active"
	}
	if p.ContractType == "" {
		p.ContractType = "包工包料"
	}
	t := now()
	if p.CustomerID == 0 && strings.TrimSpace(p.Client) != "" {
		p.CustomerID = s.ensureCustomerByName(p.Client)
	}
	err := s.db.QueryRow(`INSERT INTO projects
		(name, site_address, client, contact, contract_amount, start_date, status, contract_type, remark, customer_id, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?) RETURNING id`,
		p.Name, p.SiteAddress, p.Client, p.Contact, round2(p.ContractAmount),
		p.StartDate, p.Status, p.ContractType, p.Remark, p.CustomerID, t, t).Scan(&p.ID)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	p.CreatedAt, p.UpdatedAt = t, t
	writeJSON(w, 200, p)
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var p Project
	err = s.db.QueryRow(`SELECT p.id, p.name, p.site_address, p.client, p.contact, p.contract_amount,
		p.start_date, p.status, p.contract_type, p.remark,
		COALESCE((SELECT id FROM quotations WHERE project_id = p.id ORDER BY id DESC LIMIT 1), 0),
		COALESCE((SELECT quote_no FROM quotations WHERE project_id = p.id ORDER BY id DESC LIMIT 1), ''),
		p.created_at, p.updated_at
		FROM projects p WHERE p.id = ?`, id).
		Scan(&p.ID, &p.Name, &p.SiteAddress, &p.Client, &p.Contact, &p.ContractAmount,
			&p.StartDate, &p.Status, &p.ContractType, &p.Remark,
			&p.QuotationID, &p.QuotationNo, &p.CreatedAt, &p.UpdatedAt)
	if isNoRows(err) {
		fail(w, 404, "项目不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, p)
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var p Project
	if err := decode(r, &p); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		fail(w, 400, "项目名称不能为空")
		return
	}
	res, err := s.db.Exec(`UPDATE projects SET name=?, site_address=?, client=?, contact=?,
		contract_amount=?, start_date=?, status=?, contract_type=?, remark=?, updated_at=? WHERE id=?`,
		p.Name, p.SiteAddress, p.Client, p.Contact, round2(p.ContractAmount),
		p.StartDate, p.Status, p.ContractType, p.Remark, now(), id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "项目不存在")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) deleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var workCount int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM worklogs WHERE project_id = ?`, id).Scan(&workCount)
	if workCount > 0 {
		fail(w, 400, "该项目下已有记工记录，请先删除记录")
		return
	}
	res, err := s.db.Exec(`DELETE FROM projects WHERE id = ?`, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "项目不存在")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	var sum Summary
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM projects`).Scan(&sum.ProjectCount)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM workers`).Scan(&sum.WorkerCount)

	month := now()[:7]
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM worklogs`).Scan(&sum.WorkAmount)
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM materials`).Scan(&sum.MaterialAmount)
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM worklogs WHERE substr(work_date,1,7) = ?`, month).Scan(&sum.MonthWork)
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM materials WHERE substr(in_date,1,7) = ?`, month).Scan(&sum.MonthMaterial)
	writeJSON(w, 200, sum)
}

var _ = sql.ErrNoRows

func (s *Server) projectNameOf(id int64) string {
	var name string
	_ = s.db.QueryRow(`SELECT name FROM projects WHERE id = ?`, id).Scan(&name)
	return name
}

// projectWorkerRates 取该项目参与记工的工人的平均单价（点工结算默认价用）。
func (s *Server) projectWorkerRates(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var count int
	var avgIn, avgEx sql.NullFloat64
	err = s.db.QueryRow(`SELECT COUNT(DISTINCT w.worker_id), AVG(k.internal_rate), AVG(k.external_rate)
		FROM worklogs w JOIN workers k ON k.id = w.worker_id
		WHERE w.project_id = ?`, id).Scan(&count, &avgIn, &avgEx)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"count":        count,
		"avg_internal": round2(avgIn.Float64),
		"avg_external": round2(avgEx.Float64),
	})
}

// listProjectWorklogWorkers 该工地有记工的员工及其累计工数（用于「添加工时」自动带出）。
func (s *Server) listProjectWorklogWorkers(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	rows, err := s.db.Query(`
		SELECT w.id, w.name, w.internal_rate, w.external_rate,
		       COALESCE(SUM(CASE WHEN k.mode = 'day' THEN k.quantity ELSE 0 END), 0) AS days,
		       COALESCE(SUM(CASE WHEN k.mode <> 'day' THEN k.quantity ELSE 0 END), 0) AS hours
		FROM worklogs k JOIN workers w ON w.id = k.worker_id
		WHERE k.project_id = ?
		GROUP BY w.id
		ORDER BY w.name`, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var wid int64
		var name string
		var internal, external, days, hours float64
		if err := rows.Scan(&wid, &name, &internal, &external, &days, &hours); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out = append(out, map[string]any{
			"id": wid, "name": name,
			"internal_rate": round2(internal), "external_rate": round2(external),
			"days": round2(days), "hours": round2(hours),
		})
	}
	writeJSON(w, 200, out)
}

// projectCustomer 取工地绑定的客户（id 与名称）。
func (s *Server) projectCustomer(projectID int64) (int64, string) {
	if projectID <= 0 {
		return 0, ""
	}
	var cid int64
	var name string
	_ = s.db.QueryRow(`SELECT COALESCE(p.customer_id,0), COALESCE(NULLIF(c.name,''), p.client)
		FROM projects p LEFT JOIN customers c ON c.id = p.customer_id WHERE p.id = ?`, projectID).Scan(&cid, &name)
	return cid, name
}
