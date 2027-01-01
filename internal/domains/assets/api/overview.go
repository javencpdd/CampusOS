package api

import "time"

type Inspection struct {
	CheckedAt      time.Time `json:"checkedAt"`
	Examined       int64     `json:"examined"`
	Missing        int64     `json:"missing"`
	Corrupt        int64     `json:"corrupt"`
	Untracked      int64     `json:"untracked"`
	QuotaDrift     int64     `json:"quotaDrift"`
	Pending        int64     `json:"pending"`
	BrokenBindings int64     `json:"brokenBindings"`
}

func (v Inspection) Clean() bool {
	return v.Missing == 0 && v.Corrupt == 0 && v.Untracked == 0 && v.QuotaDrift == 0 && v.BrokenBindings == 0 && v.Pending == 0
}

type Overview struct {
	Enabled   bool         `json:"enabled"`
	Available bool         `json:"available"`
	Owners    int64        `json:"owners"`
	Ready     int64        `json:"ready"`
	Trashed   int64        `json:"trashed"`
	Pending   int64        `json:"pending"`
	Reserved  int64        `json:"reserved"`
	Used      int64        `json:"used"`
	Bindings  int64        `json:"bindings"`
	Recent    []Inspection `json:"recent"`
}
