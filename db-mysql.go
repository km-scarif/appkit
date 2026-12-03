package appkit

import (
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

type MySQLConfig struct {
	DSN    string
	Server string
	Port   int
	User   string
	Pwd    string
	DB     string

	// Pool sizes; 0 keeps the defaults (25 open, 10 idle). Services set them
	// from MYSQL_MAX_OPEN_CONNS / MYSQL_MAX_IDLE_CONNS.
	MaxOpenConns int
	MaxIdleConns int
}

// Initializes a MySQL database connection
func ConnectToMySQL(cfg MySQLConfig, logger Logger) (*sqlx.DB, error) {
	logger.Debug("Connecting to MySQL Server...")

	// return var...
	var db *sqlx.DB

	// if the dsn isn't configured, or the server var isn't set, return an error...
	if cfg.DSN != "" || cfg.Server != "" {

		// use the DSN if set in the env, otherwise build the dsn string...
		var dsn string
		if cfg.DSN != "" {
			dsn = cfg.DSN
		} else {
			// format...
			// user:pwd@tcp(server:port)/db?parseTime=true&interpolateParams=true&loc=UTC&time_zone=%27%2B00%3A00%27
			// interpolateParams sends a query with args as one round trip instead of
			// prepare + execute + close (three); the driver escapes the values.
			dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&interpolateParams=true&loc=UTC&time_zone=%%27%%2B00%%3A00%%27",
				cfg.User, cfg.Pwd, cfg.Server, cfg.Port, cfg.DB)
		}

		logger.Debug(redactDSN(dsn))
		// Open database connection
		var err error
		db, err = sqlx.Open("mysql", dsn)
		// MysqlDB, err = sql.Open("mysql", cfg.FormatDSN())
		if err != nil {
			return db, fmt.Errorf("failed to open MySQL DB on [%s]: %w", cfg.Server, err)
		}

		// Configure connection pool settings
		// Maximum number of open connections to the database
		db.SetMaxOpenConns(orDefault(cfg.MaxOpenConns, 25))

		// Maximum number of idle connections in the pool
		db.SetMaxIdleConns(orDefault(cfg.MaxIdleConns, 10))

		// Maximum lifetime of a connection (helps with load balancers and connection recycling)
		db.SetConnMaxLifetime(5 * time.Minute)

		// Maximum idle time for a connection
		db.SetConnMaxIdleTime(1 * time.Minute)

		// Verify the connection is working
		if err = db.Ping(); err != nil {
			return db, fmt.Errorf("failed to ping [%s]: %w", cfg.Server, err)
		}

		logger.Infof("Connected to MySQL server [%s] successfully...", cfg.Server)

	} else {
		return db, ErrConnectionInfoIncomplete
	}

	return db, nil

}

// orDefault returns n, or def when n is not set (0 or less).
func orDefault(n, def int) int {
	if n > 0 {
		return n
	}
	return def
}

// redactDSN masks the password so the DSN is safe to log. An unparseable DSN
// is not logged at all, since there is no telling where the password sits.
func redactDSN(dsn string) string {
	c, err := mysql.ParseDSN(dsn)
	if err != nil {
		return "(unparseable DSN)"
	}
	if c.Passwd != "" {
		c.Passwd = "****"
	}
	return c.FormatDSN()
}
