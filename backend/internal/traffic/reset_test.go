package traffic

import (
	"database/sql"
	"testing"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// rowCount 数一下两张表里还有多少行。
func rowCount(t *testing.T, dir string) int {
	t.Helper()
	var n int
	if err := store.WithDB(dir, func(db *sql.DB) error {
		var a, b int
		if err := db.QueryRow(`SELECT COUNT(*) FROM traffic_daily`).Scan(&a); err != nil {
			return err
		}
		if err := db.QueryRow(`SELECT COUNT(*) FROM main_traffic_cross`).Scan(&b); err != nil {
			return err
		}
		n = a + b
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return n
}

// hourRows 数某天的小时行,用来验证保留/清理。
func hourRows(t *testing.T, dir, day string) int {
	t.Helper()
	var n int
	if err := store.WithDB(dir, func(db *sql.DB) error {
		return db.QueryRow(`SELECT COUNT(*) FROM traffic_daily WHERE day LIKE ? AND instr(day,'@')>0`, day+"@%").Scan(&n)
	}); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestResetClearsEverythingAndKeepsRecording(t *testing.T) {
	s, _, dir := newStore(t, at("2026-10-28", 12, 0))
	seed(t, s)
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if rowCount(t, dir) == 0 || s.Usage().Rows == 0 {
		t.Fatal("前提:应已有数据")
	}

	if err := s.Reset(); err != nil {
		t.Fatal(err)
	}
	if n := rowCount(t, dir); n != 0 {
		t.Errorf("库里不该还有流量行,实际 %d", n)
	}
	if u := s.Usage(); u.Rows != 0 || u.Bytes != 0 {
		t.Errorf("用量应清零: %+v", u)
	}
	// 重置之后后台的落盘不能把旧数据写回去
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	if n := rowCount(t, dir); n != 0 {
		t.Errorf("Flush 之后仍不该有数据,实际 %d", n)
	}

	// 从空库接着记
	if err := s.Record(at("2026-10-29", 9, 0), Delta{Up: 7, Down: 9, Conns: 1, Items: []Item{item("2.2.2.2", "y", "new.com", 7, 9, 1, false)}}); err != nil {
		t.Fatal(err)
	}
	if u := s.Usage(); u.Days != 1 || u.OldestDay != "2026-10-29" || u.NewestDay != "2026-10-29" {
		t.Errorf("重置后应只看到新的一天: %+v", u)
	}
	day, err := s.DayView("2026-10-28", 10, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if day.Total.Up != 0 || len(day.Nodes) != 0 {
		t.Errorf("旧数据应查不到: %+v", day)
	}
}
