package api

import "net/http"

type SizeRule struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Params    string `json:"params"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"created_at"`
}

func (s *Server) listSizeRules(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT id, name, kind, params, remark, created_at FROM size_rules ORDER BY id DESC LIMIT 200`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]SizeRule, 0)
	for rows.Next() {
		var x SizeRule
		if err := rows.Scan(&x.ID, &x.Name, &x.Kind, &x.Params, &x.Remark, &x.CreatedAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func (s *Server) createSizeRule(w http.ResponseWriter, r *http.Request) {
	var x SizeRule
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if x.Name == "" || x.Kind == "" {
		fail(w, 400, "请填写规则名称")
		return
	}
	if err := s.db.QueryRow(`INSERT INTO size_rules (name, kind, params, remark, created_at)
		VALUES (?,?,?,?,?) RETURNING id`, x.Name, x.Kind, x.Params, x.Remark, now()).Scan(&x.ID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}

func (s *Server) updateSizeRule(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	var x SizeRule
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if x.Name == "" {
		fail(w, 400, "请填写规则名称")
		return
	}
	res, err := s.db.Exec(`UPDATE size_rules SET name=?, kind=?, params=?, remark=? WHERE id=?`,
		x.Name, x.Kind, x.Params, x.Remark, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 404, "规则不存在")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) deleteSizeRule(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	if _, err := s.db.Exec(`DELETE FROM size_rules WHERE id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
