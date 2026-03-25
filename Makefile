.PHONY: help list example1 example2 example3 example4 example5-server example5-client example6-server example6-client

.DEFAULT_GOAL := help

help:
	@echo "Run an example with: make <target>"
	@echo "Available examples:"
	@echo "  example1"
	@echo "  example2"
	@echo "  example3"
	@echo "  example4"
	@echo "  example5-server"
	@echo "  example5-client"
	@echo "  example6-server"
	@echo "  example6-client"

list: help

example1:
	go run ./cmd/example1-echo-conn

example2:
	go run ./cmd/example2-http-custom-dial

example3:
	go run ./cmd/example3-client-go-custom-dial

example4:
	go run ./cmd/example4-in-memory-listener

example5-server:
	go run ./cmd/example5-wireguard-http -mode server

example5-client:
	go run ./cmd/example5-wireguard-http -mode client

example6-server:
	go run ./cmd/example6-remotedialer-http -mode server

example6-client:
	go run ./cmd/example6-remotedialer-http -mode client
