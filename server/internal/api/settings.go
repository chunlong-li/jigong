package api

import "net/http"

// getSettings 返回全部键值设置。
func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT k, v FROM app_settings`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out[k] = v
	}
	writeJSON(w, 200, out)
}

// putSettings 批量写入设置（只覆盖传入的键）。
func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var in map[string]string
	if err := decode(r, &in); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	for k, v := range in {
		if _, err := tx.Exec(`INSERT INTO app_settings (k, v) VALUES (?,?)
			ON CONFLICT(k) DO UPDATE SET v = excluded.v`, k, v); err != nil {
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

// settingOn 读取布尔型设置。
func (s *Server) settingOn(k string) bool {
	var v string
	if err := s.db.QueryRow(`SELECT v FROM app_settings WHERE k = ?`, k).Scan(&v); err != nil {
		return false
	}
	return v == "1" || v == "true"
}
