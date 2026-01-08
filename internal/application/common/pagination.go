package common

type PageRequest struct {
	Page     int
	PageSize int
}

type PageResult struct {
	Total int64
}
