
test:
	@./cgen gen --input-data='$(shell cat ./test_data/config.json)' --template-file ./test_data/config.tmpl --output-file ./test_data/output.file
	@echo "printing generated file"
	@cat ./test_data/output.file                                                                                                                     


build:
	GOOS=linux go build -o dist/linux/cgen main.go
	GOOS=windows go build -o dist/window/cgen.exe main.go
