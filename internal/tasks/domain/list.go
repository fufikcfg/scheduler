package domain

type ListFilter struct {
	Enabled      *bool
	Type         *string
	StatusID     *int64
	LastStatusID *int64
	Limit        int
	Offset       int
}

type ListResult struct {
	Items []Task
	Total int64
}
