.PHONY: all clean run dev

.ONESHELL:
SHELL     := /bin/bash
default: all

BUILD_DIR := build

NAME := site
SRC := main.go $(wildcard internal/**/*.go) $(wildcard routes/*.go) $(wildcard services/*.go)
OUT := $(BUILD_DIR)/$(NAME)

SQLC_DIR := internal/sqlc
SQLC_TRG := $(SQLC_DIR)/db.go $(SQLC_DIR)/models.go $(SQLC_DIR)/queries.sql.go 
SQLC_SRC := sqlc.json $(SQLC_DIR)/queries.sql $(SQLC_DIR)/schema.sql

$(SQLC_TRG): $(SQLC_SRC)
	sqlc generate

$(OUT): $(SRC) $(SQLC_TRG) | $(BUILD_DIR)
	go build -o $@ .

$(BUILD_DIR):
	mkdir -p $@

all: $(OUT)

dev: $(OUT)
	./$(OUT) -dev -port 8080

clean:
	rm -rf $(BUILD_DIR)
