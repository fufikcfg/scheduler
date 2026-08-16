package statuses

import "fmt"

type StatusID int

const (
	StatusPending  StatusID = 1
	StatusRunning  StatusID = 2
	StatusSuccess  StatusID = 3
	StatusFailed   StatusID = 4
	StatusDisabled StatusID = 5
)

var statusNames = map[StatusID]string{
	StatusPending:  "PENDING",
	StatusRunning:  "RUNNING",
	StatusSuccess:  "SUCCESS",
	StatusFailed:   "FAILED",
	StatusDisabled: "DISABLED",
}

var nameToStatus = map[string]StatusID{
	"PENDING":  StatusPending,
	"RUNNING":  StatusRunning,
	"SUCCESS":  StatusSuccess,
	"FAILED":   StatusFailed,
	"DISABLED": StatusDisabled,
}

func (s StatusID) String() string {
	if name, ok := statusNames[s]; ok {
		return name
	}
	return fmt.Sprintf("unknown(%d)", s)
}

func ParseStatus(name string) (StatusID, error) {
	if id, ok := nameToStatus[name]; ok {
		return id, nil
	}
	return 0, fmt.Errorf("unknown status: %s", name)
}

func IsValidStatus(id StatusID) bool {
	_, ok := statusNames[id]
	return ok
}
