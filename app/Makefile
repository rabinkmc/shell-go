.PHONY: run clean

shell : *.go
	go build -o shell .

run: shell
	./shell

clean:
	rm shell
	rm app.log
