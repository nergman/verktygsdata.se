.PHONY: all clean run dev

.ONESHELL:
SHELL     := /bin/bash
default: all

BUILD_DIR := build

NAME := site
SRC := main.go $(wildcard internal/**/*.go)
OUT := $(BUILD_DIR)/$(NAME)

$(OUT): $(SRC) | $(BUILD_DIR)
	go build -o $@ .

$(BUILD_DIR):
	mkdir -p $@

all: $(OUT)

dev: $(OUT)
	./$(OUT) -dev

clean:
	rm -rf $(BUILD_DIR)
