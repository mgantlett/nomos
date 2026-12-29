package xraycwe

import "testing"

func TestDetectHighConfidenceCWESinks_GoPrecisionAndPlandilloNegatives(t *testing.T) {
	safeGo := `package svc
import (
	"database/sql"
	"net/http"
)
const statusCols = "id,name"
func handler(r *http.Request, tx *sql.Tx, projectID int64, q string, args ...any) error {
	_ = r.URL.Query()
	_, err := tx.Query("SELECT "+statusCols+" FROM statuses WHERE project_id = ?", projectID)
	if err != nil {
		return err
	}
	_, err = tx.Query(q, args...)
	return err
}
`
	if got := DetectHighConfidenceCWESinks("internal/store/config.go", []byte(safeGo)); len(got) != 0 {
		t.Fatalf("expected 0 false positives on safe Go SQL and r.URL.Query(), got %+v", got)
	}

	vulnSQL := `package svc
import (
	"database/sql"
	"fmt"
)
func bad1(db *sql.DB, name string) {
	_, _ = db.Query(fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", name))
}
func bad2(db *sql.DB, name string) {
	_, _ = db.Query("SELECT * FROM users WHERE name = '" + name + "'")
}
`
	gotSQL := DetectHighConfidenceCWESinks("internal/store/bad.go", []byte(vulnSQL))
	if len(gotSQL) != 1 || gotSQL[0].Code != "CWE-89" || gotSQL[0].Line != 7 {
		t.Fatalf("expected exact CWE-89 hit at line 7, got %+v", gotSQL)
	}

	vulnTLS := `package db
import "crypto/tls"
func Dial() *tls.Config {
	return &tls.Config{InsecureSkipVerify: true}
}
`
	gotTLS := DetectHighConfidenceCWESinks("internal/db/tls.go", []byte(vulnTLS))
	if len(gotTLS) != 1 || gotTLS[0].Code != "CWE-295" || gotTLS[0].Line != 4 {
		t.Fatalf("expected exact CWE-295 hit at line 4, got %+v", gotTLS)
	}

	namedSafe := `package store
import "database/sql"
func getSetting(tx *sql.Tx, col string) (string, error) {
	var v string
	err := tx.QueryRow("SELECT " + col + " FROM workspaces WHERE id=:workspace").Scan(&v)
	return v, err
}
`
	if got := DetectHighConfidenceCWESinks("internal/store/config.go", []byte(namedSafe)); len(got) != 0 {
		t.Fatalf("expected 0 hits on named-param column projection, got %+v", got)
	}

	namedVuln := `package store
import "database/sql"
func badSetting(tx *sql.Tx, name string) (string, error) {
	var v string
	err := tx.QueryRow("SELECT * FROM workspaces WHERE id=:workspace AND name = '" + name + "'").Scan(&v)
	return v, err
}
`
	if got := DetectHighConfidenceCWESinks("internal/store/bad_named.go", []byte(namedVuln)); len(got) != 1 || got[0].Code != "CWE-89" || got[0].Line != 5 {
		t.Fatalf("expected CWE-89 on quoted concat with named param at line 5, got %+v", got)
	}
}

func TestDetectHighConfidenceCWESinks_Polyglot(t *testing.T) {
	pySQL := "def get_u(cur, uid):\n    return cur.execute(f\"SELECT * FROM users WHERE id = '{uid}'\")\n"
	if got := DetectHighConfidenceCWESinks("app/users.py", []byte(pySQL)); len(got) != 1 || got[0].Code != "CWE-89" || got[0].Line != 2 {
		t.Fatalf("expected Python CWE-89 at line 2, got %+v", got)
	}

	pyShell := "import subprocess\ndef ok():\n    return subprocess.run(\"git status\", shell=True)\ndef bad(cmd):\n    return subprocess.run(cmd, shell=True)\n"
	if got := DetectHighConfidenceCWESinks("app/run.py", []byte(pyShell)); len(got) != 1 || got[0].Code != "CWE-78" || got[0].Line != 5 {
		t.Fatalf("expected Python CWE-78 at line 5 only, got %+v", got)
	}

	tsSafe := "import * as cp from 'node:child_process';\nexport const q = (db: any, t: string) => db.exec(`DELETE FROM ${t}`);\nexport const e = cp.execFile;\n"
	if got := DetectHighConfidenceCWESinks("scripts/seed.ts", []byte(tsSafe)); len(got) != 0 {
		t.Fatalf("expected 0 hits on DatabaseSync.exec, got %+v", got)
	}

	tsSQL := "export const run = (db: any, id: string) => db.query(`SELECT * FROM users WHERE id = ${id}`);\n"
	if got := DetectHighConfidenceCWESinks("src/repo.ts", []byte(tsSQL)); len(got) != 1 || got[0].Code != "CWE-89" || got[0].Line != 1 {
		t.Fatalf("expected TS CWE-89 at line 1, got %+v", got)
	}

	phpShell := "<?php\nshell_exec('ls ' . $dir);\n"
	if got := DetectHighConfidenceCWESinks("src/vuln.php", []byte(phpShell)); len(got) != 1 || got[0].Code != "CWE-78" || got[0].Line != 2 {
		t.Fatalf("expected PHP CWE-78 at line 2, got %+v", got)
	}
}
