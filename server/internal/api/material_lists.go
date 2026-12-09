package api

import (
	"database/sql"
	"net/http"
)

type MaterialListItem struct {
	Name   string  `json:"name"`
	Unit   string  `json:"unit"`
	Qty    float64 `json:"qty"`
	Price  float64 `json:"price"`
	Amount float64 `json:"amount"`
}

type MaterialList struct {
	ID          int64              `json:"id"`
	QuotationID int64              `json:"quotation_id"`
	ProjectID   int64              `json:"project_id"`
	Title       string             `json:"title"`
	ProjectName string             `json:"project_name"`
	Client      string             `json:"client"`
	Total       float64            `json:"total"`
	ItemCount   int                `json:"item_count"`
	CreatedAt   string             `json:"created_at"`
	Items       []MaterialListItem `json:"items"`
}

// matPrice 材料单价：按件价 + 每平方价
type matPrice struct {
	Piece     float64
	Area      float64
	PieceArea float64
}

// materialPriceMap 当前材料单价（按名称）。
func (s *Server) materialPriceMap() map[string]matPrice {
	out := map[string]matPrice{}
	rows, err := s.db.Query(`SELECT name, price, price_area, piece_area FROM price_items WHERE kind = 'material'`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var p matPrice
		if err := rows.Scan(&name, &p.Piece, &p.Area, &p.PieceArea); err == nil {
			out[name] = p
		}
	}
	return out
}

// unitPrice 按清单行的单位取价：㎡ 用每平方价（没填则退回件价）
func (p matPrice) unitPrice(unit string) float64 {
	if unit == "㎡" || unit == "m2" || unit == "m²" {
		if p.Area > 0 {
			return p.Area
		}
		return p.Piece
	}
	if p.Piece == 0 && p.Area > 0 && p.PieceArea > 0 {
		// 每片单价 = 每平方单价 × 每片面积
		return round2(p.Area * p.PieceArea)
	}
	return p.Piece
}

// refreshListPrices 按当前材料单价重算清单金额（改价后清单立即生效）。
func refreshListPrices(items []MaterialListItem, prices map[string]matPrice) float64 {
	var total float64
	for i := range items {
		if p, ok := prices[items[i].Name]; ok {
			items[i].Price = p.unitPrice(items[i].Unit)
		}
		items[i].Amount = round2(items[i].Qty * items[i].Price)
		total += items[i].Amount
	}
	return round2(total)
}

