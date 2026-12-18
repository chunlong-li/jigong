package api

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// CalcTemplate 消耗量模板：内置「参考值」或用户自定义/导入，按每 1 单位工程量给出材料用量。
type CalcTemplate struct {
	ID        int64            `json:"id"`
	Name      string           `json:"name"`
	Kind      string           `json:"kind"` // builtin | user
	Unit      string           `json:"unit"` // ㎡ / m / 项
	Note      string           `json:"note"`
	Items     []CalcTemplateIt `json:"items"`
	CreatedAt string           `json:"created_at"`
}

type CalcTemplateIt struct {
	Name string  `json:"name"`
	Unit string  `json:"unit"`
	Per  float64 `json:"per"` // 每 1 单位工程量的用量
	Memo string  `json:"memo"`
}

// 内置参考模板（现场经验值，不是官方定额）
var builtinTemplates = []CalcTemplate{
	{
		Name: "轻钢龙骨石膏板吊顶（单层）", Kind: "builtin", Unit: "㎡",
		Note: "现场经验参考值，非官方定额，可按实际调整",
		Items: []CalcTemplateIt{
			{Name: "主龙骨", Unit: "m", Per: 0.92},
			{Name: "副龙骨", Unit: "m", Per: 1.6},
			{Name: "吊杆", Unit: "根", Per: 0.2},
			{Name: "纸面石膏板", Unit: "㎡", Per: 1.05},
			{Name: "自攻钉", Unit: "颗", Per: 3.5},
		},
	},
	{
		Name: "轻钢龙骨石膏板吊顶（双层）", Kind: "builtin", Unit: "㎡",
		Note: "现场经验参考值，非官方定额，可按实际调整",
		Items: []CalcTemplateIt{
			{Name: "主龙骨", Unit: "m", Per: 0.92},
			{Name: "副龙骨", Unit: "m", Per: 1.6},
			{Name: "吊杆", Unit: "根", Per: 0.2},
			{Name: "纸面石膏板", Unit: "㎡", Per: 2.1},
			{Name: "自攻钉", Unit: "颗", Per: 7},
		},
	},
	{
		Name: "轻钢龙骨隔墙（双面单层石膏板）", Kind: "builtin", Unit: "㎡",
		Note: "现场经验参考值，非官方定额，可按实际调整",
		Items: []CalcTemplateIt{
			{Name: "竖龙骨", Unit: "m", Per: 1.8},
			{Name: "天地龙骨", Unit: "m", Per: 0.7},
			{Name: "贯通龙骨", Unit: "m", Per: 0.35},
			{Name: "纸面石膏板", Unit: "㎡", Per: 2.1},
			{Name: "自攻钉", Unit: "颗", Per: 6},
		},
	},
	{
		Name: "铝扣板吊顶（300×600）", Kind: "builtin", Unit: "㎡",
		Note: "现场经验参考值，非官方定额，可按实际调整",
		Items: []CalcTemplateIt{
			{Name: "铝扣板", Unit: "㎡", Per: 1.05},
			{Name: "三角龙骨", Unit: "m", Per: 0.6},
			{Name: "主龙骨", Unit: "m", Per: 0.4},
			{Name: "吊杆", Unit: "根", Per: 0.25},
			{Name: "收边条", Unit: "m", Per: 0.35},
		},
	},
	{
		Name: "墙面乳胶漆（两遍）", Kind: "builtin", Unit: "㎡",
		Note: "现场经验参考值，非官方定额，可按实际调整",
		Items: []CalcTemplateIt{
			{Name: "腻子粉", Unit: "kg", Per: 2.2},
			{Name: "底漆", Unit: "kg", Per: 0.12},
			{Name: "面漆", Unit: "kg", Per: 0.25},
			{Name: "砂纸", Unit: "张", Per: 0.5},
		},
	},
	{
		Name: "地面瓷砖铺贴", Kind: "builtin", Unit: "㎡",
		Note: "现场经验参考值，非官方定额，可按实际调整",
		Items: []CalcTemplateIt{
			{Name: "瓷砖", Unit: "㎡", Per: 1.05},
			{Name: "瓷砖胶", Unit: "kg", Per: 5},
			{Name: "勾缝剂", Unit: "kg", Per: 0.35},
			{Name: "十字卡", Unit: "个", Per: 4},
		},
	},
}

