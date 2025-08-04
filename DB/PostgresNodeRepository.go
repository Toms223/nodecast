package DB

import (
	"Domain/data"
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

type PostgresNodeRepository struct {
	ctx    context.Context
	db     *pgx.Conn
	logger *log.Logger
}

func NewPostgresNodeRepository(ctx context.Context, dbUrl string) *PostgresNodeRepository {
	logger := log.Default()
	logger.SetPrefix("[DB]")
	db, err := pgx.Connect(ctx, dbUrl)
	if err != nil {
		logger.Fatal(err)
	}
	return &PostgresNodeRepository{ctx, db, logger}
}

func (repo *PostgresNodeRepository) addNode(name string) (*data.Node, error) {
	command := `INSERT INTO nodes (name) VALUES ($1) RETURNING id`
	var id int
	err := repo.db.QueryRow(repo.ctx, command, name).Scan(&id)
	if err != nil {
		repo.logger.Println(err)
		return nil, err
	}
	return &data.Node{Id: id, Name: name}, nil
}

func (repo *PostgresNodeRepository) removeNode() bool {
	command := `DELETE FROM nodes WHERE id = $1`
	result, err := repo.db.Exec(repo.ctx, command)
	if err != nil {
		repo.logger.Println(err)
		return false
	}
	return result.Delete()
}

func (repo *PostgresNodeRepository) addEdge(nodeId int, edgeId int) bool {
	command := `INSERT INTO edges (nodeId, edgeId) VALUES ($1, $2)`
	result, err := repo.db.Exec(repo.ctx, command, nodeId, edgeId)
	if err != nil {
		repo.logger.Println(err)
		return false
	}
	return result.Insert()
}

func (repo *PostgresNodeRepository) removeEdge(nodeId int, edgeId int) bool {
	command := `DELETE FROM edges WHERE nodeId = $1 AND edgeId = $2`
	result, err := repo.db.Exec(repo.ctx, command, nodeId, edgeId)
	if err != nil {
		repo.logger.Println(err)
		return false
	}
	return result.Delete()
}

func (repo *PostgresNodeRepository) changeName(node *data.Node, name string) {
	command := `UPDATE nodes SET name = $1 WHERE id = $2`
	_, err := repo.db.Exec(repo.ctx, command, name, node.Id)
	if err != nil {
		repo.logger.Println(err)
		return
	}
	node.Name = name
}
func (repo *PostgresNodeRepository) getEdges(nodeId int, pagination data.Pagination) (*[]data.Node, error) {
	command := `SELECT (n.id, n.name) FROM edges e INNER JOIN nodes n ON n.id = e.edgeId WHERE e.nodeId = $1`
	rows, err := repo.db.Query(repo.ctx, command, nodeId, pagination.Offset, pagination.Limit)
	if err != nil {
		return nil, err
	}
	var nodes []data.Node
	defer rows.Close()
	for rows.Next() {
		var node data.Node
		err = rows.Scan(&node.Id, &node.Name)
		if err != nil {
			repo.logger.Println(err)
			return nil, err
		}
		nodes = append(nodes, node)
	}
	return &nodes, nil
}
