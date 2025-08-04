CREATE TABLE nodes (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255)
);

CREATE TABLE edges (
    nodeId INT NOT NULL,
    edgeId INT NOT NULL,
    PRIMARY KEY (nodeId, edgeId),
    FOREIGN KEY (nodeId) REFERENCES nodes(id) ON DELETE CASCADE,
    FOREIGN KEY (edgeId) REFERENCES nodes(id) ON DELETE CASCADE,
    CONSTRAINT not_edge_of_self CHECK (nodeId <> edgeId)
);

CREATE TABLE posts (
    id SERIAL PRIMARY KEY,
    nodeId INT NOT NULL,
    content TEXT,
    FOREIGN KEY (nodeId) REFERENCES nodes(id) ON DELETE CASCADE
)