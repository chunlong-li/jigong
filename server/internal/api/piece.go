package api

import (
	"database/sql"
	"strings"
)

// defaultPiece 按材料名给出每件规格：龙骨类按根长（米），板材按面积（㎡/张）。
func defaultPiece(name string) (length, area float64) {
	n := strings.ReplaceAll(name, " ", "")
	switch {
	case strings.Contains(n, "螺丝"), strings.Contains(n, "钉"), strings.Contains(n, "胶"),
		strings.Contains(n, "卡子"), strings.Contains(n, "螺丝钉"):
		return 0, 0
	case strings.Contains(n, "封边条"):
		return 0, 0
	case strings.Contains(n, "木龙骨"):
		return 4, 0
	case strings.Contains(n, "龙骨"): // 轻钢龙骨/主龙骨/副龙骨/边龙骨/三角龙骨/穿心龙骨…
		return 3, 0
	case strings.Contains(n, "角条"), strings.Contains(n, "边角"), strings.Contains(n, "收边"),
		strings.Contains(n, "线条"), strings.Contains(n, "踢脚"):
		return 3, 0
	case strings.Contains(n, "封边条"):
		return 0, 0
	case strings.Contains(n, "板"): // 石膏板/9厘板/背板/生态板…
		return 0, 1.22 * 2.44
	}
	return 0, 0
}

// fillPieceSpecs 给没有规格的材料补默认值（只在为 0 时写，不覆盖用户改过的）。
func fillPieceSpecs(db *sql.DB) error {
	rows, err := db.Query(`SELECT id, name, piece_len, piece_area FROM price_items WHERE kind = 'material'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type row struct {
		id    int64
		name  string
		l, ar float64
	}
	all := make([]row, 0)
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.name, &r.l, &r.ar); err != nil {
			return err
		}
		all = append(all, r)
	}
	for _, r := range all {
		n := strings.ReplaceAll(r.name, " ", "")
		if strings.Contains(n, "螺丝") || strings.Contains(n, "钉") || strings.Contains(n, "胶") || strings.Contains(n, "封边条") {
			// 小件不按件/张换算，清掉误填的规格
			_, _ = db.Exec(`UPDATE price_items SET piece_len = 0, piece_area = 0 WHERE id = ?`, r.id)
			continue
		}
		dl, da := defaultPiece(r.name)
		if r.l == 0 && dl > 0 {
			_, _ = db.Exec(`UPDATE price_items SET piece_len = ? WHERE id = ?`, dl, r.id)
		}
		if r.ar == 0 && da > 0 {
			_, _ = db.Exec(`UPDATE price_items SET piece_area = ? WHERE id = ?`, da, r.id)
		}
	}
	return nil
}

// SeedPieceSpecs 启动时补规格。
func SeedPieceSpecs(db *sql.DB) error { return fillPieceSpecs(db) }


// materialPieceLen 材料每件长度（米）。
func (s *Server) materialPieceLen(name string) float64 {
	var v float64
	_ = s.db.QueryRow(`SELECT piece_len FROM price_items WHERE kind = 'material' AND name = ? ORDER BY id LIMIT 1`, name).Scan(&v)
	return v
}

// materialPieceArea 材料每片面积（㎡）。
func (s *Server) materialPieceArea(name string) float64 {
	var v float64
	_ = s.db.QueryRow(`SELECT piece_area FROM price_items WHERE kind = 'material' AND name = ? ORDER BY id LIMIT 1`, name).Scan(&v)
	return v
}
