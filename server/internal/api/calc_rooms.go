package api

import (
	"net/http"
)

type CalcRoom struct {
	ID        int64   `json:"id"`
	Kind      string  `json:"kind"`
	Room      string  `json:"room"`
	Params    string  `json:"params"`
	Qty       float64 `json:"qty"`
	Unit      string  `json:"unit"`
	CreatedAt string  `json:"created_at"`
}

func (s *Server) listCalcRooms(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(`SELECT id, kind, room, params, qty, unit, created_at FROM calc_rooms ORDER BY id DESC LIMIT 500`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := make([]CalcRoom, 0)
	for rows.Next() {
		var x CalcRoom
		if err := rows.Scan(&x.ID, &x.Kind, &x.Room, &x.Params, &x.Qty, &x.Unit, &x.CreatedAt); err != nil {
			fail(w, 500, err.Error())
			return
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func (s *Server) createCalcRoom(w http.ResponseWriter, r *http.Request) {
	var x CalcRoom
	if err := decode(r, &x); err != nil {
		fail(w, 400, "请求格式错误")
		return
	}
	if x.Kind == "" {
		fail(w, 400, "请选择算料类型")
		return
	}
	if err := s.db.QueryRow(`INSERT INTO calc_rooms (kind, room, params, qty, unit, created_at)
		VALUES (?,?,?,?,?,?) RETURNING id`,
		x.Kind, x.Room, x.Params, round2(x.Qty), x.Unit, now()).Scan(&x.ID); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, x)
}

func (s *Server) deleteCalcRoom(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, 400, "无效 ID")
		return
	}
	if _, err := s.db.Exec(`DELETE FROM calc_rooms WHERE id = ?`, id); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
