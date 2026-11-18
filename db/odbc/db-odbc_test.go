package odbc

import (
	"strings"
	"testing"
)

func TestBuildDSNMasksPassword(t *testing.T) {
	dsn, logged := buildDSN(OdbcConfig{Driver: "IBM i Access ODBC Driver", System: "host", Uid: "user", Pwd: "s3cret"})
	if dsn != "DRIVER={IBM i Access ODBC Driver};SYSTEM=host;UID=user;PWD=s3cret" {
		t.Errorf("dsn = %q", dsn)
	}
	if strings.Contains(logged, "s3cret") || !strings.HasSuffix(logged, "PWD=****") {
		t.Errorf("logged = %q", logged)
	}

	dsn, logged = buildDSN(OdbcConfig{DSN: "DB2ODBC", Pwd: "s3cret"})
	if dsn != "DSN=DB2ODBC" || logged != dsn {
		t.Errorf("named DSN: dsn = %q, logged = %q", dsn, logged)
	}
}
