package api

import (
	"net/http"
	"strings"
)

type MaterialRule struct {
	ID            int64   `json:"id"`
	LaborCategory string  `json:"labor_category"`
	LaborName     string  `json:"labor_name"`
	MaterialID    int64   `json:"material_id"`
	MaterialName  string  `json:"material_name"`
	MaterialSpec  string  `json:"material_spec"`
	MaterialUnit  string  `json:"material_unit"`
	MaterialPrice float64 `json:"material_price"`
	Factor        float64 `json:"factor"`
	LossRate      float64 `json:"loss_rate"`
	Remark        string  `json:"remark"`
}

// listMaterialRules 用料规则（可按工序过滤），带出材料信息。
func (s *Server) listMaterialRules(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where := []string{"1=1"}
	args := []any{}
	if v := strings.TrimSpace(q.Get("labor_category")); v != "" {
		where = append(where, "r.labor_category = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(q.Get("labor_name")); v != "" {
		where = append(where, "r.labor_name = ?")
		args = append(args, v)
	}
	rows, err := s.db.Query(`
		SELECT r.id, r.labor_category, r.labor_name, r.material_id,
		       p.name, p.spec, p.unit, p.price, r.factor, r.loss_rate, r.remark
		FROM material_rules r JOIN price_items p ON p.id = r.material_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY r.labor_category, r.labor_name, r.id`, args...)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]MaterialRule, 0)
	for rows.Next() {
		var x MaterialRule
		if err := rows.Scan(&x.ID, &x.LaborCategory, &x.LaborName, &x.MaterialID,
			&x.MaterialName, &x.MaterialSpec, &x.MaterialUnit, &x.MaterialPrice,
			&x.Factor, &x.LossRate, &x.Remark); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func (s *Server) createMaterialRule(w http.ResponseWriter, r *http.Request) {
	var in MaterialRule
	if err := decode(r, &in); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	in.LaborName = strings.TrimSpace(in.LaborName)
	if in.LaborName == "" || in.MaterialID <= 0 {
		fail(w, 400, "请选择工序与材料")
		return
	}
	if in.Factor <= 0 {
		in.Factor = 1
	}
	if in.LossRate < 0 {
		in.LossRate = 0
	}
	_, err := s.db.Exec(`INSERT INTO material_rules
		(labor_category, labor_name, material_id, factor, loss_rate, remark, created_at)
		VALUES (?,?,?,?,?,?,?)
		ON CONFLICT(labor_category, labor_name, material_id) DO UPDATE SET
			factor = excluded.factor, loss_rate = excluded.loss_rate, remark = excluded.remark`,
		in.LaborCategory, in.LaborName, in.MaterialID, round2(in.Factor), round2(in.LossRate), in.Remark, now())
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) deleteMaterialRule(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	if _, err := s.db.Exec(`DELETE FROM material_rules WHERE id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
