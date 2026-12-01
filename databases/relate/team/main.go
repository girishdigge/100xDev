package main

import (
	"fmt"
	"log"

	relate "github.com/relatedb/relate/clients/go"
)

const team = `
CREATE (ada:Person {name: 'Ada', role: 'engineer'}),
       (grace:Person {name: 'Grace', role: 'engineer'}),
       (noor:Person {name: 'Noor', role: 'maintainer'}),
       (relate:Project {name: 'relate', language: 'Rust'}),
       (tck:Project {name: 'opencypher-tck', language: 'Gherkin'}),
       (ada)-[:WORKS_ON {since: 2024}]->(relate),
       (grace)-[:WORKS_ON {since: 2023}]->(relate),
       (grace)-[:WORKS_ON {since: 2022}]->(tck),
       (noor)-[:MAINTAINS]->(relate),
       (ada)-[:KNOWS]->(grace)
`

func main() {
	db, err := relate.Open(":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Query(team); err != nil {
		log.Fatal(err)
	}

	result, err := conn.QueryParams(
		"MATCH (p:Person)-[w:WORKS_ON]->(:Project {name: $project}) "+
			"RETURN p.name AS name, w.since AS since ORDER BY since",
		map[string]any{"project": "relate"},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Columns)
	for i, value := range result.Rows[0] {
		fmt.Printf("%s %T\n", result.Columns[i], value)
	}
	fmt.Println("query type:", result.QueryType)

	write, err := conn.Query("MATCH (n:Person {name: 'Noor'}) SET n.role = 'lead'")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("query type:", write.QueryType)
	fmt.Println("properties set:", write.Stats.PropertiesSet)
}
