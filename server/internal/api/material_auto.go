package api

import "database/sql"

// ensureMaterialItem 算料规则里用到的材料，在「价格明细 → 材料」里不存在就自动建一条（单价 0，待补）。
func ensureMaterialItem(db *sql.DB, name, unit string) error {
	if name == "" {
		return nil
	}
	var cnt int
	if err := db.QueryRow(`SELECT COUNT(*) FROM price_items WHERE kind = 'material' AND name = ?`, name).Scan(&cnt); err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	pl, pa := defaultPiece(name)
	_, err := db.Exec(`INSERT INTO price_items (kind, category, name, spec, unit, price, client_price, price_only, client_price_only, piece_len, piece_area, remark, created_at)
		VALUES ('material', '算料', ?, '', ?, 0, 0, 0, 0, ?, ?, '算料规则自动建，待填价格', ?)`,
		name, unit, pl, pa, now())
	return err
}

// ensureCalcRuleMaterials 把一条规则用到的材料都补进价格明细。
func (s *Server) ensureCalcRuleMaterials(items []CalcRuleItem) {
	for _, it := range items {
		_ = ensureMaterialItem(s.db, it.MaterialName, it.Unit)
	}
}
