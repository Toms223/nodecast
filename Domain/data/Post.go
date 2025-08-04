package data

type Post struct {
	Id      string
	NodeId  int
	Content string
}

type PostRepository interface {
	requestId() string
	post(post Post) bool
}