func (s *Server) listMaterialLists(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT m.id, m.quotation_id, m.project_id, m.title, m.project_name, m.client, m.total, m.created_at,
		(SELECT COUNT(*) FROM material_list_items i WHERE i.list_id = m.id)
		FROM material_lists m ORDER BY m.id DESC LIMIT 200`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]MaterialList, 0)
	for rows.Next() {
		var x MaterialList
		if err := rows.Scan(&x.ID, &x.QuotationID, &x.ProjectID, &x.Title, &x.ProjectName, &x.Client, &x.Total, &x.CreatedAt, &x.ItemCount); err != nil {
			fail(w, 500, err.Error())
			return
		}
		x.Items = []MaterialListItem{}
		out = append(out, x)
	}
	// 金额与数量按当前规则/单价重算（与详情保持一致）
	for idx := range out {
		if full, err := s.findMaterialList(out[idx].ID); err == nil {
			out[idx].Total = full.Total
			out[idx].ItemCount = len(full.Items)
		}
	}
	writeJSON(w, 200, out)
}

func (s *Server) findMaterialList(id int64) (MaterialList, error) {
	var x MaterialList
	err := s.db.QueryRow(`SELECT id, quotation_id, project_id, title, project_name, client, total, created_at
		FROM material_lists WHERE id = ?`, id).
		Scan(&x.ID, &x.QuotationID, &x.ProjectID, &x.Title, &x.ProjectName, &x.Client, &x.Total, &x.CreatedAt)
	if err != nil {
		return x, err
	}
	rows, err := s.db.Query(`SELECT name, unit, qty, price, amount FROM material_list_items
		WHERE list_id = ? ORDER BY sort_order, id`, id)
	if err != nil {
		return x, err
	}
	defer rows.Close()
	x.Items = make([]MaterialListItem, 0)
	for rows.Next() {
		var it MaterialListItem
		if err := rows.Scan(&it.Name, &it.Unit, &it.Qty, &it.Price, &it.Amount); err != nil {
			return x, err
		}
		x.Items = append(x.Items, it)
	}
	// 数量也按当前规则/材料规格重算（改片面积、改规则后不用重新生成）
	if x.QuotationID > 0 {
		if q, err := s.findQuotation(x.QuotationID); err == nil {
			if mats := s.computeQuotationMaterials(q); len(mats) > 0 {
				items := make([]MaterialListItem, 0, len(mats))
				for _, m := range mats {
					items = append(items, MaterialListItem{
						Name:   str(m["name"]),
						Unit:   str(m["unit"]),
						Qty:    toFloat(m["qty"]),
						Price:  toFloat(m["price"]),
						Amount: toFloat(m["amount"]),
					})
				}
				x.Items = items
			}
		}
	}
	x.Total = refreshListPrices(x.Items, s.materialPriceMap())
	return x, nil
}

// recalcListTotal 用当前价格重算某清单合计。
func (s *Server) recalcListTotal(listID int64, prices map[string]matPrice) float64 {
	rows, err := s.db.Query(`SELECT name, unit, qty, price, amount FROM material_list_items WHERE list_id = ?`, listID)
	if err != nil {
		return 0
	}
	defer rows.Close()
	items := make([]MaterialListItem, 0)
	for rows.Next() {
		var it MaterialListItem
		if err := rows.Scan(&it.Name, &it.Unit, &it.Qty, &it.Price, &it.Amount); err != nil {
			return 0
		}
		items = append(items, it)
	}
	return refreshListPrices(items, prices)
}

func (s *Server) getMaterialList(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	x, err := s.findMaterialList(id)
	if err == sql.ErrNoRows {
		fail(w, 404, "材料清单不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}

func (s *Server) deleteMaterialList(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	if _, err := s.db.Exec(`DELETE FROM material_list_items WHERE list_id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	res, err := s.db.Exec(`DELETE FROM material_lists WHERE id = ?`, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "材料清单不存在")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// saveMaterialList 接单时把算好的材料清单落库（同一报价单重复保存则跳过）。
func (s *Server) saveMaterialList(q Quotation, projectID int64, projectName string, mats []map[string]any) error {
	if len(mats) == 0 {
		return nil
	}
	var exists int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM material_lists WHERE quotation_id = ?`, q.ID).Scan(&exists)
	if exists > 0 {
		return nil
	}
	title := q.ProjectName
	if title == "" {
		title = q.QuoteNo
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var total float64
	for _, m := range mats {
		total += toFloat(m["amount"])
	}
	var id int64
	if err := tx.QueryRow(`INSERT INTO material_lists
		(quotation_id, project_id, title, project_name, client, total, created_at)
		VALUES (?,?,?,?,?,?,?) RETURNING id`,
		q.ID, projectID, title, projectName, q.Client, round2(total), now()).Scan(&id); err != nil {
		return err
	}
	for i, m := range mats {
		if _, err := tx.Exec(`INSERT INTO material_list_items (list_id, name, unit, qty, price, amount, sort_order)
			VALUES (?,?,?,?,?,?,?)`,
			id, str(m["name"]), str(m["unit"]), toFloat(m["qty"]), toFloat(m["price"]), toFloat(m["amount"]), i); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	}
	return 0
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// upsertMaterialList 重新生成某报价单的材料清单（覆盖旧的）。
func (s *Server) upsertMaterialList(q Quotation, projectID int64, projectName string, mats []map[string]any) error {
	if _, err := s.db.Exec(`DELETE FROM material_list_items WHERE list_id IN
		(SELECT id FROM material_lists WHERE quotation_id = ?)`, q.ID); err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM material_lists WHERE quotation_id = ?`, q.ID); err != nil {
		return err
	}
	if len(mats) == 0 {
		return nil
	}
	title := q.ProjectName
	if title == "" {
		title = q.QuoteNo
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var total float64
	for _, m := range mats {
		total += toFloat(m["amount"])
	}
	var id int64
	if err := tx.QueryRow(`INSERT INTO material_lists
		(quotation_id, project_id, title, project_name, client, total, created_at)
		VALUES (?,?,?,?,?,?,?) RETURNING id`,
		q.ID, projectID, title, projectName, q.Client, round2(total), now()).Scan(&id); err != nil {
		return err
	}
	for i, m := range mats {
		if _, err := tx.Exec(`INSERT INTO material_list_items (list_id, name, unit, qty, price, amount, sort_order)
			VALUES (?,?,?,?,?,?,?)`,
			id, str(m["name"]), str(m["unit"]), toFloat(m["qty"]), toFloat(m["price"]), toFloat(m["amount"]), i); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// autoMaterialList 开关打开时，保存报价单即生成材料清单。
func (s *Server) autoMaterialList(q Quotation) {
	if !s.settingOn("quotation_auto_materials") {
		return
	}
	mats := s.computeQuotationMaterials(q)
	if len(mats) == 0 {
		return
	}
	_ = s.upsertMaterialList(q, q.ProjectID, q.ProjectName, mats)
}
