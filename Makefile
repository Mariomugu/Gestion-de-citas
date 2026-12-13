.PHONY: check install test

# Solo comprueba la sintaxis, se descarta la salida con el código formateado pero los errores se muestran en la salida estándar.
check:
	gofmt -e internal/ > /dev/null

install:
	go mod download

test:
	go test ./...
