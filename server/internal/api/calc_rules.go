package api

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
	"strings"
)

type CalcRuleItem struct {
	ID           int64   `json:"id"`
	MaterialName string  `json:"material_name"`
	Unit         string  `json:"unit"`
	Basis        string  `json:"basis"`     // area=每㎡用量，perimeter=每米用量
	PieceLen     float64 `json:"piece_len"`  // 单根长度（米），>0 时把米换算成根
	PieceSpec    string  `json:"piece_spec"`  // 按排版时单块规格，如 300*600（毫米）
	RoundMode    string  `json:"round_mode"`  // whole=整片进位（材料不可切），half=半片进位（片材可切）
	Factor       float64 `json:"factor"`
	LossRate     float64 `json:"loss_rate"`
}

type CalcRule struct {
	ID       int64         `json:"id"`
	Name     string        `json:"name"`
	Category string        `json:"category"`
	Note    string         `json:"note"`
	Builtin bool           `json:"builtin"`
	Items   []CalcRuleItem `json:"items"`
}

// seedCalcRules 内置算料规则：启动时同步（新增的补上，下线的删掉，已有条目不重复）。
func seedCalcRules(db *sql.DB) error {
	type row struct {
		name   string
		unit   string
		factor float64
		loss   float64
	}
	seeds := []struct {
		name     string
		category string
		note     string
		rows     []row
	}{
		{"石膏板平顶（单层）", "吊顶", "每 1 ㎡ 吊顶面积", []row{
			{"纸面石膏板", "张", 0.36, 5},
			{"主龙骨", "根", 1.2, 3},
			{"副龙骨", "根", 2.6, 3},
			{"吊杆", "根", 1.2, 2},
			{"膨胀螺丝", "个", 1.2, 3},
			{"自攻钉 ST25", "盒", 0.02, 5},
		}},
		{"石膏板平顶（双层）", "吊顶", "每 1 ㎡ 吊顶面积，两层石膏板", []row{
			{"纸面石膏板", "张", 0.72, 8},
			{"主龙骨", "根", 1.2, 3},
			{"副龙骨", "根", 2.6, 3},
			{"吊杆", "根", 1.2, 2},
			{"膨胀螺丝", "个", 1.2, 3},
			{"长自攻钉 ST35", "盒", 0.045, 5},
		}},
		{"轻钢龙骨吊顶（单层石膏板）", "吊顶", "每 1 ㎡，四周一圈木龙骨", []row{
			{"纸面石膏板", "张", 0.36, 5},
			{"主龙骨", "根", 1.2, 3},
			{"副龙骨", "根", 2.6, 3},
			{"吊杆", "根", 1.2, 2},
			{"膨胀螺丝", "个", 1.2, 3},
			{"木龙骨（四周）", "米", 1.0, 5},
			{"自攻钉 ST25", "盒", 0.02, 5},
		}},
		{"轻钢龙骨吊顶（9厘板+石膏板）", "吊顶", "每 1 ㎡，四周一圈木龙骨；两层板用不同螺丝", []row{
			{"9厘底板", "张", 0.36, 5},
			{"纸面石膏板", "张", 0.36, 5},
			{"主龙骨", "根", 1.2, 3},
			{"副龙骨", "根", 2.6, 3},
			{"吊杆", "根", 1.2, 2},
			{"膨胀螺丝", "个", 1.2, 3},
			{"木龙骨（四周）", "米", 1.0, 5},
			{"9厘板专用螺丝", "盒", 0.03, 5},
			{"自攻钉 ST25", "盒", 0.02, 5},
		}},
		{"轻钢龙骨吊顶（双层石膏板）", "吊顶", "每 1 ㎡，四周一圈木龙骨；双层需长螺丝", []row{
			{"纸面石膏板", "张", 0.72, 8},
			{"主龙骨", "根", 1.2, 3},
			{"副龙骨", "根", 2.6, 3},
			{"吊杆", "根", 1.2, 2},
			{"膨胀螺丝", "个", 1.2, 3},
			{"木龙骨（四周）", "米", 1.0, 5},
			{"长自攻钉 ST35", "盒", 0.045, 5},
		}},
		{"木龙骨吊顶", "吊顶", "每 1 ㎡，木龙骨 30×40 间距 400", []row{
			{"木龙骨", "米", 3.5, 5},
			{"纸面石膏板", "张", 0.36, 5},
			{"9厘底板", "张", 0.36, 5},
			{"F30 钉", "盒", 0.02, 5},
			{"ST38 钉", "盒", 0.02, 5},
			{"T50 钉", "盒", 0.015, 5},
			{"膨胀螺丝", "个", 1.2, 3},
		}},
		{"双眼皮吊顶", "吊顶", "每 1 米（普通双眼皮边吊）", []row{
			{"纸面石膏板", "张", 0.40, 8},
			{"木龙骨", "米", 1.20, 5},
			{"自攻钉 ST25", "盒", 0.02, 5},
		}},
		{"极窄双眼皮吊顶", "吊顶", "每 1 米（极窄边吊）", []row{
			{"纸面石膏板", "张", 0.30, 8},
			{"木龙骨", "米", 0.90, 5},
			{"自攻钉 ST25", "盒", 0.015, 5},
		}},
		{"300*600 铝天花", "吊顶", "每 1 ㎡", []row{
			{"300*600铝扣板", "㎡", 1.05, 5},
			{"三角龙骨", "米", 2.00, 3},
			{"主龙骨", "根", 1.20, 3},
			{"吊杆", "根", 1.20, 2},
			{"膨胀螺丝", "个", 1.20, 3},
		}},
		{"600*600 铝天花", "吊顶", "每 1 ㎡", []row{
			{"600*600铝扣板", "㎡", 1.05, 5},
			{"三角龙骨", "米", 1.60, 3},
			{"主龙骨", "根", 1.20, 3},
			{"吊杆", "根", 1.20, 2},
			{"膨胀螺丝", "个", 1.20, 3},
		}},
		{"蜂窝大板吊顶", "吊顶", "每 1 ㎡", []row{
			{"蜂窝大板", "㎡", 1.05, 5},
			{"蜂窝板专用龙骨", "米", 1.20, 3},
			{"吊杆", "根", 1.00, 2},
			{"膨胀螺丝", "个", 1.00, 3},
		}},
		{"轻钢龙骨隔墙", "隔墙", "每 1 ㎡ 墙面", []row{
			{"纸面石膏板", "张", 0.75, 5},
			{"竖向龙骨", "根", 1.5, 3},
			{"穿心龙骨", "根", 0.8, 3},
			{"自攻钉 ST25", "盒", 0.03, 5},
		}},
		{"柜体制作（含9厘底板）", "柜体", "每 1 ㎡ 柜体投影面积", []row{
			{"生态板", "张", 0.35, 8},
			{"9厘底板", "张", 0.20, 5},
			{"背板", "张", 0.12, 5},
			{"封边条", "米", 6, 5},
		}},
	}

	// 1) 下掉不在清单里的内置规则
	names := make([]string, 0, len(seeds))
	for _, sd := range seeds {
		names = append(names, sd.name)
	}
	q := `DELETE FROM calc_rule_items WHERE rule_id IN (SELECT id FROM calc_rules WHERE builtin = 1 AND name NOT IN (?` +
		strings.Repeat(",?", len(names)-1) + `))`
	args := make([]any, len(names))
	for i, n := range names {
		args[i] = n
	}
	if _, err := db.Exec(q, args...); err != nil {
		return err
	}
	q2 := `DELETE FROM calc_rules WHERE builtin = 1 AND name NOT IN (?` + strings.Repeat(",?", len(names)-1) + `)`
	if _, err := db.Exec(q2, args...); err != nil {
		return err
	}

	for _, sd := range seeds {
		var id int64
		var edited bool
		err := db.QueryRow(`SELECT id, COALESCE(edited,0) FROM calc_rules WHERE name = ?`, sd.name).Scan(&id, &edited)
		if err == sql.ErrNoRows {
			if err := db.QueryRow(`INSERT INTO calc_rules (name, category, note, builtin, created_at)
				VALUES (?,?,?,1,?) RETURNING id`, sd.name, sd.category, sd.note, now()).Scan(&id); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if edited {
			// 用户改过的规则保持原样，不补默认条目
			continue
		}
		if sd.category != "" {
			_, _ = db.Exec(`UPDATE calc_rules SET category = ? WHERE id = ? AND COALESCE(category,'') = ''`, sd.category, id)
		}
		for i, r := range sd.rows {
			var cnt int
			if err := db.QueryRow(`SELECT COUNT(*) FROM calc_rule_items WHERE rule_id = ? AND material_name = ?`,
				id, r.name).Scan(&cnt); err != nil {
				return err
			}
			if cnt > 0 {
				continue
			}
			if _, err := db.Exec(`INSERT INTO calc_rule_items (rule_id, material_name, unit, factor, loss_rate, sort_order)
				VALUES (?,?,?,?,?,?)`, id, r.name, r.unit, r.factor, r.loss, i); err != nil {
				return err
			}
		}
	}
	// 内置规则用到的材料，缺的补进价格明细（单价 0 待填），再补每件规格
	_ = ensureMaterialsFromRules(db)
	_ = fillPieceSpecs(db)
	return nil
}

// ensureMaterialsFromRules 遍历所有规则的用料，缺失的材料自动建到价格明细。
func ensureMaterialsFromRules(db *sql.DB) error {
	rows, err := db.Query(`SELECT material_name, unit FROM calc_rule_items`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type kv struct{ name, unit string }
	all := make([]kv, 0)
	for rows.Next() {
		var k kv
		if err := rows.Scan(&k.name, &k.unit); err != nil {
			return err
		}
		all = append(all, k)
	}
	for _, k := range all {
		if err := ensureMaterialItem(db, k.name, k.unit); err != nil {
			return err
		}
	}
	return nil
}

// listCalcRules 所有算料规则（含明细）。
func (s *Server) listCalcRules(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT id, name, category, note, builtin FROM calc_rules ORDER BY builtin DESC, category, id`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]CalcRule, 0)
	index := map[int64]int{}
	for rows.Next() {
		var x CalcRule
		if err := rows.Scan(&x.ID, &x.Name, &x.Category, &x.Note, &x.Builtin); err != nil {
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
	rows, err := s.db.Query(`SELECT id, material_name, unit, basis, piece_len, piece_spec, round_mode, factor, loss_rate FROM calc_rule_items
		WHERE rule_id = ? ORDER BY sort_order, id`, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CalcRuleItem, 0)
	for rows.Next() {
		var it CalcRuleItem
		if err := rows.Scan(&it.ID, &it.MaterialName, &it.Unit, &it.Basis, &it.PieceLen, &it.PieceSpec, &it.RoundMode, &it.Factor, &it.LossRate); err != nil {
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
	if err := tx.QueryRow(`INSERT INTO calc_rules (name, category, note, builtin, created_at) VALUES (?,?,?,0,?) RETURNING id`,
		in.Name, in.Category, in.Note, now()).Scan(&id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	for i, it := range in.Items {
		if strings.TrimSpace(it.MaterialName) == "" {
			continue
		}
		basis := it.Basis
		if basis != "perimeter" && basis != "layout" {
			basis = "area"
		}
		roundMode := it.RoundMode
		if roundMode != "half" {
			roundMode = "whole"
		}
		if _, err := tx.Exec(`INSERT INTO calc_rule_items (rule_id, material_name, unit, basis, piece_len, piece_spec, round_mode, factor, loss_rate, sort_order)
			VALUES (?,?,?,?,?,?,?,?,?,?)`, id, strings.TrimSpace(it.MaterialName), it.Unit, basis, round2(it.PieceLen), it.PieceSpec, roundMode, round2(it.Factor), round2(it.LossRate), i); err != nil {
			fail(w, 500, err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.ensureCalcRuleMaterials(in.Items)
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
	type ruleRow struct {
		Qty       float64
		Name      string
		Unit      string
		Factor    float64
		Loss      float64
		PieceLen  float64
		Basis     string
		PieceSpec string
		RoundMode string
	}

	// 先一次性取材料规格与单价（单连接数据库不能在遍历 rows 时再查询）
	type spec struct {
		PieceLen  float64
		PieceArea float64
		Price     float64
		PriceArea float64
	}
	specs := map[string]spec{}
	if rows, err := s.db.Query(`SELECT name, piece_len, piece_area, price, price_area FROM price_items WHERE kind = 'material'`); err == nil {
		for rows.Next() {
			var n string
			var sp spec
			if err := rows.Scan(&n, &sp.PieceLen, &sp.PieceArea, &sp.Price, &sp.PriceArea); err == nil {
				// 同名材料：把各条里填了的规格/价格合并起来（历史重复数据也能对上）
				if old, ok := specs[n]; ok {
					if old.PieceLen == 0 {
						old.PieceLen = sp.PieceLen
					}
					if old.PieceArea == 0 {
						old.PieceArea = sp.PieceArea
					}
					if old.Price == 0 {
						old.Price = sp.Price
					}
					if old.PriceArea == 0 {
						old.PriceArea = sp.PriceArea
					}
					specs[n] = old
				} else {
					specs[n] = sp
				}
			}
		}
		rows.Close()
	}

	// 尺寸规则算好的材料（前端按行尺寸算好存成 JSON），这里一并累加
	type storedMat struct {
		Name  string  `json:"name"`
		Unit  string  `json:"unit"`
		Qty   float64 `json:"qty"`
		Price float64 `json:"price"`
	}
	sizeRows, errSize := s.db.Query(`SELECT size_mats FROM quotation_items
		WHERE quotation_id = ? AND size_rule_id > 0 AND size_mats <> ''`, q.ID)
	sizeMats := make([]storedMat, 0, 32)
	if errSize == nil {
		for sizeRows.Next() {
			var raw string
			if err := sizeRows.Scan(&raw); err == nil && raw != "" {
				var arr []storedMat
				if json.Unmarshal([]byte(raw), &arr) == nil {
					sizeMats = append(sizeMats, arr...)
				}
			}
		}
		sizeRows.Close()
	}

	// 再读完材料行，最后计算
	raw := make([]ruleRow, 0, 64)
	rows, err := s.db.Query(`
		SELECT qi.quantity, cri.material_name, cri.unit, cri.factor, cri.loss_rate,
		       cri.piece_len, cri.basis, cri.piece_spec, cri.round_mode
		FROM quotation_items qi
		JOIN calc_rule_items cri ON cri.rule_id = qi.calc_rule_id
		WHERE qi.quotation_id = ?`, q.ID)
	if err != nil {
		return nil
	}
	for rows.Next() {
		var r ruleRow
		if err := rows.Scan(&r.Qty, &r.Name, &r.Unit, &r.Factor, &r.Loss, &r.PieceLen, &r.Basis, &r.PieceSpec, &r.RoundMode); err != nil {
			continue
		}
		raw = append(raw, r)
	}
	rows.Close()

	type acc struct {
		Qty   float64
		Unit  string
		Price float64
	}
	sum := map[string]*acc{}
	for _, r := range raw {
		v := r.Qty * r.Factor * (1 + r.Loss/100)
		unit := r.Unit
		pieceLen := r.PieceLen

		// 按排版：数量 ÷ 单块面积 = 片数
		if r.Basis == "layout" {
			if w, h, ok := parsePieceSpec(r.PieceSpec); ok && w > 0 && h > 0 {
				if pieceArea := (w / 1000) * (h / 1000); pieceArea > 0 {
					if r.RoundMode == "half" {
						v = piecesHalf(v / pieceArea)
					} else {
						v = math.Ceil(v / pieceArea)
					}
					if unit == "" || unit == "米" || unit == "m" || unit == "㎡" || unit == "m2" || unit == "m²" {
						unit = "片"
					}
				}
			}
		}

		// 条材：有单根长度就按根换算
		//   按周长（每米用量）或单位本来就是米，才需要把米数除成根数；
		//   按面积且单位已是根/片的（如主龙骨 0.5 根/㎡）不能除
		if pieceLen <= 0 {
			pieceLen = specs[r.Name].PieceLen
		}
		needPiece := r.Basis == "perimeter" || unit == "米" || unit == "m" || unit == ""
		if pieceLen > 0 && needPiece {
			v = math.Ceil(v/pieceLen-1e-9)
			if unit == "" || unit == "米" || unit == "m" {
				unit = "根"
			}
		}

		// 面积类材料的单位处理：
		//   系数≈1 → 结果还是面积，按「每片面积」折算成片
		//   系数≠1 → 系数本身已把面积换算成件数（如 2.7 片/㎡、0.36 张/㎡），只改单位
		if unit == "㎡" || unit == "m2" || unit == "m²" {
			sp := specs[r.Name]
			pa := sp.PieceArea
			switch {
			// 材料有每平方价
			case sp.PriceArea > 0:
				if r.Factor >= 1 {
					// 系数 ≥1 → 结果本身就是件数，单价按「平方价 × 每片面积」折算
					unit = "片"
				}
			case math.Abs(r.Factor-1) < 1e-9 && pa > 0:
				v = math.Ceil(v/pa-1e-9)
				unit = "片"
			case math.Abs(r.Factor-1) >= 1e-9:
				unit = "片"
			}
		}

		// 整件单位（根/张/片/个…）不能有小零头
		if discreteUnit(unit) {
			v = math.Ceil(v - 1e-9)
		}

		if a, ok := sum[r.Name]; ok {
			if a.Unit == unit {
				a.Qty += v
			} else {
				a.Qty += v
			}
		} else {
			sum[r.Name] = &acc{Qty: v, Unit: unit}
		}
	}

	for _, m := range sizeMats {
		if m.Name == "" || m.Qty <= 0 {
			continue
		}
		if a, ok := sum[m.Name]; ok {
			a.Qty += m.Qty
		} else {
			sum[m.Name] = &acc{Qty: m.Qty, Unit: m.Unit}
		}
	}

	out := make([]map[string]any, 0, len(sum))
	for name, a := range sum {
		sp := specs[name]
		price := sp.Price
		if a.Unit == "㎡" || a.Unit == "m2" || a.Unit == "m²" {
			if sp.PriceArea > 0 {
				price = sp.PriceArea
			}
		} else if price == 0 && sp.PriceArea > 0 && sp.PieceArea > 0 {
			// 每片单价 = 每平方单价 × 每片面积
			price = round2(sp.PriceArea * sp.PieceArea)
		}
		out = append(out, map[string]any{
			"name": name, "unit": a.Unit, "qty": round2(a.Qty),
			"price": round2(price), "amount": round2(a.Qty * price),
		})
	}
	return out
}

// SeedCalcRules 启动时写入内置规则。
func SeedCalcRules(db *sql.DB) error { return seedCalcRules(db) }

// quotationMaterials 某张已保存报价单的材料清单。
func (s *Server) quotationMaterials(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, 200, map[string]any{
		"quotation_id":   q.ID,
		"project_name":   q.ProjectName,
		"client":         q.Client,
		"note":           q.Remark,
		"calc_rule_note": "",
		"items":          s.computeQuotationMaterials(q),
	})
}

// updateCalcRule 编辑规则（内置也可以改），整组替换用料。
func (s *Server) updateCalcRule(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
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
	res, err := tx.Exec(`UPDATE calc_rules SET name = ?, category = ?, note = ?, edited = 1 WHERE id = ?`,
		in.Name, in.Category, in.Note, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "规则不存在")
		return
	}
	if _, err := tx.Exec(`DELETE FROM calc_rule_items WHERE rule_id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	for i, it := range in.Items {
		name := strings.TrimSpace(it.MaterialName)
		if name == "" {
			continue
		}
		basis := it.Basis
		if basis != "perimeter" && basis != "layout" {
			basis = "area"
		}
		roundMode := it.RoundMode
		if roundMode != "half" {
			roundMode = "whole"
		}
		if _, err := tx.Exec(`INSERT INTO calc_rule_items (rule_id, material_name, unit, basis, piece_len, piece_spec, round_mode, factor, loss_rate, sort_order)
			VALUES (?,?,?,?,?,?,?,?,?,?)`, id, name, it.Unit, basis, round2(it.PieceLen), it.PieceSpec, roundMode, round2(it.Factor), round2(it.LossRate), i); err != nil {
			fail(w, 500, err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	s.ensureCalcRuleMaterials(in.Items)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
