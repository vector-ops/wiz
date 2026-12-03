
TARGET := bin/wiz
SRC := ./cmd/wiz

build: 
	@go build -o $(TARGET) $(SRC)
	
