# IPCC README

## Overview
This repository contains a collection of microservices that make up the IPCC. Each microservice is responsible for a specific functionality and can be deployed and scaled independently.

## Dependencies
- Go: 1.21
- Jira : 8.2
- Mongo : 5
- FreeSwitch
- FusionPBX



## Overview
This repository contains a collection of microservices that make up the IPCC. Each microservice is responsible for a specific functionality and can be deployed and scaled independently.

## Microservices
The following microservices are included in this repository:

- [AAA]: Authentication, Authorization, and Accounting:
    - Rewrite `config.example.yaml` to `config.yaml` and place it in `./AAA/config/`
    - Build with this command: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o aaa AAA/cmd/main.go`
    - This microservice API path starts with: `api/aaa`

- [contactCenter]: Callcenter and communication app:
    - Rewrite `config.example.yaml` to `config.yaml` and place it in `./contactCenter/config/`
    - Build with this command: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o contactCenter contactCenter/cmd/main.go`
    - This microservice API path starts with: `api/contactcenter`

- [ticketing]: Ticketing, subjects, and form maker:
    - Rewrite `config.example.yaml` to `config.yaml` and place it in `./ticketing/config/`
    - Build with this command: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ticketing ticketing/cmd/main.go`
    - This microservice API path starts with: `api/ticketing`

- [aecbase]: This base code contains commonly used packages that other microservices use and does not have any functionality on its own
