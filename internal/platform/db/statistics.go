package db

type Statistics struct {
	Max      int32 `json:"max"`
	InUse    int32 `json:"inUse"`
	Idle     int32 `json:"idle"`
	Acquires int64 `json:"acquires"`
	Waits    int64 `json:"waits"`
	WaitMS   int64 `json:"waitMs"`
}

// Statistics contains no database names, SQL, peer addresses or credentials.
func (d *Database) Statistics() Statistics {
	s := d.pool.Stat()
	return Statistics{Max: s.MaxConns(), InUse: s.AcquiredConns(), Idle: s.IdleConns(), Acquires: s.AcquireCount(),
		Waits: s.EmptyAcquireCount(), WaitMS: s.EmptyAcquireWaitTime().Milliseconds()}
}
