# Student register (POC)

Simulated university student register exposed as a GraphQL API over plain HTTP on port 8080.
Student data lives in `students.json`. Self-contained Go module (package main), dependency vendored.

## Run the server

    go run .

GraphQL endpoint: `http://localhost:8080/query`

## Run the simulated client

In another terminal (or after the server is up):

    go run . -client

The client sends static query documents and passes values as GraphQL variables (no string interpolation), e.g. one lookup by mail address (`studentByEmail(email: $email)`), and prints each result separately.

## Example query

    {"query": "{ students { name credits } student(id: \"3\") { name email } }"}

## Schema

    type Query {
      students: [Student!]!
      student(id: ID!): Student
      studentByEmail(email: String!): Student
    }
    type Student { id: ID! name: String! program: String! credits: Int! email: String! }
