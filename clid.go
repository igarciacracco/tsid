package clid

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

var now = time.Now().UTC()
var nowUnix = now.UnixMilli()
var globalCount uint64 = 0

type CLIDMode int8

const (
	ModePerformance CLIDMode = iota
	ModeReadable
)

type Config struct {
	NodeID string
	Mode   CLIDMode
}

var cfg Config = Config{
	NodeID: "A",
	Mode:   ModePerformance,
}

type CLID struct {
	Timestamp time.Time
	NodeID    string
	Code      uint16

	timeUnix  int64
	nodeByte  byte
	CodeBytes uint64

	string string
	long   uint64
}

// Main functions
func New() CLID {

	var count uint64

	if nowUnix == time.Now().UTC().UnixMilli() {
		count = atomic.AddUint64(&globalCount, 1) - 1
	} else {
		now = time.Now().UTC()
		nowUnix = now.UnixMilli()
		atomic.StoreUint64(&globalCount, 0)
		count = atomic.LoadUint64(&globalCount)
	}

	nodeBytes := []byte(cfg.NodeID)
	nodeByte := nodeBytes[0]
	formattedTime := now.Format("2006-01-02T15:04:05.000")

	stringFormat := fmt.Sprintf("%s-%s-%05d", formattedTime, cfg.NodeID, count)
	longFormat := uint64(nowUnix<<22) | uint64(nodeByte)<<14 | count

	return CLID{
		Timestamp: now,
		NodeID:    cfg.NodeID,
		Code:      uint16(count),

		timeUnix:  nowUnix,
		nodeByte:  nodeByte,
		CodeBytes: count,

		string: stringFormat,
		long:   longFormat,
	}
}

func Configure(NodeID string, Mode CLIDMode) {
	// TODO: Check valid ASCII value
	cfg.Mode = Mode
	cfg.NodeID = NodeID
}

// Utility functions

// Scan This allows you to do `db.QueryRow(...).Scan(&user.ID)` directly.
func (c *CLID) Scan(src interface{}) error {
	return nil
}

// Value This allows you to use a CLID object as a parameter in a SQL query.
func (c CLID) Value() (driver.Value, error) {
	return c.Timestamp, nil
}

func (c CLID) String() string {
	return c.string
}

func (c CLID) Long() uint64 {
	return c.long
}

func ParseString(s string) (CLID, error) {
	return CLID{}, errors.New("Not a CLID")
}

func ParseLong(int64) (CLID, error) {
	return CLID{}, errors.New("Not a CLID")
}
