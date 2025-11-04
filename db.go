package chromiumcookiedbgo

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// ChromiumCookiesDB is a connection to a Chromium cookies database for a given profile.
type ChromiumCookiesDB struct {
	profile string
	conn    *sql.DB
}

// currentTimestamp returns the number of microseconds since Jan 01 1601.
func currentTimestamp() int64 {
	t := time.Now()
	return (t.UnixMicro() + 11_644_473_600_000_000)
}

// connectToDB connects to the chromium sqlite cookie DB for the given profile.
func ConnectToDB(profile string) (*ChromiumCookiesDB, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting user home directory: %w", err)
	}
	dbPath := filepath.Join(homeDir, ".config", "chromium", profile, "Cookies")
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening cookies sqlite db at %q: %w", dbPath, err)
	}
	return &ChromiumCookiesDB{profile: profile, conn: conn}, nil
}

func (db *ChromiumCookiesDB) Close() error {
	return db.conn.Close()
}

// deleteCookie deletes the chromium with the given
func (db *ChromiumCookiesDB) DeleteCookie(hostName, cookieName string) error {
	sqlScript := fmt.Sprintf("DELETE FROM cookies WHERE host_key='%s' AND name='%s'", hostName, cookieName)
	if _, err := db.conn.Exec(sqlScript); err != nil {
		return fmt.Errorf("deleting cookie with host %q and name %q: %w", hostName, cookieName, err)
	}
	return nil
}

func (db *ChromiumCookiesDB) AddCookie(hostName, cookieName, cookieValue string, ttlDays int64) error {
	timestamp := currentTimestamp()
	expiryTimestamp := timestamp + 1_000_000*60*60*24*ttlDays

	encValue, err := chromiumEncryptValue(hostName, cookieValue)
	if err != nil {
		return fmt.Errorf("encrypting cookie value %q with host %q: %w", cookieValue, hostName, err)
	}

	sqlScript := fmt.Sprintf("INSERT INTO cookies (creation_utc,host_key,top_frame_site_key,name,value,encrypted_value,path,expires_utc,is_secure,is_httponly,last_access_utc,has_expires,is_persistent,priority,samesite,source_scheme,source_port,last_update_utc,source_type,has_cross_site_ancestor) VALUES (%d,'%s','','%s','',?,'/',%d,1,0,%d,1,1,1,1,2,443,%d,2,1)", timestamp, hostName, cookieName, expiryTimestamp, timestamp, timestamp)
	if _, err := db.conn.Exec(sqlScript, encValue); err != nil {
		return fmt.Errorf("adding cookie {%q:%q} with host %q: %w", cookieName, cookieValue, hostName, err)
	}
	return nil
}
