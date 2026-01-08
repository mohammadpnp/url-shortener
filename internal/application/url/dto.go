package url

type CreateShortURLRequest struct {
	URL string
}

type CreateShortURLResponse struct {
	Code string
}

type ResolveURLResponse struct {
	URL string
}
