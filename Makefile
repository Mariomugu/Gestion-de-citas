.PHONY: check installdeps test

# Solo comprueba la sintaxis, se descarta la salida con el código formateado pero los errores se muestran en la salida estándar.
check:
	gofmt -e internal/ > /dev/null

# Actualmente no hay dependencias en go.mod, así que no hay nada que descargar, la orden se mantiene porque descargará las dependencias cuando existan
installdeps:
	go mod download
