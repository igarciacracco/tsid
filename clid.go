package clid

import (
	"database/sql/driver"
	"errors"
	"time"
)

var now = time.Now()
var count = 0

type CLID struct {
	Timestamp time.Time
	NodeID    string
	Counter   string

	timeEpoch    int64
	nodeBytes    [3]byte
	counterBytes [3]byte
}

// Scan This allows you to do `db.QueryRow(...).Scan(&user.ID)` directly.
func (c *CLID) Scan(src interface{}) error {
	return nil
}

// Value This allows you to use a CLID object as a parameter in a SQL query.
func (c CLID) Value() (driver.Value, error) {
	return c.Timestamp, nil
}

func (c CLID) String() string {
	return ""
}

func (c CLID) Long() uint64 {
	return 0
}

func ParseString(s string) (CLID, error) {
	return CLID{}, errors.New("Not a CLID")
}

func ParseLong(int64) (CLID, error) {
	return CLID{}, errors.New("Not a CLID")
}
