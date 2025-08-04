package data

type Node struct {
	Id   int
	Name string
}

type NodeRepository interface {
	addNode(name string) *Node
	removeNode() bool
	addEdge(nodeId int, edgeId int) bool
	removeEdge(nodeId int, edgeId int) bool
	changeName(node *Node, name string)
	getEdges(nodeId int, pagination Pagination) []*Node
}

func (node Node) getEdges(page Pagination, repo NodeRepository) []*Node {
	return repo.getEdges(node.Id, page)
}

func NewNode(name string, repo NodeRepository) *Node {
	return repo.addNode(name)
}

func (node Node) delete(repo NodeRepository) {
	repo.removeNode()
}

func (node Node) addFriend(friend Node, repo NodeRepository) bool {
	return repo.addEdge(node.Id, friend.Id)
}

func (node Node) removeFriend(friend Node, repo NodeRepository) bool {
	return repo.removeEdge(node.Id, friend.Id)
}

func (node Node) post(content string, repo PostRepository) bool {
	postId := repo.requestId()
	return repo.post(Post{postId, node.Id, content})
}