// seedBuiltinTemplates 首次启动写入内置参考模板（已存在则跳过）
func (s *Server) seedBuiltinTemplates() {
	for _, t := range builtinTemplates {
		var n int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM calc_templates WHERE kind='builtin' AND name = ?`, t.Name).Scan(&n)
		if n > 0 {
			continue
		}
		buf, _ := json.Marshal(t.Items)
		_, _ = s.db.Exec(`INSERT INTO calc_templates (name, kind, unit, note, items, created_at) VALUES (?,?,?,?,?,?)`,
			t.Name, "builtin", t.Unit, t.Note, string(buf), now())
	}
}

func (s *Server) listCalcTemplates(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT id, name, kind, unit, note, items, created_at FROM calc_templates ORDER BY CASE kind WHEN 'builtin' THEN 0 ELSE 1 END, id`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]CalcTemplate, 0)
	for rows.Next() {
		var x CalcTemplate
		var items string
		if err := rows.Scan(&x.ID, &x.Name, &x.Kind, &x.Unit, &x.Note, &items, &x.CreatedAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		_ = json.Unmarshal([]byte(items), &x.Items)
		if x.Items == nil {
			x.Items = []CalcTemplateIt{}
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func (s *Server) createCalcTemplate(w http.ResponseWriter, r *http.Request) {
	var x CalcTemplate
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if err := s.saveCalcTemplate(w, x, "user"); err != nil {
		fail(w, 500, err.Error())
	}
}

func (s *Server) saveCalcTemplate(w http.ResponseWriter, x CalcTemplate, kind string) error {
	name := strings.TrimSpace(x.Name)
	if name == "" {
		name = "未命名模板"
	}
	if x.Unit == "" {
		x.Unit = "㎡"
	}
	if x.Items == nil {
		x.Items = []CalcTemplateIt{}
	}
	buf, _ := json.Marshal(x.Items)
	var id int64
	err := s.db.QueryRow(`INSERT INTO calc_templates (name, kind, unit, note, items, created_at)
		VALUES (?,?,?,?,?,?) RETURNING id`, name, kind, x.Unit, x.Note, string(buf), now()).Scan(&id)
	if err != nil {
		return err
	}
	x.ID, x.Kind, x.Name, x.CreatedAt = id, kind, name, now()
	writeJSON(w, 200, x)
	return nil
}

func (s *Server) deleteCalcTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var kind string
	if err := s.db.QueryRow(`SELECT kind FROM calc_templates WHERE id = ?`, id).Scan(&kind); err != nil {
		if isNoRows(err) {
			fail(w, 404, "模板不存在")
			return
		}
		fail(w, 500, err.Error())
		return
	}
	if kind == "builtin" {
		fail(w, 400, "内置模板不能删除")
		return
	}
	if _, err := s.db.Exec(`DELETE FROM calc_templates WHERE id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// importCalcTemplate 导入自定义消耗量表（CSV 或 XLSX）
// 表头：项目/材料名称 | 单位 | 用量；base = 这张表的用量对应多少工程量
func (s *Server) importCalcTemplate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		fail(w, 400, "上传失败")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		fail(w, 400, "没有选择文件")
		return
	}
	defer file.Close()
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		name = strings.TrimSuffix(hdr.Filename, ".csv")
	}
	unit := strings.TrimSpace(r.FormValue("unit"))
	if unit == "" {
		unit = "㎡"
	}
	base, _ := strconv.ParseFloat(r.FormValue("base"), 64)
	if base <= 0 {
		base = 1
	}
	data, err := io.ReadAll(file)
	if err != nil {
		fail(w, 400, "读取失败")
		return
	}
	var table [][]string
	lower := strings.ToLower(hdr.Filename)
	switch {
	case strings.HasSuffix(lower, ".xlsx") || strings.HasSuffix(lower, ".xls"):
		table, err = readXLSXRows(data)
	default:
		table, err = readCSVRows(data)
	}
	if err != nil {
		fail(w, 400, "文件解析失败："+err.Error())
		return
	}
	items := parseTemplateItems(table, base)
	if len(items) == 0 {
		fail(w, 400, "没读到数据行（需要：名称、单位、用量 三列）")
		return
	}
	s.saveCalcTemplate(w, CalcTemplate{
		Name:  name,
		Unit:  unit,
		Note:  "用户导入（用量已按工程量折算为每 1 " + unit + "）",
		Items: items,
	}, "user")
}

func readCSVRows(data []byte) ([][]string, error) {
	text := string(data)
	text = strings.TrimPrefix(text, "\uFEFF")
	rd := csv.NewReader(strings.NewReader(text))
	rd.FieldsPerRecord = -1
	rd.LazyQuotes = true
	rows, err := rd.ReadAll()
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func readXLSXRows(data []byte) ([][]string, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, io.EOF
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// parseTemplateItems 从表格里取「名称 / 单位 / 用量」列，用量除以 base 得到每 1 单位用量
func parseTemplateItems(table [][]string, base float64) []CalcTemplateIt {
	if len(table) == 0 {
		return nil
	}
	nameCol, unitCol, qtyCol := -1, -1, -1
	startRow := 0
	// 找表头
	for i, row := range table {
		for j, cell := range row {
			c := strings.TrimSpace(cell)
			switch {
			case nameCol < 0 && (strings.Contains(c, "名称") || c == "项目" || strings.Contains(c, "材料")):
				nameCol = j
			case unitCol < 0 && (c == "单位" || strings.Contains(c, "单位")):
				unitCol = j
			case qtyCol < 0 && (strings.Contains(c, "用量") || strings.Contains(c, "含量") || strings.Contains(c, "数量")):
				qtyCol = j
			}
		}
		if nameCol >= 0 && (qtyCol >= 0) {
			startRow = i + 1
			break
		}
	}
	if nameCol < 0 {
		nameCol = 0
	}
	if unitCol < 0 && len(table[0]) > 1 {
		unitCol = 1
	}
	if qtyCol < 0 {
		qtyCol = 2
		if len(table[0]) <= qtyCol {
			qtyCol = len(table[0]) - 1
		}
	}
	out := make([]CalcTemplateIt, 0, len(table))
	seen := map[string]bool{}
	for i := startRow; i < len(table); i++ {
		row := table[i]
		if nameCol >= len(row) {
			continue
		}
		name := strings.TrimSpace(row[nameCol])
		if name == "" || strings.Contains(name, "合计") || strings.Contains(name, "小计") {
			continue
		}
		unit := ""
		if unitCol >= 0 && unitCol < len(row) {
			unit = strings.TrimSpace(row[unitCol])
		}
		qty := 0.0
		if qtyCol >= 0 && qtyCol < len(row) {
			if v, err := strconv.ParseFloat(strings.TrimSpace(strings.ReplaceAll(row[qtyCol], ",", "")), 64); err == nil {
				qty = v
			}
		}
		if qty <= 0 {
			continue
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, CalcTemplateIt{Name: name, Unit: unit, Per: round4(qty / base)})
	}
	return out
}

func round4(v float64) float64 {
	return float64(int64(v*10000+0.5)) / 10000
}
