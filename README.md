# harness-drc
A Go microservice that runs design rule checks on wire harness designs.

POST a harness as JSON to /check and get back any rule violations:
approved wire gauge, length limits, valid connectors, and unique wire IDs.

## Run it
go run main.go
go test -v
