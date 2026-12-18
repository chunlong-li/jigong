package api

import (
	"net/http"
	"strings"

	"github.com/xuri/excelize/v2"
)

// CalcBook 计算簿：自由表格算式（类似科瑞计算簿），部位分组、变量、单价。
type CalcBook struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	Remark    string        `json:"remark"`
	Vars      string        `json:"vars"`
	Rows      []CalcBookRow `json:"rows"`
	CreatedAt string        `json:"created_at"`
	UpdatedAt string        `json:"updated_at"`
}

type CalcBookRow struct {
	ID      int64   `json:"id"`
	Part    string  `json:"part"`
	Name    string  `json:"name"`
	Formula string  `json:"formula"`
	Unit    string  `json:"unit"`
	Qty     float64 `json:"qty"`
	Price   float64 `json:"price"`
	Memo    string  `json:"memo"`
}

func (s *Server) listCalcBooks(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT id, name, remark, vars, created_at, updated_at FROM calc_books ORDER BY updated_at DESC, id DESC LIMIT 200`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]CalcBook, 0)
	for rows.Next() {
		var x CalcBook
		if err := rows.Scan(&x.ID, &x.Name, &x.Remark, &x.Vars, &x.CreatedAt, &x.UpdatedAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func (s *Server) getCalcBook(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	x, err := s.findCalcBook(id)
	if isNoRows(err) {
		fail(w, 404, "计算簿不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}

func (s *Server) findCalcBook(id int64) (CalcBook, error) {
	var x CalcBook
	err := s.db.QueryRow(`SELECT id, name, remark, vars, created_at, updated_at FROM calc_books WHERE id = ?`, id).
		Scan(&x.ID, &x.Name, &x.Remark, &x.Vars, &x.CreatedAt, &x.UpdatedAt)
	if err != nil {
		return x, err
	}
	rows, err := s.db.Query(`SELECT id, part, name, formula, unit, qty, price, memo FROM calc_book_rows WHERE book_id = ? ORDER BY sort_order, id`, id)
	if err != nil {
		return x, err
	}
	defer rows.Close()
	x.Rows = make([]CalcBookRow, 0)
	for rows.Next() {
		var it CalcBookRow
		if err := rows.Scan(&it.ID, &it.Part, &it.Name, &it.Formula, &it.Unit, &it.Qty, &it.Price, &it.Memo); err != nil {
			return x, err
		}
		x.Rows = append(x.Rows, it)
	}
	return x, nil
}

func (s *Server) createCalcBook(w http.ResponseWriter, r *http.Request) {
	var x CalcBook
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	name := strings.TrimSpace(x.Name)
	if name == "" {
		name = "未命名计算簿"
	}
	t := now()
	if err := s.db.QueryRow(`INSERT INTO calc_books (name, remark, vars, created_at, updated_at)
		VALUES (?,?,?,?,?) RETURNING id`, name, x.Remark, x.Vars, t, t).Scan(&x.ID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	x.Name = name
	x.CreatedAt, x.UpdatedAt = t, t
	x.Rows = make([]CalcBookRow, 0)
	writeJSON(w, 200, x)
}

func (s *Server) updateCalcBook(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var x CalcBook
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	name := strings.TrimSpace(x.Name)
	if name == "" {
		name = "未命名计算簿"
	}
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE calc_books SET name=?, remark=?, vars=?, updated_at=? WHERE id=?`,
		name, x.Remark, x.Vars, now(), id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "计算簿不存在")
		return
	}
	if _, err := tx.Exec(`DELETE FROM calc_book_rows WHERE book_id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	for i, it := range x.Rows {
		if _, err := tx.Exec(`INSERT INTO calc_book_rows (book_id, part, name, formula, unit, qty, price, memo, sort_order)
			VALUES (?,?,?,?,?,?,?,?,?)`,
			id, it.Part, it.Name, it.Formula, it.Unit, it.Qty, it.Price, it.Memo, i); err != nil {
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

func (s *Server) deleteCalcBook(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM calc_book_rows WHERE book_id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if _, err := tx.Exec(`DELETE FROM calc_books WHERE id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) exportCalcBook(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	x, err := s.findCalcBook(id)
	if isNoRows(err) {
		fail(w, 404, "计算簿不存在")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	data, err := buildCalcBookXLSX(x)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeXLSX(w, x.Name+".xlsx", data)
}

func buildCalcBookXLSX(b CalcBook) ([]byte, error) {
	f := excelize.NewFile()
	sheet := "计算簿"
	_ = f.SetSheetName("Sheet1", sheet)
	row := 1
	_ = f.SetCellValue(sheet, cellName(1, row), b.Name)
	_ = f.MergeCell(sheet, cellName(1, row), cellName(8, row))
	styleTitle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 16}})
	_ = f.SetCellStyle(sheet, cellName(1, row), cellName(8, row), styleTitle)
	row += 2

	headers := []string{"部位", "项目", "计算式", "数量", "单位", "单价", "金额", "备注"}
	for i, h := range headers {
		_ = f.SetCellValue(sheet, cellName(i+1, row), h)
	}
	styleHead, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#EFF3F8"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "#cccccc", Style: 1}, {Type: "top", Color: "#cccccc", Style: 1}, {Type: "right", Color: "#cccccc", Style: 1}, {Type: "bottom", Color: "#cccccc", Style: 1}},
	})
	_ = f.SetCellStyle(sheet, cellName(1, row), cellName(8, row), styleHead)
	row++

	styleCell, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{{Type: "left", Color: "#dddddd", Style: 1}, {Type: "top", Color: "#dddddd", Style: 1}, {Type: "right", Color: "#dddddd", Style: 1}, {Type: "bottom", Color: "#dddddd", Style: 1}},
	})
	styleBold, _ := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true},
		Border: []excelize.Border{{Type: "left", Color: "#dddddd", Style: 1}, {Type: "top", Color: "#dddddd", Style: 1}, {Type: "right", Color: "#dddddd", Style: 1}, {Type: "bottom", Color: "#dddddd", Style: 1}},
	})

	// 按部位分组，顺序保持首次出现
	type grp struct {
		part string
		rows []CalcBookRow
	}
	var groups []grp
	for _, it := range b.Rows {
		if (strings.TrimSpace(it.Part) == "" && strings.TrimSpace(it.Name) == "" && strings.TrimSpace(it.Formula) == "") && len(groups) == 0 {
			continue
		}
		found := false
		for i := range groups {
			if strings.TrimSpace(groups[i].part) == strings.TrimSpace(it.Part) {
				groups[i].rows = append(groups[i].rows, it)
				found = true
				break
			}
		}
		if !found {
			groups = append(groups, grp{part: strings.TrimSpace(it.Part), rows: []CalcBookRow{it}})
		}
	}
	grand := 0.0
	for _, g := range groups {
		sub := 0.0
		subTotal := 0.0
		for _, it := range g.rows {
			_ = f.SetCellValue(sheet, cellName(1, row), g.part)
			_ = f.SetCellValue(sheet, cellName(2, row), it.Name)
			_ = f.SetCellValue(sheet, cellName(3, row), it.Formula)
			_ = f.SetCellValue(sheet, cellName(4, row), it.Qty)
			_ = f.SetCellValue(sheet, cellName(5, row), it.Unit)
			_ = f.SetCellValue(sheet, cellName(6, row), it.Price)
			_ = f.SetCellValue(sheet, cellName(7, row), it.Qty*it.Price)
			_ = f.SetCellValue(sheet, cellName(8, row), it.Memo)
			_ = f.SetCellStyle(sheet, cellName(1, row), cellName(8, row), styleCell)
			sub += it.Qty
			subTotal += it.Qty * it.Price
			row++
		}
		if len(g.rows) > 1 {
			_ = f.SetCellValue(sheet, cellName(1, row), g.part+" 小计")
			_ = f.SetCellValue(sheet, cellName(4, row), sub)
			_ = f.SetCellValue(sheet, cellName(7, row), subTotal)
			_ = f.SetCellStyle(sheet, cellName(1, row), cellName(8, row), styleBold)
			row++
		}
		grand += subTotal
	}
	_ = f.SetCellValue(sheet, cellName(1, row), "合计")
	_ = f.SetCellValue(sheet, cellName(7, row), grand)
	_ = f.SetCellStyle(sheet, cellName(1, row), cellName(8, row), styleBold)
	row += 2
	if strings.TrimSpace(b.Remark) != "" {
		_ = f.SetCellValue(sheet, cellName(1, row), "备注："+b.Remark)
	}
	_ = f.SetColWidth(sheet, "A", "A", 14)
	_ = f.SetColWidth(sheet, "B", "B", 18)
	_ = f.SetColWidth(sheet, "C", "C", 22)
	_ = f.SetColWidth(sheet, "D", "D", 10)
	_ = f.SetColWidth(sheet, "E", "E", 8)
	_ = f.SetColWidth(sheet, "F", "F", 10)
	_ = f.SetColWidth(sheet, "G", "G", 12)
	_ = f.SetColWidth(sheet, "H", "H", 20)
	return xlsxBytes(f)
}
