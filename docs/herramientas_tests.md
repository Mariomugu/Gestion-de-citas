# Herramientas de test
Se consideran las herramientas para tests unitarios de la categoría
[Testing Frameworks de Awesome Go](https://awesome-go.com/testing-frameworks/)
y las que incluye Go.

No se incluyen las herramientas para otros fines como HTTP, bases de datos o JSON.

## Criterios de aceptación
Se descarta una herramienta externa si está archivada, lleva al menos un año sin publicar nueva versión, no funciona con `go test`
o necesita escribir en el directorio de los fuentes.

## Criterios de comparación
### Aserciones
- Información que muestra al fallar: fichero y línea, valor esperado y valor obtenido.
- Comparación de estructuras con campos privados sin configuración (sí o no).
- Líneas necesarias para comprobar el tipo de un error.

### Framework
- Permite preparar datos nuevos para cada subtest (sí o no).
- El fallo indica el nombre del caso que ha fallado (sí o no).
- Líneas necesarias para escribir el mismo test con dos casos.
- Tiempo medio de ejecución del mismo test.

### Ejecución
- Resume los tests pasados, fallados y omitidos.
- Mide la cobertura (sí o no).
- Permite ejecutar los tests en orden aleatorio (sí o no).
- Tiempo medio de ejecución del mismo test.

## Candidatas
- Como bibliotecas de aserciones se comparan testify, go-testdeep, gomega, should
y got.
- Como frameworks de test se comparan testing, ginkgo, testcase, testo y
axiom.
- Para la ejecución se comparan go test, la CLI de ginkgo y go test
acompañado de tparse, que no ejecuta los tests, sino que resume su salida.
