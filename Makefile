.PHONY: build run install

build:
	go build -o tdo .

run: build
	./tdo

install:
	go install .
