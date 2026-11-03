// Command register serves a simulated university student register over
// GraphQL on http://localhost:8080. Student data lives in a JSON file.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
)

// schemaSDL is the GraphQL schema exposed by the register.
const schemaSDL = `
	type Query {
		students: [Student!]!
		student(id: ID!): Student
		studentByEmail(email: String!): Student
		studentByName(name: String!): Student
	}
	type Student {
		id: ID!
		name: String!
		program: String!
		credits: Int!
		email: String!
	}
`

// student is one record in the register, as stored in the JSON file.
type student struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Program string `json:"program"`
	Credits int32  `json:"credits"`
	Email   string `json:"email"`
}

// studentResolver resolves the GraphQL Student type. Every field of the
// type is answered by a method on this struct, as in the graphql-go
// README examples.
type studentResolver struct {
	s *student
}

func (r *studentResolver) ID() graphql.ID  { return graphql.ID(r.s.ID) }
func (r *studentResolver) Name() string    { return r.s.Name }
func (r *studentResolver) Program() string { return r.s.Program }
func (r *studentResolver) Credits() int32  { return r.s.Credits }
func (r *studentResolver) Email() string   { return r.s.Email }

// resolver answers the queries defined in schemaSDL.
type resolver struct {
	students []*student
}

// About the 'func (r *resolver)' functions below...
// The arguments to the method have to be either empty,
// a struct, or a pointer to a struct. This is expected
// by the reflection done with the graphQL package.

func (r *resolver) Students() []*studentResolver {
	out := make([]*studentResolver, 0, len(r.students))
	for _, s := range r.students {
		out = append(out, &studentResolver{s: s})
	}
	return out
}

func (r *resolver) Student(args struct{ ID graphql.ID }) *studentResolver {
	for _, s := range r.students {
		if graphql.ID(s.ID) == args.ID {
			return &studentResolver{s: s}
		}
	}
	return nil
}

func (r *resolver) StudentByEmail(args struct{ Email string }) *studentResolver {
	for _, s := range r.students {
		if strings.EqualFold(s.Email, args.Email) {
			return &studentResolver{s: s}
		}
	}
	return nil
}

func (r *resolver) StudentByName(args struct{ Name string }) *studentResolver {
	for _, s := range r.students {
		if strings.EqualFold(s.Name, args.Name) {
			return &studentResolver{s: s}
		}
	}
	return nil
}

// loadStudents reads the register from a JSON file.
func loadStudents(path string) ([]*student, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var students []*student
	if err := json.Unmarshal(data, &students); err != nil {
		return nil, err
	}
	return students, nil
}

func main() {
	dataFile := flag.String("data", "students.json", "path to the student data file")
	runClient := flag.Bool("client", false, "run the simulated client against a running register")
	flag.Parse()

	if *runClient {
		if err := simulateClient("http://localhost:8080/query"); err != nil {
			log.Fatal(err)
		}
		return
	}

	students, err := loadStudents(*dataFile)
	if err != nil {
		log.Fatal(err)
	}

	schema := graphql.MustParseSchema(schemaSDL, &resolver{students: students})
	http.Handle("/query", &relay.Handler{Schema: schema})
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Student register. POST GraphQL queries to /query, e.g.\n"+
			`{"query":"{ students { name credits } }"}`+"\n")
	})

	log.Printf("student register listening on http://localhost:8080 (GraphQL endpoint: /query)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
