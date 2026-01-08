package admin

type ListUsersRequest struct {
	Page     int
	PageSize int
}

type ListUsersResponse struct {
	UserIDs []string
}
