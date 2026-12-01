package main

import (
	"errors"
	"fmt"
	"os"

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

const teamOf = `
MATCH (p:Person)-[w:WORKS_ON]->(:Project {name: $project})
RETURN p.name AS name, w.since AS since
ORDER BY since
`

func ensureTeam(conn *relate.Connection) error {
	result, err := conn.Query("MATCH (p:Person) RETURN count(p) AS n")
	if err != nil {
		return err
	}
	people := result.Rows[0][0].(int64)
	if people == 0 {
		if _, err := conn.Query(team); err != nil {
			return err
		}
		fmt.Println("created the team graph")
	} else {
		fmt.Println("found", people, "people")
	}
	return nil
}

func report(conn *relate.Connection, project string) error {
	fmt.Println(project)
	result, err := conn.QueryParams(teamOf, map[string]any{"project": project})
	if err != nil {
		return err
	}
	for _, row := range result.Rows {
		fmt.Println(" ", row[0], "since", row[1])
	}
	return nil
}

func run() error {
	db, err := relate.Open("./team.rl")
	if err != nil {
		return err
	}
	defer db.Close()
	conn, err := db.Connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := ensureTeam(conn); err != nil {
		return err
	}
	if err := report(conn, "relate"); err != nil {
		return err
	}
	return report(conn, "opencypher-tck")
}

func main() {
	if err := run(); err != nil {
		var e *relate.Error
		if errors.As(err, &e) {
			fmt.Fprintf(os.Stderr, "relate error %s: %s\n", e.GQLStatus, e.Message)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}
