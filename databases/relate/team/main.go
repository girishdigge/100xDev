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

func count(conn *relate.Connection, label string) int64 {
	result, err := conn.Query("MATCH (n:" + label + ") RETURN count(n) AS n")
	if err != nil {
		log.Fatal(err)
	}
	return result.Rows[0][0].(int64)
}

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

	if err := conn.Begin(); err != nil {
		log.Fatal(err)
	}
	_, err = conn.Query("MATCH (tck:Project {name: 'opencypher-tck'}) " +
		"CREATE (:Person {name: 'Lin', role: 'engineer'})-[:WORKS_ON {since: 2026}]->(tck)")
	if err != nil {
		log.Fatal(err)
	}
	bookmark, err := conn.Commit()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("committed:", bookmark != "")
	fmt.Println("people after commit:", count(conn, "Person"))

	if err := conn.Begin(); err != nil {
		log.Fatal(err)
	}
	if _, err := conn.Query("MATCH (p:Project) DETACH DELETE p"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("projects inside the transaction:", count(conn, "Project"))
	if err := conn.Rollback(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("projects after rollback:", count(conn, "Project"))
}
