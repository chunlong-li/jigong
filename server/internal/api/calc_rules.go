package api

import (
	"database/sql"
	"net/http"
	"strings"
)

type CalcRuleItem struct {
	ID           int64   `json:"id"`
	MaterialName string  `json:"material_name"`
	Unit         string  `json:"unit"`
	Factor       float64 `json:"factor"`
	LossRate     float64 `json:"loss_rate"`
}

type CalcRule struct {
	ID      int64          `json:"id"`
	Name    string         `json:"name"`
	Note    string         `json:"note"`
	Builtin bool           `json:"builtin"`
	Items   []CalcRuleItem `json:"items"`
}

// seedCalcRules 内置常见算料规则（首次启动写入，之后不动）。
func seedCalcRules(db *sql.DB) error {
	seeds := []struct {
		name string
		note string
		rows [][3]any // 材料名、单位、系数、损耗（用 any 简化）
	}{
		{"石膏板平顶", "每 1 ㎡ 吊顶面积的用料", [][3]any{
			{"纸面石膏板", "张", 0.36}, {"主龙骨", "根", 1.2}, {"副龙骨", "根", 2.6}, {"吊杆", "根", 1.2},
		}},
		{"轻钢龙骨隔墙", "每 1 ㎡ 墙面", [][3]any{
			{"纸面石膏板", "张", 0.75}, {"竖向龙骨", "根", 1.5}, {"穿心龙骨", "根", 0.8},
		}},
		{"墙面乳胶漆", "每 1 ㎡ 墙面（两遍）", [][3]any{
			{"乳胶漆", "kg", 0.35}, {"腻子粉", "kg", 1.5}, {"砂纸", "张", 0.5},
		}},
		{"铺地砖", "每 1 ㎡ 地面", [][3]any{
			{"瓷砖", "㎡", 1.05}, {"水泥", "kg", 15}, {"中砂", "m³", 0.03},
		}},
		{"柜体制作", "每 1 ㎡ 柜体投影面积", [][3]any{
			{"生态板", "张", 0.35}, {"封边条", "米", 6}, {"背板", "张", 0.12},
		}},
	}
	for _, sd := range seeds {
		var id int64
		err := db.QueryRow(`SELECT id FROM calc_rules WHERE name = ? AND builtin = 1`, sd.name).Scan(&id)
		if err == nil {
			continue
		}
		if err != sql.ErrNoRows {
			return err
		}
		if err := db.QueryRow(`INSERT INTO calc_rules (name, note, builtin, created_at)
			VALUES (?,?,1,?) RETURNING id`, sd.name, sd.note, now()).Scan(&id); err != nil {
			return err
		}
		for i, r := range sd.rows {
			loss := 3.0
			if _, err := db.Exec(`INSERT INTO calc_rule_items (rule_id, material_name, unit, factor, loss_rate, sort_order)
				VALUES (?,?,?,?,?,?)`, id, r[0], r[1], r[2], loss, i); err != nil {
				return err
			}
		}
	}
	return nil
}

// listCalcRules 所有算料规则（含明细）。
func (s *Server) listCalcRules(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT id, name, note, builtin FROM calc_rules ORDER BY builtin DESC, id`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]CalcRule, 0)
	index := map[int64]int{}
	for rows.Next() {
		var x CalcRule
		if err := rows.Scan(&x.ID, &x.Name, &x.Note, &x.Builtin); err != nil {
			fail(w, 500, err.Error())
			return
		}
		x.Items = []CalcRuleItem{}
		index[x.ID] = len(out)
		out = append(out, x)
	}
	for i := range out {
		items, err := s.loadCalcRuleItems(out[i].ID)
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		out[i].Items = items
	}
	writeJSON(w, 200, out)
}

func (s *Server) loadCalcRuleItems(ruleID int64) ([]CalcRuleItem, error) {
	rows, err := s.db.Query(`SELECT id, material_name, unit, factor, loss_rate FROM calc_rule_items
		WHERE rule_id = ? ORDER BY sort_order, id`, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CalcRuleItem, 0)
	for rows.Next() {
		var it CalcRuleItem
		if err := rows.Scan(&it.ID, &it.MaterialName, &it.Unit, &it.Factor, &it.LossRate); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Server) createCalcRule(w http.ResponseWriter, r *http.Request) {
	var in CalcRule
	if err := decode(r, &in); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		fail(w, 400, "请填写规则名称")
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	var id int64
	if err := tx.QueryRow(`INSERT INTO calc_rules (name, note, builtin, created_at) VALUES (?,?,0,?) RETURNING id`,
		in.Name, in.Note, now()).Scan(&id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	for i, it := range in.Items {
		if strings.TrimSpace(it.MaterialName) == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO calc_rule_items (rule_id, material_name, unit, factor, loss_rate, sort_order)
			VALUES (?,?,?,?,?,?)`, id, strings.TrimSpace(it.MaterialName), it.Unit, round2(it.Factor), round2(it.LossRate), i); err != nil {
			fail(w, 500, err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "id": id})
}

func (s *Server) deleteCalcRule(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var builtin bool
	if err := s.db.QueryRow(`SELECT builtin FROM calc_rules WHERE id = ?`, id).Scan(&builtin); err != nil {
		fail(w, 404, "规则不存在")
		return
	}
	if builtin {
		fail(w, 400, "内置规则不能删除")
		return
	}
	if _, err := s.db.Exec(`DELETE FROM calc_rules WHERE id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// computeQuotationMaterials 按报价单明细 + 算料规则汇总材料用量。
func (s *Server) computeQuotationMaterials(q Quotation) []map[string]any {
	type acc struct {
		Qty   float64
		Unit  string
		Price float64
	}
	sum := map[string]*acc{}
	rows, err := s.db.Query(`
		SELECT qi.quantity, cri.material_name, cri.unit, cri.factor, cri.loss_rate
		FROM quotation_items qi
		JOIN calc_rule_items cri ON cri.rule_id = qi.calc_rule_id
		WHERE qi.quotation_id = ?`, q.ID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var qty, factor, loss float64
		var name, unit string
		if err := rows.Scan(&qty, &name, &unit, &factor, &loss); err != nil {
			continue
		}
		v := qty * factor * (1 + loss/100)
		if a, ok := sum[name]; ok {
			a.Qty += v
		} else {
			sum[name] = &acc{Qty: v, Unit: unit}
		}
	}
	out := make([]map[string]any, 0, len(sum))
	for name, a := range sum {
		var price float64
		_ = s.db.QueryRow(`SELECT price FROM price_items WHERE name = ? ORDER BY id LIMIT 1`, name).Scan(&price)
		out = append(out, map[string]any{
			"name": name, "unit": a.Unit, "qty": round2(a.Qty),
			"price": round2(price), "amount": round2(a.Qty * price),
		})
	}
	return out
}


// SeedCalcRules 启动时写入内置规则。
func SeedCalcRules(db *sql.DB) error { return seedCalcRules(db) }
